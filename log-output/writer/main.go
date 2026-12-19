// Command log-output-writer generates a random string on startup and, every 5
// seconds, writes it with a timestamp to FILE_PATH and to stdout
// (DevOps with Kubernetes, exercises 1.1 / 1.3 / 1.10).
// The file holds only the latest line; it is replaced atomically so the reader
// container never sees a half-written file.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	"uuid"
)

const (
	interval    = 5 * time.Second
	timeLayout  = "2006-01-02T15:04:05.000Z07:00"
	defaultPath = "/usr/src/app/files/log.txt"
)

// writeAtomic writes data to a temp file in the same directory and renames it over path.
func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".log-*.tmp")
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
	path := os.Getenv("FILE_PATH")
	if path == "" {
		path = defaultPath
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatal(err)
	}

	id := uuid.New().String()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		line := fmt.Sprintf("%s: %s", time.Now().UTC().Format(timeLayout), id)
		fmt.Println(line)
		if err := writeAtomic(path, []byte(line+"\n")); err != nil {
			log.Printf("write %s: %v", path, err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
