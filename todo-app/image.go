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
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// maxImageBytes caps a download so a bad response cannot fill the volume.
const maxImageBytes = 20 << 20

// imageCache keeps one image from url at path (on a persistent volume) and
// replaces it once it is older than ttl. The file's modification time is the
// time it was fetched, so the age survives container restarts.
//
// A stale image is served one last time while a new one downloads in the
// background; the next request gets the new image.
type imageCache struct {
	path   string
	url    string
	ttl    time.Duration
	client *http.Client

	mu         sync.Mutex  // serialises downloads
	refreshing atomic.Bool // a background refresh is running
}

func newImageCache(path, url string, ttl time.Duration) (*imageCache, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return &imageCache{
		path:   path,
		url:    url,
		ttl:    ttl,
		client: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// ServeHTTP serves the cached image, downloading it first if there is none.
func (c *imageCache) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f, err := os.Open(c.path)
	if errors.Is(err, fs.ErrNotExist) {
		if err := c.fetch(r.Context()); err != nil {
			log.Printf("image: %v", err)
			http.Error(w, "cannot fetch image", http.StatusBadGateway)
			return
		}
		f, err = os.Open(c.path)
	}
	if err != nil {
		log.Printf("image: %v", err)
		http.Error(w, "cannot read image", http.StatusInternalServerError)
		return
	}
	defer f.Close() // an open file keeps its content even if a refresh renames over it

	info, err := f.Stat()
	if err != nil {
		log.Printf("image: %v", err)
		http.Error(w, "cannot read image", http.StatusInternalServerError)
		return
	}
	if time.Since(info.ModTime()) >= c.ttl {
		c.refreshInBackground()
	}

	// Revalidate on every load: Last-Modified changes when the image does.
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeContent(w, r, filepath.Base(c.path), info.ModTime(), f)
}

func (c *imageCache) refreshInBackground() {
	if !c.refreshing.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer c.refreshing.Store(false)
		if err := c.fetch(context.Background()); err != nil {
			log.Printf("image refresh: %v", err) // keep serving the old image
		}
	}()
}

// fetch downloads a new image unless a fresh one is already cached.
func (c *imageCache) fetch(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if info, err := os.Stat(c.path); err == nil && time.Since(info.ModTime()) < c.ttl {
		return nil // another request fetched it while we waited
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req) // follows picsum's redirect to the actual image
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", c.url, resp.Status)
	}

	// Write to a temp file and rename it, so readers never see a partial image.
	tmp, err := os.CreateTemp(filepath.Dir(c.path), ".image-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	n, err := io.Copy(tmp, io.LimitReader(resp.Body, maxImageBytes+1))
	if err == nil && n > maxImageBytes {
		err = fmt.Errorf("image larger than %d bytes", maxImageBytes)
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), c.path); err != nil {
		return err
	}
	log.Printf("image: fetched %d bytes from %s", n, c.url)
	return nil
}
