package service

import (
	"fmt"
	"os"
	"syscall"
)

// Android may stop the app during an update or before the PID reaches disk.
// The kernel releases this lock on process death, even for an empty legacy
// file. Keep its inode in place so competing starts always lock the same file.
func acquireLease(path string) (*Lease, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("servei ja en marxa o lock ocupat: %w", err)
	}
	if err := f.Truncate(0); err != nil {
		_ = f.Close()
		return nil, err
	}
	if _, err := fmt.Fprintf(f, "%d\n", os.Getpid()); err != nil {
		_ = f.Close()
		return nil, err
	}
	return &Lease{file: f, path: path, pid: os.Getpid()}, nil
}

func (l *Lease) Release() error {
	if l == nil || l.file == nil {
		return nil
	}
	return l.file.Close()
}
