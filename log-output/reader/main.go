// Command log-output-reader serves the content of FILE_PATH, written by
// log-output-writer in the same pod, at GET / (DevOps with Kubernetes, exercise 1.10),
// followed by the ping-pong request count, fetched over HTTP from PINGPONG_URL
// (exercise 2.1). The content of the file INFO_PATH and the env variable MESSAGE,
// both from a ConfigMap, come first (exercise 2.5).
// Port comes from PORT (default 3000).
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	defaultPath        = "/usr/src/app/files/log.txt"
	defaultInfoPath    = "/etc/log-output/information.txt"
	defaultPingPongURL = "http://ping-pong-svc:2346/pings"
)

// client bounds how long a slow or unreachable ping-pong can delay a response.
var client = &http.Client{Timeout: 3 * time.Second}

// pingPongs asks ping-pong for the number of pongs so far.
func pingPongs(ctx context.Context, url string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64))
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(strings.TrimSpace(string(body)), 10, 64)
}

func main() {
	path := os.Getenv("FILE_PATH")
	if path == "" {
		path = defaultPath
	}
	infoPath := os.Getenv("INFO_PATH")
	if infoPath == "" {
		infoPath = defaultInfoPath
	}
	message := os.Getenv("MESSAGE")
	pingURL := os.Getenv("PINGPONG_URL")
	if pingURL == "" {
		pingURL = defaultPingPongURL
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
		// Read on every request: the kubelet updates the file when the ConfigMap changes.
		info, err := os.ReadFile(infoPath)
		if err != nil {
			log.Printf("read %s: %v", infoPath, err)
			http.Error(w, "cannot read information file", http.StatusInternalServerError)
			return
		}
		count, err := pingPongs(r.Context(), pingURL)
		if err != nil {
			log.Printf("ping-pong count: %v", err)
			http.Error(w, "cannot get ping-pong count", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "file content: %s\nenv variable: MESSAGE=%s\n%s\nPing / Pongs: %d\n",
			strings.TrimSpace(string(info)), message, strings.TrimSpace(string(data)), count)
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

	log.Printf("Server started in port %s, reading %s, %s and %s", port, path, infoPath, pingURL)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
