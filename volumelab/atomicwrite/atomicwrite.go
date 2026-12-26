// Package atomicwrite is the writeAtomic example from volumes-deep-dive.md
// (section 15): readers of a file on a volume see the old or the new content,
// never half of it, even if the pod is killed mid-write.
package atomicwrite

import (
	"os"
	"path/filepath"
)

// WriteFile replaces path with data by writing a temporary file and renaming it.
func WriteFile(path string, data []byte) (err error) {
	// Same directory, so same filesystem: rename across mounts fails with EXDEV.
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(f.Name())
		}
	}()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Chmod(0o644); err != nil { // CreateTemp uses 0600
		return err
	}
	if err = f.Sync(); err != nil { // reach the disk before the rename does
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
