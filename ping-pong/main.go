// Command ping-pong answers GET /pingpong with "pong N", where N counts the
// requests answered so far, starting at 0 (DevOps with Kubernetes, exercise 1.9).
// The counter lives in memory and resets when the pod restarts.
// Port comes from PORT (default 3000).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	var counter atomic.Int64

	mux := http.NewServeMux()
	// The Ingress forwards the path unchanged, so the app serves /pingpong itself.
	mux.HandleFunc("GET /pingpong", func(w http.ResponseWriter, r *http.Request) {
		n := counter.Add(1) - 1
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "pong %d\n", n)
	})
	srv := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("Server started in port %s", port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
