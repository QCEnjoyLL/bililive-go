// Package boyfriend 支持 zh.boyfriend.show（StripChat 白标平台）的直播录制。
//
// 该平台视频通过 WebRTC 分发，同时提供 HLS 接口（分段地址被 MOUFLON 混淆）。
// GetStreamInfos 返回 webrtc:// 伪 URL；录制引擎**默认 hls**（hlsmouflon：逆向
// MOUFLON 解码后纯 HTTP 直录，无损 / 无花屏 / 轻量、无需浏览器），也可按房间切换
// browser / webrtc 引擎（见 recorders.newParser 与 pkg/parser/hlsmouflon）。
package boyfriend

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hr3lxphr6j/requests"
	"github.com/tidwall/gjson"

	"github.com/bililive-go/bililive-go/src/configs"
	"github.com/bililive-go/bililive-go/src/live"
	"github.com/bililive-go/bililive-go/src/live/internal"
)

const (
	domain = "zh.boyfriend.show"
	cnName = "BoyFriend"

	apiBase    = "https://zh.boyfriend.show/api/front"
	webrtcHost = "edge-webrtc.doppiocdn.com"
	referer    = "https://zh.boyfriend.show/"
	userAgent  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"
)

func init() {
	live.Register(domain, new(builder))
}

type builder struct{}

func (b *builder) Build(url *url.URL) (live.Live, error) {
	return &Live{
		BaseLive: internal.NewBaseLive(url),
	}, nil
}

type Live struct {
	internal.BaseLive
	fetchMu sync.Mutex
	current atomic.Pointer[url.URL]
	modelID string
	managed bool
}

// 临时解析请求不能修改用户配置。初始化完成后沿用同一个平台对象。
func (l *Live) ConfigureRoom(room *configs.LiveRoom, managed bool) {
	l.fetchMu.Lock()
	defer l.fetchMu.Unlock()
	l.managed = managed
	l.modelID = room.ModelID
	if room.OriginalPath != "" && roomNamePattern.MatchString(strings.Trim(room.OriginalPath, "/")) && l.LiveId != room.LiveId {
		l.SetLiveIdByString(domain + room.OriginalPath)
		l.Logger.SetRoomID(string(l.LiveId))
	}
}

func (l *Live) roomURL() *url.URL {
	if current := l.current.Load(); current != nil {
		return current
	}
	return l.Url
}

func (l *Live) GetRawUrl() string { return l.roomURL().String() }

func (l *Live) RoomModelID() string {
	l.fetchMu.Lock()
	defer l.fetchMu.Unlock()
	return l.modelID
}

func (l *Live) GetPlatformCNName() string {
	return cnName
}

// roomID 从 URL 路径解析房间名（即主播 username），如 https://zh.boyfriend.show/MS-818 -> MS-818
func (l *Live) roomID() string {
	return strings.Trim(l.roomURL().Path, "/")
}

func (l *Live) requestHeaders() map[string]any {
	return map[string]any{
		"User-Agent":      userAgent,
		"Referer":         referer,
		"Accept":          "application/json, text/plain, */*",
		"Accept-Language": "zh-CN,zh;q=0.9,en;q=0.8",
	}
}

// cookieKVs 返回当前直播间适用的 Cookie（来自配置注入的 CookieJar）。
// 用于解除未登录观看 1 小时的限制。
func (l *Live) cookieKVs() map[string]string {
	kv := make(map[string]string)
	if l.Options != nil && l.Options.Cookies != nil {
		for _, c := range l.Options.Cookies.Cookies(l.roomURL()) {
			kv[c.Name] = c.Value
		}
	}
	return kv
}

var roomNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)

// 只读取跳转地址，禁止 HTTP 客户端自动跟随跳转或向其他站点转发 Cookie。
func (l *Live) request(ctx context.Context, address string, page bool) (*http.Response, error) {
	headers := l.requestHeaders()
	if page {
		headers["Accept"] = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"
	}
	req, err := requests.NewRequest(http.MethodGet, address, requests.Headers(headers))
	if err != nil {
		return nil, err
	}
	if !page {
		for k, v := range l.cookieKVs() {
			req.AddCookie(&http.Cookie{Name: k, Value: v})
		}
	}
	client := *l.RequestSession.Client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client.Do(req.WithContext(ctx))
}

func (l *Live) pageRedirect(ctx context.Context, name string) (string, error) {
	resp, err := l.request(ctx, referer+name, true)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 301, 302, 303, 307, 308:
	default:
		return "", live.ErrRoomNotExist
	}
	target, err := resp.Location()
	if err != nil || target.Scheme != "https" || !strings.EqualFold(target.Host, domain) || target.User != nil ||
		target.RawQuery != "" || target.Fragment != "" || target.RawPath != "" {
		return "", live.ErrRoomNotExist
	}
	next := strings.TrimSuffix(strings.TrimPrefix(target.Path, "/"), "/")
	switch strings.ToLower(next) {
	case "", "login", "signin", "register", "signup", "logout", "home":
		return "", live.ErrRoomNotExist
	}
	return next, nil
}

func (l *Live) broadcast(ctx context.Context, name string, follow bool) (gjson.Result, string, error) {
	resp, err := l.request(ctx, apiBase+"/v1/broadcasts/"+name, false)
	if err != nil {
		return gjson.Result{}, "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return gjson.Result{}, "", err
	}
	if resp.StatusCode == http.StatusNotFound && follow {
		description := gjson.GetBytes(body, "description").String()
		if next, ok := strings.CutPrefix(description, "Model has new name: newName="); ok && roomNamePattern.MatchString(next) && gjson.ValidBytes(body) {
			return gjson.Result{}, next, nil
		}
		next, err := l.pageRedirect(ctx, name)
		return gjson.Result{}, next, err
	}
	if resp.StatusCode != http.StatusOK || !gjson.ValidBytes(body) {
		return gjson.Result{}, "", live.ErrRoomNotExist
	}
	item := gjson.GetBytes(body, "item")
	if !item.IsObject() || item.Get("isDeleted").Bool() {
		return gjson.Result{}, "", live.ErrRoomNotExist
	}
	return item, "", nil
}

// 监控和取流共用同一条解析路径，串行化同一房间的身份确认与地址切换。
func (l *Live) fetchBroadcast() (gjson.Result, error) {
	l.fetchMu.Lock()
	defer l.fetchMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cfg := configs.GetCurrentConfig()
	follow := cfg == nil || cfg.Feature.FollowRoomRenames
	start := l.roomID()
	name := start
	seen := make(map[string]bool)
	for {
		if !roomNamePattern.MatchString(name) || seen[strings.ToLower(name)] {
			return gjson.Result{}, live.ErrRoomUrlIncorrect
		}
		seen[strings.ToLower(name)] = true
		item, next, err := l.broadcast(ctx, name, follow && len(seen) <= 3)
		if err != nil {
			return gjson.Result{}, err
		}
		if next != "" {
			name = next
			continue
		}
		if !item.Exists() {
			return gjson.Result{}, live.ErrRoomNotExist
		}
		id := item.Get("modelId").String()
		if n, err := strconv.ParseUint(id, 10, 64); err != nil || n == 0 {
			id = ""
		}
		if l.modelID != "" && id != l.modelID {
			return gjson.Result{}, live.ErrRoomIdentityMismatch
		}
		if name != start && (id == "" || !strings.EqualFold(item.Get("username").String(), name)) {
			return gjson.Result{}, errors.New("无法验证改名后的直播间")
		}
		if name != start || (follow && id != "" && l.modelID == "" && strings.EqualFold(name, item.Get("username").String())) {
			if err := l.saveIdentity(name, id); err != nil {
				return gjson.Result{}, err
			}
		}
		return item, nil
	}
}

func (l *Live) saveIdentity(name, id string) error {
	old := l.roomURL()
	renamed := name != l.roomID()
	next := &url.URL{Scheme: "https", Host: domain, Path: "/" + name}
	if l.managed {
		_, err := configs.Update(func(c *configs.Config) error {
			room, err := c.GetLiveRoomByUrl(old.String())
			if err != nil || room.LiveId != "" && room.LiveId != l.LiveId ||
				room.ModelID != "" && room.ModelID != id {
				return live.ErrRoomIdentityMismatch
			}
			if renamed {
				if !c.Feature.FollowRoomRenames {
					return live.ErrRoomNotExist
				}
				if room.OriginalPath == "" {
					room.OriginalPath = old.Path
				}
				room.Url = next.String()
			}
			room.ModelID = id
			return c.CheckRoomConflict(room)
		})
		if err != nil {
			if renamed || errors.Is(err, configs.ErrRoomConflict) || errors.Is(err, live.ErrRoomIdentityMismatch) {
				return err
			}
			// 配置只读时原地址仍可监控，本次运行继续校验已取得的账号标识。
			l.GetLogger().WithError(err).Warn("保存主播 ID 失败")
		}
	}
	l.modelID = id
	if renamed {
		l.current.Store(next)
		l.GetLogger().Infof("主播改名，直播间地址已更新：%s → %s", old.Path, next.Path)
	}
	return nil
}

func (l *Live) GetInfo() (*live.Info, error) {
	item, err := l.fetchBroadcast()
	if err != nil {
		return nil, err
	}
	hostName := item.Get("username").String()
	if hostName == "" {
		hostName = l.roomID()
	}
	isLive := item.Get("isLive").Bool()
	status := item.Get("status").String()
	// 仅 public 视为可录；isLive 但非 public（群秀/私密/购票 ticket 等）公开观众拿不到画面流。
	// 提到 Info 级，让用户能看到是购票/私密导致暂不录制，而非误以为程序故障。
	if isLive && status != "public" {
		l.GetLogger().Infof("房间在播但非公开(status=%s，如群秀/私密/购票)，公开观众无画面，暂不录制", status)
	}
	return &live.Info{
		Live:      l,
		HostName:  hostName,
		RoomName:  hostName,
		Status:    isLive && status == "public",
		AudioOnly: l.Options.AudioOnly,
	}, nil
}

func (l *Live) GetStreamInfos() ([]*live.StreamUrlInfo, error) {
	item, err := l.fetchBroadcast()
	if err != nil {
		return nil, err
	}
	if !item.Get("isLive").Bool() || item.Get("status").String() != "public" {
		return nil, fmt.Errorf("%w: 房间未开播或不可观看 (status=%s)", live.ErrLiveOffline, item.Get("status").String())
	}

	modelID := item.Get("modelId").String()
	if modelID == "" {
		modelID = item.Get("streamName").String()
	}
	if modelID == "" {
		return nil, fmt.Errorf("boyfriend: 未能解析 modelId")
	}

	settings := item.Get("settings")
	srcW := int(settings.Get("width").Int())
	srcH := int(settings.Get("height").Int())
	srcFPS := settings.Get("fps").Float()
	codec := settings.Get("video.codec").String()
	if codec == "" {
		codec = "h264"
	}
	srcBitrate := int(settings.Get("video.bitrate").Int() / 1000)

	// 仅当用户实际使用内置 webrtc 引擎时，遇到 H265/HEVC 或非 webrtc 推流(如 rtmp)才提示无法录制。
	// 默认的 hls 引擎(hlsmouflon)与 browser 引擎都能录这类房间，不应误导。
	mediaTransport := settings.Get("mediaTransport").String()
	lc := strings.ToLower(codec)
	if (mediaTransport != "" && mediaTransport != "webrtc") || lc == "h265" || lc == "hevc" {
		engine := "hls"
		if c := configs.GetCurrentConfig(); c != nil {
			engine = c.Feature.GetEffectiveRecordingEngine()
		}
		if engine == "webrtc" {
			l.GetLogger().Warnf("房间为 %s 推流、编码 %s：内置 WebRTC 引擎(仅支持 H264)无法录制，请改用默认 hls 引擎或 browser 引擎",
				mediaTransport, codec)
		} else {
			l.GetLogger().Debugf("房间为 %s 推流、编码 %s（当前 %s 引擎可正常录制）", mediaTransport, codec, engine)
		}
	}

	headers := map[string]string{
		"User-Agent": userAgent,
		"Referer":    referer,
		"Origin":     strings.TrimSuffix(referer, "/"),
	}
	// 把 Cookie 透传给录制器（WebRTC 信令握手会带上，用于解除 1 小时限制）
	if cookieStr := buildCookieHeader(l.cookieKVs()); cookieStr != "" {
		headers["Cookie"] = cookieStr
	}

	// 收集清晰度：source（最高）置顶，其余按平台 presets 顺序（已是高→低），过滤模糊档。
	qualities := make([]string, 0, 6)
	qualities = append(qualities, "source")
	for _, p := range settings.Get("presets").Array() {
		name := p.String()
		if name == "" || strings.Contains(name, "blurred") || name == "source" {
			continue
		}
		qualities = append(qualities, name)
	}

	streams := make([]*live.StreamUrlInfo, 0, len(qualities))
	for _, q := range qualities {
		w, h := presetDimensions(q, srcW, srcH)
		fps := srcFPS
		if strings.HasSuffix(q, "60") {
			fps = 60
		} else if q != "source" {
			fps = 30
		}
		streamURL, perr := url.Parse(fmt.Sprintf("webrtc://%s/%s?quality=%s", webrtcHost, modelID, url.QueryEscape(q)))
		if perr != nil {
			continue
		}
		s := &live.StreamUrlInfo{
			Url:         streamURL,
			Name:        q,
			Description: q,
			Quality:     q,
			Format:      "webrtc",
			Width:       w,
			Height:      h,
			FrameRate:   fps,
			Codec:       codec,
			AudioCodec:  "opus",
			AttributesForStreamSelect: map[string]string{
				"format":      "webrtc",
				"quality_key": q,
			},
			HeadersForDownloader: headers,
		}
		if q == "source" {
			s.Bitrate = srcBitrate
		}
		streams = append(streams, s)
	}
	if len(streams) == 0 {
		return nil, fmt.Errorf("boyfriend: 未能构造任何可用清晰度")
	}
	return streams, nil
}

// presetDimensions 把清晰度预设名映射到分辨率。source 用平台给出的源分辨率。
func presetDimensions(preset string, srcW, srcH int) (int, int) {
	switch {
	case preset == "source":
		return srcW, srcH
	case strings.HasPrefix(preset, "1080"):
		return 1920, 1080
	case strings.HasPrefix(preset, "720"):
		return 1280, 720
	case strings.HasPrefix(preset, "480"):
		return 854, 480
	case strings.HasPrefix(preset, "360"):
		return 640, 360
	case strings.HasPrefix(preset, "240"):
		return 426, 240
	case strings.HasPrefix(preset, "160"):
		return 284, 160
	}
	return 0, 0
}

func buildCookieHeader(kv map[string]string) string {
	if len(kv) == 0 {
		return ""
	}
	parts := make([]string, 0, len(kv))
	for k, v := range kv {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, "; ")
}
