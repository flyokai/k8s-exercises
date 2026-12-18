// Command log-output generates a random string on startup and prints it with a
// timestamp every 5 seconds (DevOps with Kubernetes, exercises 1.1 / 1.3).
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	"uuid"
)

const interval = 5 * time.Second

func main() {
	id := uuid.New().String()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		fmt.Printf("%s: %s\n", time.Now().UTC().Format("2006-01-02T15:04:05.000Z07:00"), id)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
