package app

import (
	"fmt"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	osfs "github.com/omegaatt36/dub/internal/adapter/fs"
	"github.com/omegaatt36/dub/internal/port"
	"github.com/omegaatt36/dub/internal/service"
)

type syncFailureFS struct{ osfs.OSFileSystem }

func (fs *syncFailureFS) OpenRenameDirectory(path string) (port.RenameDirectory, error) {
	d, err := fs.OSFileSystem.OpenRenameDirectory(path)
	if err != nil {
		return nil, err
	}
	return &syncFailureDirectory{d}, nil
}

type syncFailureDirectory struct{ port.RenameDirectory }

func (d *syncFailureDirectory) RemoveJournal() error {
	if err := d.RenameDirectory.RemoveJournal(); err != nil {
		return err
	}
	return fmt.Errorf("injected: %w", port.ErrJournalRemovalSync)
}

func TestExecuteAndUndoAfterJournalRemovalSyncFailure(t *testing.T) {
	a, dir := newUXApp(t)
	a.renamer = service.NewRenamerService(&syncFailureFS{})
	renderPost(t, a, "/api/names/generate", url.Values{"template": {"new_{index}"}})
	body := renderPost(t, a, "/api/execute", nil)
	require.Contains(t, body, "Warning: Directory sync failed")
	require.True(t, a.state.CanUndo)
	require.False(t, a.state.RecoveryPending)
	history := a.state.LastRenameHistory
	require.Len(t, history, 3)
	for _, p := range history {
		require.FileExists(t, p.NewPath)
		require.NoFileExists(t, p.OriginalPath)
	}
	body = renderPost(t, a, "/api/undo", nil)
	require.Contains(t, body, "Warning: Directory sync failed")
	require.False(t, a.state.CanUndo)
	require.False(t, a.state.RecoveryPending)
	require.NoFileExists(t, filepath.Join(dir, ".dub-rename-journal"))
	for _, p := range history {
		require.FileExists(t, p.OriginalPath)
		require.NoFileExists(t, p.NewPath)
	}
}
