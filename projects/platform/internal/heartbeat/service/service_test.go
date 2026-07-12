package service

import (
	"context"
	"testing"
	"time"

	"github.com/joaogcduarte/iiot-platform/internal/domain"
)

var _ domain.HeartbeatHandler = (*heartbeatService)(nil)

func TestHeartbeatService_Start_EmitsIncrementingBeats(t *testing.T) {
	svc := New(5 * time.Millisecond)
	msgs := svc.Start(t.Context())

	for want := int64(1); want <= 3; want++ {
		select {
		case hb := <-msgs:
			if hb.Msg != "heartbeat" {
				t.Fatalf("Msg = %q, want %q", hb.Msg, "heartbeat")
			}
			if hb.Num != want {
				t.Fatalf("Num = %d, want %d", hb.Num, want)
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for heartbeat")
		}
	}
}

func TestHeartbeatService_Start_ClosesChannelOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	svc := New(5 * time.Millisecond)
	msgs := svc.Start(ctx)

	<-msgs // make sure the producer goroutine is running
	cancel()

	done := make(chan struct{})
	go func() {
		for range msgs {
			// drain any in-flight beat until the channel is closed
		}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for heartbeat channel to close")
	}
}

func TestHeartbeatService_Start_NoBeatsAfterImmediateCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	svc := New(time.Hour) // long enough that a tick would never fire naturally
	msgs := svc.Start(ctx)

	select {
	case _, ok := <-msgs:
		if ok {
			t.Fatal("expected no heartbeats after cancelling context before start")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for heartbeat channel to close")
	}
}
