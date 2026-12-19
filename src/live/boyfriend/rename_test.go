package boyfriend

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bluele/gcache"
	"github.com/stretchr/testify/require"

	"github.com/bililive-go/bililive-go/src/configs"
	"github.com/bililive-go/bililive-go/src/live"
	_ "github.com/bililive-go/bililive-go/src/live/system"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

const (
	oldAPI    = "/api/front/v1/broadcasts/abc"
	newAPI    = "/api/front/v1/broadcasts/xyz"
	renamed   = `{"description":"Model has new name: newName=xyz"}`
	validItem = `{"item":{"username":"xyz","modelId":12345,"isLive":true,"status":"public"}}`
)

type reply struct {
	code     int
	body     string
	location string
}

func mockRoom(t *testing.T, cfg *configs.Config, replies map[string]reply) (*Live, *[]string) {
	t.Helper()
	previous := configs.GetCurrentConfig()
	t.Cleanup(func() { configs.SetCurrentConfig(previous) })
	cfg.RefreshLiveRoomIndexCache()
	configs.SetCurrentConfig(cfg)
	room := &cfg.LiveRooms[0]
	u, err := url.Parse(room.Url)
	require.NoError(t, err)
	obj, err := new(builder).Build(u)
	require.NoError(t, err)
	l := obj.(*Live)
	l.ConfigureRoom(room, true)
	require.NoError(t, l.UpdateLiveOptionsbyConfig(context.Background(), room))
	var calls []string
	l.RequestSession.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		require.Equal(t, domain, r.URL.Host)
		require.Equal(t, "https", r.URL.Scheme)
		calls = append(calls, r.URL.Path)
		reply, ok := replies[r.URL.Path]
		require.True(t, ok, "意外请求 %s", r.URL.Path)
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			require.Contains(t, r.Header.Get("Accept"), "text/html")
			require.Empty(t, r.Header.Get("Cookie"))
		}
		h := http.Header{}
		if reply.location != "" {
			h.Set("Location", reply.location)
		}
		return &http.Response{StatusCode: reply.code, Header: h, Body: io.NopCloser(strings.NewReader(reply.body)), Request: r}, nil
	})
	return l, &calls
}

func renameConfig(t *testing.T) *configs.Config {
	t.Helper()
	cfg := configs.NewConfig()
	cfg.File = filepath.Join(t.TempDir(), "config.yml")
	cfg.Cookies = map[string]string{domain: "test=value"}
	cfg.LiveRooms = []configs.LiveRoom{{Url: referer + "abc", NickName: "保留昵称", IsListening: true, NotifyOnly: true, Quality: 2}}
	return cfg
}

func TestFollowRoomRename(t *testing.T) {
	for _, byPage := range []bool{false, true} {
		t.Run(fmt.Sprintf("网页跳转=%t", byPage), func(t *testing.T) {
			cfg := renameConfig(t)
			replies := map[string]reply{oldAPI: {404, renamed, ""}, newAPI: {200, validItem, ""}}
			expected := []string{oldAPI, newAPI}
			if byPage {
				replies[oldAPI] = reply{404, `{"description":"not found"}`, ""}
				replies["/abc"] = reply{302, "", "/xyz"}
				expected = []string{oldAPI, "/abc", newAPI}
			}
			l, calls := mockRoom(t, cfg, replies)
			initialID := l.GetLiveId()
			info, err := l.GetInfo()
			require.NoError(t, err)
			require.Equal(t, expected, *calls)
			require.True(t, info.Status)
			require.Equal(t, "xyz", info.HostName)
			require.Equal(t, referer+"xyz", l.GetRawUrl())
			require.Equal(t, initialID, l.GetLiveId())
			require.Equal(t, referer+"abc", cfg.LiveRooms[0].Url)
			streams, err := l.GetStreamInfos()
			require.NoError(t, err)
			require.Equal(t, "/12345", streams[0].Url.Path)
			require.Equal(t, append(expected, newAPI), *calls)
			saved, err := configs.NewConfigWithFile(cfg.File)
			require.NoError(t, err)
			require.Len(t, saved.LiveRooms, 1)
			want := cfg.LiveRooms[0]
			want.OriginalPath = "/abc"
			want.ModelID = "12345"
			want.Url = referer + "xyz"
			require.Equal(t, want, saved.LiveRooms[0])
			require.True(t, saved.Feature.FollowRoomRenames)
			restarted, err := live.NewInitializing(context.Background(), &saved.LiveRooms[0], gcache.New(2).LRU().Build(), nil)
			require.NoError(t, err)
			defer restarted.Close()
			require.Equal(t, initialID, restarted.GetLiveId())
			require.Equal(t, "12345", live.IdentityOf(restarted).RoomModelID())
			require.Equal(t, referer+"xyz", restarted.GetRawUrl())
			_, err = configs.AppendLiveRoom(configs.LiveRoom{Url: referer + "XYZ/"})
			require.ErrorIs(t, err, configs.ErrRoomConflict)
		})
	}
}

func TestRejectUnsafeRename(t *testing.T) {
	for _, tc := range []struct {
		name      string
		source    reply
		location  string
		target    string
		configure func(*configs.Config)
		count     int
	}{
		{"开关关闭", reply{404, renamed, ""}, "", "", func(c *configs.Config) { c.Feature.FollowRoomRenames = false }, 1},
		{"频率限制", reply{429, renamed, ""}, "", "", nil, 1},
		{"网站异常", reply{503, renamed, ""}, "", "", nil, 1},
		{"跨站", reply{404, "", ""}, "https://example.com/xyz", "", nil, 2},
		{"首页", reply{404, "", ""}, "/", "", nil, 2},
		{"循环", reply{404, "", ""}, "/abc", "", nil, 2},
		{"非房间", reply{404, "", ""}, "/login?next=xyz", "", nil, 2},
		{"主播不符", reply{404, renamed, ""}, "", validItem, func(c *configs.Config) { c.LiveRooms[0].ModelID = "999" }, 2},
		{"已删除", reply{404, renamed, ""}, "", `{"item":{"username":"xyz","modelId":12345,"isDeleted":true}}`, nil, 2},
		{"用户名不符", reply{404, renamed, ""}, "", `{"item":{"username":"another","modelId":12345}}`, nil, 2},
		{"缺少标识", reply{404, renamed, ""}, "", `{"item":{"username":"xyz"}}`, nil, 2},
		{"重复地址", reply{404, renamed, ""}, "", validItem, func(c *configs.Config) { c.LiveRooms = append(c.LiveRooms, configs.LiveRoom{Url: referer + "XYZ"}) }, 2},
		{"保存失败", reply{404, renamed, ""}, "", validItem, func(c *configs.Config) { c.File = filepath.Join(t.TempDir(), "missing", "config.yml") }, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := renameConfig(t)
			if tc.configure != nil {
				tc.configure(cfg)
			}
			l, calls := mockRoom(t, cfg, map[string]reply{oldAPI: tc.source, "/abc": {302, "", tc.location}, newAPI: {200, tc.target, ""}})
			_, err := l.GetInfo()
			require.Error(t, err)
			require.Len(t, *calls, tc.count)
			require.Equal(t, referer+"abc", l.GetRawUrl())
			require.Same(t, cfg, configs.GetCurrentConfig())
		})
	}
}

func TestRememberModelBeforeRename(t *testing.T) {
	cfg := renameConfig(t)
	replies := map[string]reply{oldAPI: {200, `{"item":{"username":"abc","modelId":678}}`, ""}}
	l, calls := mockRoom(t, cfg, replies)
	_, err := l.GetInfo()
	require.NoError(t, err)
	require.Equal(t, []string{oldAPI}, *calls)
	require.Equal(t, "678", configs.GetCurrentConfig().LiveRooms[0].ModelID)
	replies[oldAPI] = reply{404, renamed, ""}
	replies[newAPI] = reply{200, validItem, ""}
	_, err = l.GetStreamInfos()
	require.ErrorIs(t, err, live.ErrRoomIdentityMismatch)
	require.Equal(t, referer+"abc", l.GetRawUrl())
}

func TestRenameChainAndSubsequentRename(t *testing.T) {
	cfg := renameConfig(t)
	replies := map[string]reply{
		oldAPI:                            {404, "", ""},
		"/abc":                            {302, "", referer + "middle"},
		"/api/front/v1/broadcasts/middle": {404, renamed, ""},
		newAPI:                            {200, validItem, ""},
	}
	l, calls := mockRoom(t, cfg, replies)
	originalID := l.GetLiveId()
	_, err := l.GetStreamInfos()
	require.NoError(t, err)
	require.Len(t, *calls, 4)
	replies[newAPI] = reply{404, strings.ReplaceAll(renamed, "xyz", "next"), ""}
	replies["/api/front/v1/broadcasts/next"] = reply{200, strings.ReplaceAll(validItem, "xyz", "next"), ""}
	_, err = l.GetInfo()
	require.NoError(t, err)
	require.Equal(t, originalID, l.GetLiveId())
	require.Equal(t, "/abc", configs.GetCurrentConfig().LiveRooms[0].OriginalPath)
	require.Equal(t, referer+"next", l.GetRawUrl())
}

func TestDeletedRoomNotRestoredByRename(t *testing.T) {
	cfg := renameConfig(t)
	l, _ := mockRoom(t, cfg, map[string]reply{oldAPI: {404, renamed, ""}, newAPI: {200, validItem, ""}})
	_, err := configs.RemoveLiveRoomByUrl(l.GetRawUrl())
	require.NoError(t, err)
	_, err = l.GetInfo()
	require.Error(t, err)
	require.Equal(t, referer+"abc", l.GetRawUrl())
	require.Empty(t, configs.GetCurrentConfig().LiveRooms)
}

func TestTemporaryLookupDoesNotChangeConfig(t *testing.T) {
	cfg := renameConfig(t)
	l, _ := mockRoom(t, cfg, map[string]reply{oldAPI: {404, renamed, ""}, newAPI: {200, validItem, ""}})
	l.ConfigureRoom(&cfg.LiveRooms[0], false)
	_, err := l.GetInfo()
	require.NoError(t, err)
	require.Equal(t, referer+"xyz", l.GetRawUrl())
	require.Same(t, cfg, configs.GetCurrentConfig())
	require.NoFileExists(t, cfg.File)
}
