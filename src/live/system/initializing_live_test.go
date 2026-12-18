package system

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/bluele/gcache"
	"github.com/stretchr/testify/require"

	"github.com/bililive-go/bililive-go/src/live"
)

type retryLive struct {
	live.Live
	fail bool
}

func (l *retryLive) GetInfo() (*live.Info, error) {
	if l.fail {
		return nil, errors.New("temporary error")
	}
	return &live.Info{Live: l, HostName: "abc"}, nil
}

func TestInitializingInfoRetry(t *testing.T) {
	source := &retryLive{fail: true}
	room, err := new(builder).Build(source, &url.URL{Path: "/12345"})
	require.NoError(t, err)
	initRoom := room.(*InitializingLive)
	initRoom.SetCachedInfo("cached", "room")
	cache := gcache.New(1).LRU().Build()
	wrapped := live.NewWrappedLive(context.Background(), room, cache)
	info, err := wrapped.GetInfo()
	require.NoError(t, err)
	require.True(t, info.Initializing)
	require.Equal(t, "cached", info.HostName)
	require.NotEmpty(t, info.LastError)
	require.False(t, initRoom.IsFinished())

	source.fail = false
	info, err = wrapped.GetInfo()
	require.NoError(t, err)
	require.True(t, initRoom.IsFinished())
	require.False(t, info.Initializing)
	require.Empty(t, info.LastError)
	require.Equal(t, "abc", info.HostName)
}
