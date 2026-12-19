// Command ping-pong answers GET /pingpong with "pong N", where N counts the
// requests answered before this one, starting at 0 (DevOps with Kubernetes,
// exercises 1.9 / 1.11).
// After every request the total number of requests is written to COUNTER_PATH,
// on a persistent volume shared with log-output, and read back on startup, so
// the count survives restarts.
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
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const defaultCounterPath = "/usr/src/app/files/pingpong.txt"

// counter is the request count, mirrored to a file after every change.
type counter struct {
	mu   sync.Mutex
	n    int64
	path string
}

// load reads the stored count; a missing file means 0.
func (c *counter) load() error {
	data, err := os.ReadFile(c.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		return fmt.Errorf("parse %s: %w", c.path, err)
	}
	c.n = n
	return nil
}

// next returns the count before this request and stores the new total.
// The lock keeps file writes in the same order as the increments.
func (c *counter) next() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	prev := c.n
	c.n++
	if err := writeAtomic(c.path, []byte(strconv.FormatInt(c.n, 10)+"\n")); err != nil {
		log.Printf("write %s: %v", c.path, err)
	}
	return prev
}

// writeAtomic writes data to a temp file in the same directory and renames it
// over path, so readers never see a half-written file.
func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".pingpong-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	c := &counter{path: os.Getenv("COUNTER_PATH")}
	if c.path == "" {
		c.path = defaultCounterPath
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := c.load(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	// The Ingress forwards the path unchanged, so the app serves /pingpong itself.
	mux.HandleFunc("GET /pingpong", func(w http.ResponseWriter, r *http.Request) {
		n := c.next()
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

	log.Printf("Server started in port %s, counter %d in %s", port, c.n, c.path)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
