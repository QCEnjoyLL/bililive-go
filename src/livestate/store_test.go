package livestate

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSQLiteStoreOpenSessionsAndBatchHeartbeat(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "lives.db")
	store, err := NewSQLiteStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	ctx := context.Background()
	now := time.Now().Truncate(time.Second)

	require.NoError(t, store.UpsertLiveRoom(ctx, &LiveRoom{
		LiveID:      "room-1",
		URL:         "https://zh.boyfriend.show/test",
		Platform:    "BoyFriend",
		HostName:    "host1",
		RoomName:    "room1",
		IsRecording: true,
	}))
	require.NoError(t, store.UpsertLiveRoom(ctx, &LiveRoom{
		LiveID:      "room-2",
		URL:         "https://live.bilibili.com/123",
		Platform:    "哔哩哔哩",
		HostName:    "host2",
		RoomName:    "room2",
		IsRecording: true,
	}))

	_, err = store.StartSession(ctx, "room-1", "host1", "room1", now)
	require.NoError(t, err)

	openSessions, err := store.GetOpenSessions(ctx)
	require.NoError(t, err)
	require.Len(t, openSessions, 1)
	require.Equal(t, "room-1", openSessions[0].LiveID)
	require.Equal(t, "host1", openSessions[0].HostName)
	require.Equal(t, "room1", openSessions[0].RoomName)

	hb := now.Add(10 * time.Second)
	require.NoError(t, store.UpdateHeartbeatsBatch(ctx, []string{"room-1", "room-2"}, hb))

	r1, err := store.GetLiveRoom(ctx, "room-1")
	require.NoError(t, err)
	require.Equal(t, hb.Unix(), r1.LastHeartbeat.Unix())

	r2, err := store.GetLiveRoom(ctx, "room-2")
	require.NoError(t, err)
	require.Equal(t, hb.Unix(), r2.LastHeartbeat.Unix())
}
