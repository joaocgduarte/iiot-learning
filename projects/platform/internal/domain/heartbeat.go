package domain

import "context"

type Heartbeat struct {
	Msg string
	Num int64
}

type HeartbeatHandler interface {
	Start(ctx context.Context) <-chan Heartbeat
}
