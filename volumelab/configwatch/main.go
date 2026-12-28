// Command configwatch is the watchConfig example from volumes-deep-dive.md
// (section 11): it reloads /cfg/app.conf on each ConfigMap update. It has its own
// module so that the apps in this repository stay free of dependencies.
package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

// watchConfig calls reload each time the kubelet swaps in a new version of the
// volume mounted at dir.
func watchConfig(ctx context.Context, dir string, reload func() error) error {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	if err := w.Add(dir); err != nil { // the directory, not the file
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case ev, ok := <-w.Events:
			if !ok {
				return nil
			}
			if filepath.Base(ev.Name) != "..data" || !ev.Has(fsnotify.Create) {
				continue
			}
			if err := reload(); err != nil {
				log.Printf("config reload failed, keeping the old one: %v", err)
			}
		case err, ok := <-w.Errors:
			if !ok {
				return nil
			}
			log.Printf("config watch: %v", err)
		}
	}
}

func main() {
	reload := func() error {
		b, err := os.ReadFile("/cfg/app.conf")
		if err == nil {
			log.Printf("loaded %q", b)
		}
		return err
	}
	if err := reload(); err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	log.Fatal(watchConfig(ctx, "/cfg", reload))
}
