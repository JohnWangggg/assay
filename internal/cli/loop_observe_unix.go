//go:build unix

package cli

import (
	"os"
	"syscall"
)

func openObservation(path string) (*os.File, error) {
	// Never follow a swapped final symlink or block if a FIFO replaces the log.
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	if f == nil {
		_ = syscall.Close(fd)
		return nil, os.ErrInvalid
	}
	info, err := f.Stat()
	if err != nil || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		f.Close()
		return nil, os.ErrInvalid
	}
	return f, nil
}
