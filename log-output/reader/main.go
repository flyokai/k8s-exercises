// Command log-output-reader serves the content of FILE_PATH, written by
// log-output-writer in the same pod, at GET / (DevOps with Kubernetes, exercise 1.10),
// followed by the ping-pong request count from PINGPONG_PATH (exercise 1.11).
// Both files are on a persistent volume shared with the ping-pong pod.
// Port comes from PORT (default 3000).
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	defaultPath         = "/usr/src/app/files/log.txt"
	defaultPingPongPath = "/usr/src/app/files/pingpong.txt"
)

// pingPongs returns the count stored by ping-pong; no file yet means no requests.
func pingPongs(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "0", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func main() {
	path := os.Getenv("FILE_PATH")
	if path == "" {
		path = defaultPath
	}
	pingPath := os.Getenv("PINGPONG_PATH")
	if pingPath == "" {
		pingPath = defaultPingPongPath
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			http.Error(w, "no log line written yet", http.StatusServiceUnavailable)
			return
		case err != nil:
			log.Printf("read %s: %v", path, err)
			http.Error(w, "cannot read log file", http.StatusInternalServerError)
			return
		}
		count, err := pingPongs(pingPath)
		if err != nil {
			log.Printf("read %s: %v", pingPath, err)
			http.Error(w, "cannot read ping-pong count", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "%s\nPing / Pongs: %s\n", strings.TrimSpace(string(data)), count)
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

	log.Printf("Server started in port %s, reading %s and %s", port, path, pingPath)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
