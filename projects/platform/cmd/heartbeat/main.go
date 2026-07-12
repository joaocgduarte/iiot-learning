package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/joaogcduarte/iiot-platform/internal/heartbeat/service"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				t := a.Value.Time()
				a.Value = slog.StringValue(t.Format(time.RFC3339))
			}
			return a
		},
	}))

	slog.SetDefault(logger)
	// Start heartbeat service
	heartbeatService := service.New(time.Second)
	msgs := heartbeatService.Start(ctx)

	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		for hb := range msgs {
			slog.Info(hb.Msg, "tick", hb.Num)
		}
		wg.Done()
	}()

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)

	<-sigs
	cancel()

	wg.Wait()
	slog.Info("stopped service")
}
