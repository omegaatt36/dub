//go:build darwin || linux

package fs

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestOpenFileRejectsFIFOWithoutBlocking(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "names.txt")
	require.NoError(t, unix.Mkfifo(fifo, 0o600))

	done := make(chan error, 1)
	go func() {
		rc, err := (&OSFileSystem{}).OpenFile(fifo)
		if rc != nil {
			_ = rc.Close()
		}
		done <- err
	}()

	select {
	case err := <-done:
		require.ErrorContains(t, err, "not a regular file")
	case <-time.After(time.Second):
		t.Fatal("OpenFile blocked on FIFO")
	}
}
