// Command log-output generates a random string on startup and prints it with a
// timestamp every 5 seconds (DevOps with Kubernetes, exercises 1.1 / 1.3).
// It also serves the current status over HTTP (exercise 1.7): GET / returns
// the latest timestamp and the random string. Port comes from PORT (default 3000).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	"uuid"
)

const (
	interval   = 5 * time.Second
	timeLayout = "2006-01-02T15:04:05.000Z07:00"
)

// status holds the most recent log line, shared between the ticker and the HTTP handler.
type status struct {
	mu   sync.RWMutex
	line string
}

func (s *status) set(line string) {
	s.mu.Lock()
	s.line = line
	s.mu.Unlock()
}

func (s *status) get() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.line
}

func main() {
	id := uuid.New().String()
	st := &status{}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, st.get())
	})
	srv := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Printf("Server started in port %s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		line := fmt.Sprintf("%s: %s", time.Now().UTC().Format(timeLayout), id)
		st.set(line)
		fmt.Println(line)
		select {
		case <-ctx.Done():
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = srv.Shutdown(shutdownCtx)
			return
		case <-ticker.C:
		}
	}
}
