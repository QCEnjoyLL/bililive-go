package servers

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/bluele/gcache"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/bililive-go/bililive-go/src/configs"
	"github.com/bililive-go/bililive-go/src/instance"
	"github.com/bililive-go/bililive-go/src/listeners"
	"github.com/bililive-go/bililive-go/src/live"
	livemock "github.com/bililive-go/bililive-go/src/live/mock"
	"github.com/bililive-go/bililive-go/src/recorders"
	"github.com/bililive-go/bililive-go/src/types"
)

type readdListeners struct {
	listeners.Manager
	listening bool
	starts    int
	fail      bool
}

func (l *readdListeners) HasListener(context.Context, types.LiveID) bool { return l.listening }
func (l *readdListeners) AddListener(context.Context, live.Live) error {
	l.starts++
	if l.fail {
		return errors.New("启动监听失败")
	}
	l.listening = true
	return nil
}

type readdRecorders struct {
	recorders.Manager
	starts int
	active bool
}

func (r *readdRecorders) HasRecorder(context.Context, types.LiveID) bool { return r.active }
func (r *readdRecorders) GetRecorder(context.Context, types.LiveID) (recorders.Recorder, error) {
	return nil, recorders.ErrRecorderNotExist
}
func (r *readdRecorders) AddRecorder(context.Context, live.Live) error {
	r.starts++
	r.active = true
	return nil
}

func TestReaddRoom(t *testing.T) {
	const roomURL = "https://zh.boyfriend.show/abc"
	for _, tc := range []struct {
		name                                              string
		input                                             string
		listening, online, active, notifyOnly, skip, fail bool
		wantListener, wantRecorder                        int
	}{
		{name: "资料页恢复监控", input: roomURL + "/profile/?ref=test", wantListener: 1},
		{name: "大小写和斜杠", input: "https://zh.boyfriend.show/ABC/", wantListener: 1},
		{name: "已在监控", input: roomURL, listening: true},
		{name: "监控中已开播", input: roomURL, listening: true, online: true, wantRecorder: 1},
		{name: "录制准备中", input: roomURL, listening: true, online: true, active: true},
		{name: "保留仅提醒", input: roomURL, listening: true, online: true, notifyOnly: true},
		{name: "不要求监听", input: roomURL, skip: true},
		{name: "启动失败回滚", input: roomURL, fail: true, wantListener: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setWebAuthTestConfig(t, configs.RPCAuth{})
			cfg := configs.GetCurrentConfig()
			cfg.File = filepath.Join(t.TempDir(), "config.yml")
			room := configs.LiveRoom{Url: roomURL, LiveId: "stable", NickName: "保留昵称", IsListening: tc.listening, NotifyOnly: tc.notifyOnly}
			_, err := configs.AppendLiveRoom(room)
			require.NoError(t, err)
			ctrl := gomock.NewController(t)
			obj := livemock.NewMockLive(ctrl)
			obj.EXPECT().GetLiveId().Return(room.LiveId).AnyTimes()
			obj.EXPECT().GetRawUrl().Return(roomURL).AnyTimes()
			lm := &readdListeners{listening: tc.listening, fail: tc.fail}
			rm := &readdRecorders{active: tc.active}
			inst := &instance.Instance{Cache: gcache.New(2).LRU().Build(), ListenerManager: lm, RecorderManager: rm}
			ctx := context.WithValue(context.Background(), instance.Key, inst)
			inst.Ctx = ctx
			inst.Lives.Set(room.LiveId, obj)
			require.NoError(t, inst.Cache.Set(obj, &live.Info{Live: obj, Status: tc.online}))
			info, err := addLiveImpl(ctx, tc.input, !tc.skip)
			if tc.fail {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, !tc.skip, info.Listening)
				_, err = addLiveImpl(ctx, tc.input, !tc.skip)
				require.NoError(t, err)
			}
			require.Equal(t, tc.wantListener, lm.starts)
			require.Equal(t, tc.wantRecorder, rm.starts)
			require.Equal(t, 1, inst.Lives.Len())
			saved, err := configs.NewConfigWithFile(cfg.File)
			require.NoError(t, err)
			require.Len(t, saved.LiveRooms, 1)
			require.Equal(t, !tc.skip && !tc.fail, saved.LiveRooms[0].IsListening)
			require.Equal(t, tc.notifyOnly, saved.LiveRooms[0].NotifyOnly)
			require.Equal(t, room.NickName, saved.LiveRooms[0].NickName)
		})
	}
}
