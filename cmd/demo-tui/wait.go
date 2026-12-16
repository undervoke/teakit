package main

import (
	"context"
	"time"

	"github.com/undervoke/teakit"
)

func demoWait(ctx context.Context) (string, error) {
	cfg := teakit.WaitConfig{
		Title: "Looking up your repositories…",
		Hint:  "esc cancel",
	}
	return teakit.Wait(ctx, cfg, func(ctx context.Context) (string, error) {
		select {
		case <-time.After(3 * time.Second):
			return "4 repositories", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	})
}
