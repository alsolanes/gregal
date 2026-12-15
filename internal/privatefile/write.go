// Package privatefile replaces private settings without truncating the last
// usable copy if a write fails or the app is interrupted.
package privatefile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Write replaces an ordinary file via a synced, owner-only sibling. Keep
// intentional links to shared configs intact and reject broken links. Never
// unlink the old settings when the OS refuses a rename.
func Write(path string, data []byte) error {
	info, err := os.Lstat(path)
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
		info, err = os.Stat(path)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if info != nil && (!info.Mode().IsRegular() || info.Mode().Perm()&0222 == 0) {
		return fmt.Errorf("cannot replace %s: %w", path, os.ErrPermission)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".gregal-settings-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
