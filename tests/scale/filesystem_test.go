package scale_test

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	"github.com/omegaatt36/dub/app"
	"github.com/omegaatt36/dub/internal/adapter/fs"
	"github.com/omegaatt36/dub/internal/adapter/regex"
	"github.com/omegaatt36/dub/internal/port"
	"github.com/omegaatt36/dub/internal/service"
)

func workspace(t testing.TB) string {
	t.Helper()
	base := os.Getenv("DUB_TEST_VOLUME")
	if base == "" {
		base = t.TempDir()
	}
	base, err := filepath.EvalSymlinks(base)
	require.NoError(t, err)
	dir, err := os.MkdirTemp(base, "dub-probe-")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) }) //nolint:gosec // G703: dir is created by os.MkdirTemp inside the test workspace.
	return dir
}

func TestVolume(t *testing.T) {
	dir := workspace(t)
	disk := &fs.OSFileSystem{}
	scanner := service.NewScannerService(disk)
	rename := service.NewRenamerService(disk)
	for _, name := range []string{"a", "b"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600))
	}
	d, err := disk.OpenRenameDirectory(dir)
	require.NoError(t, err)
	sensitive, known := d.CaseSensitive()
	_, identityErr := d.Identity()
	require.NoError(t, d.Close())
	t.Logf("case sensitive=%t known=%t identity error=%v", sensitive, known, identityErr)
	for step := 0; step < 2; step++ {
		files, err := scanner.Scan(dir)
		require.NoError(t, err)
		require.Len(t, files, 2)
		p, err := rename.PreviewRename(files, []string{"b", "a"}, port.UseProposedExtension)
		if identityErr != nil {
			require.Error(t, err)
			require.NotEmpty(t, os.Getenv("DUB_TEST_VOLUME"), "CI requires stable file identity")
			t.Log("Unsupported volume rejected before rename")
			return
		}
		require.NoError(t, err)
		result := rename.ExecuteRename(p)
		require.True(t, result.Success, result.Message)
		for i, name := range []string{"a", "b"} {
			data, err := os.ReadFile(filepath.Join(dir, name))
			require.NoError(t, err)
			require.Equal(t, [][]string{{"b", "a"}, {"a", "b"}}[step][i], string(data))
		}
		pending, err := rename.RecoveryPending(dir)
		require.NoError(t, err)
		require.False(t, pending)
	}
}

func BenchmarkDirectory(b *testing.B) {
	for _, n := range []int{1000, 10000, 50000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			dir := workspace(b)
			disk := &fs.OSFileSystem{}
			scan := service.NewScannerService(disk)
			filter := service.NewPatternService(&regex.Engine{})
			rename := service.NewRenamerService(disk)
			names := make([]string, n)
			for i := range n {
				names[i] = fmt.Sprintf("photo-%06d.jpg", i)
				require.NoError(b, os.WriteFile(filepath.Join(dir, names[i]), nil, 0o600))
			}
			files, err := scan.Scan(dir)
			require.NoError(b, err)
			require.Len(b, files, n)
			run := func(name string, fn func(*testing.B)) {
				b.Run(name, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						fn(b)
					}
					var usage unix.Rusage
					require.NoError(b, unix.Getrusage(unix.RUSAGE_SELF, &usage))
					rss := float64(usage.Maxrss)
					if runtime.GOOS == "darwin" {
						rss /= 1024
					}
					b.ReportMetric(rss, "process-peak-RSS-KiB")
				})
			}
			run("Scan", func(b *testing.B) { _, err := scan.Scan(dir); require.NoError(b, err) })
			run("Filter", func(b *testing.B) { _, err := filter.MatchFiles(files, "[0-4]$"); require.NoError(b, err) })
			names[0], names[1] = names[1], names[0]
			run("Preview", func(b *testing.B) {
				_, err := rename.PreviewRename(files, names, port.UseProposedExtension)
				require.NoError(b, err)
			})
			desktop := app.NewApp(disk, scan, filter, rename)
			desktop.DropFiles([]string{dir}, "")
			handler := desktop.GetHandler()
			run("Render", func(b *testing.B) {
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, httptest.NewRequestWithContext(b.Context(), "GET", "/api/main", nil))
				require.Equal(b, 200, w.Code)
			})
			// Swap two files so every directory size uses the same journal workload.
			run("Swap", func(b *testing.B) {
				b.StopTimer()
				p, err := rename.PreviewRename(files[:2], names[:2], port.UseProposedExtension)
				require.NoError(b, err)
				b.StartTimer()
				result := rename.ExecuteRename(p)
				require.True(b, result.Success, result.Message)
			})
		})
	}
}
