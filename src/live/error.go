package live

import (
	"errors"
)

var (
	ErrRoomNotExist         = errors.New("room not exists")
	ErrRoomIdentityMismatch = errors.New("主播 ID 与历史记录不符，已停止解析")
	ErrRoomUrlIncorrect     = errors.New("room url incorrect")
	ErrInternalError        = errors.New("internal error")
	ErrNotImplemented       = errors.New("not implemented")
	ErrLiveOffline          = errors.New("live is offline")
)
