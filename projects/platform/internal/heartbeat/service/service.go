package service

import (
	"context"
	"time"

	"github.com/joaogcduarte/iiot-platform/internal/domain"
)

type heartbeatService struct {
	d time.Duration
	c int64
}

func New(d time.Duration) domain.HeartbeatHandler {
	return &heartbeatService{
		d: d,
		c: 0,
	}
}

func (h *heartbeatService) Start(ctx context.Context) <-chan domain.Heartbeat {
	t := time.NewTicker(h.d)
	resChan := make(chan domain.Heartbeat)

	go func() {
		defer t.Stop()
		defer close(resChan)

		for {
			select {
			case <-t.C:
				h.beat(ctx, resChan)
			case <-ctx.Done():
				return
			}
		}
	}()
	return resChan
}

func (h *heartbeatService) beat(ctx context.Context, ch chan domain.Heartbeat) {
	h.c++
	hb := domain.Heartbeat{
		Num: int64(h.c),
		Msg: "heartbeat",
	}

	select {
	case ch <- hb:
	case <-ctx.Done():
		return
	}
}
