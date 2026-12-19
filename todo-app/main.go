// Command todo-app is the course project web server (DevOps with Kubernetes).
//
// Since exercise 1.12 the page shows a random picture from Lorem Picsum. It is
// cached at IMAGE_PATH, on a persistent volume, and replaced after IMAGE_TTL
// (default 10m). POST /shutdown stops the server so the container restart can be
// tested; Kubernetes starts it again and the cached image is still there.
package main

import (
	"context"
	_ "embed"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	defaultPort      = "3000"
	defaultImagePath = "/usr/src/app/files/image.jpg"
	defaultImageURL  = "https://picsum.photos/1200"
	defaultImageTTL  = 10 * time.Minute
)

//go:embed index.html
var indexHTML []byte

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := getenv("PORT", defaultPort)
	ttl := defaultImageTTL
	if v := os.Getenv("IMAGE_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			log.Fatalf("IMAGE_TTL: %v", err)
		}
		ttl = d
	}
	images, err := newImageCache(getenv("IMAGE_PATH", defaultImagePath), getenv("IMAGE_URL", defaultImageURL), ttl)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})
	mux.Handle("GET /image", images)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	// Test hook (exercise 1.12): exit as if the container had crashed.
	mux.HandleFunc("POST /shutdown", func(w http.ResponseWriter, r *http.Request) {
		log.Print("Shutdown requested")
		w.WriteHeader(http.StatusAccepted)
		stop()
	})

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()
	log.Printf("Server started in port %s", port)

	select {
	case err := <-errCh:
		log.Fatalf("server error: %v", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Print("Server stopped")
}
