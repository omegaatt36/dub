//go:build darwin || linux

package fs

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/sys/unix"
)

func openRegularFile(path string) (io.ReadCloser, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		_ = f.Close()
		return nil, fmt.Errorf("not a regular file")
	}
	_ = unix.SetNonblock(fd, false)
	return f, nil
}
