//go:build darwin || linux

package fs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJournalIdentityBoundToOpenedFile(t *testing.T) {
	for _, create := range []bool{false, true} {
		t.Run(map[bool]string{false: "read", true: "create"}[create], func(t *testing.T) {
			dir, err := filepath.EvalSymlinks(t.TempDir())
			require.NoError(t, err)
			session, err := (&OSFileSystem{}).OpenRenameDirectory(dir)
			require.NoError(t, err)
			defer session.Close()
			d := session.(*renameDirectory)
			path := filepath.Join(dir, journalName)
			if !create {
				require.NoError(t, os.WriteFile(path, []byte("owned"), 0o600))
			}
			d.journalOpened = func() {
				require.NoError(t, os.Rename(path, filepath.Join(dir, "saved")))
				require.NoError(t, os.WriteFile(path, []byte("outside"), 0o600))
			}
			if create {
				require.Error(t, d.CreateJournal([]byte("intent")))
			} else {
				_, err := d.ReadJournal()
				require.Error(t, err)
			}
			require.Error(t, d.RemoveJournal())
			require.NoError(t, os.WriteFile(filepath.Join(dir, "a"), nil, 0o600))
			require.Error(t, d.Rename("a", "b"))
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, "outside", string(data))
		})
	}
}

func TestJournalPublication(t *testing.T) {
	for _, scenario := range []string{"publish", "collision", "replaced temp"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			session, err := (&OSFileSystem{}).OpenRenameDirectory(dir)
			require.NoError(t, err)
			defer session.Close()
			d := session.(*renameDirectory)
			path := filepath.Join(dir, journalName)
			var temp string
			d.journalPrepared = func(name string) {
				temp = filepath.Join(dir, name)
				require.NoFileExists(t, path)
				data, err := os.ReadFile(temp)
				require.NoError(t, err)
				require.Equal(t, "intent", string(data))
				switch scenario {
				case "collision":
					require.NoError(t, os.WriteFile(path, []byte("outside"), 0o600))
				case "replaced temp":
					require.NoError(t, os.Rename(temp, filepath.Join(dir, "saved")))
					require.NoError(t, os.WriteFile(temp, []byte("outside"), 0o600))
				}
			}
			err = d.CreateJournal([]byte("intent"))
			require.NotEmpty(t, temp)
			switch scenario {
			case "publish":
				require.NoError(t, err)
				require.NoFileExists(t, temp)
				data, err := d.ReadJournal()
				require.NoError(t, err)
				require.Equal(t, "intent", string(data))
			case "collision":
				require.Error(t, err)
				require.NoFileExists(t, temp)
				data, err := os.ReadFile(path)
				require.NoError(t, err)
				require.Equal(t, "outside", string(data))
			case "replaced temp":
				require.Error(t, err)
				require.NoFileExists(t, path)
				data, err := os.ReadFile(temp)
				require.NoError(t, err)
				require.Equal(t, "outside", string(data))
			}
		})
	}
}

func TestRenameDirectoryReadDirIsReentrant(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0o600))
	session, err := (&OSFileSystem{}).OpenRenameDirectory(dir)
	require.NoError(t, err)
	defer session.Close()

	first, err := session.ReadDir()
	require.NoError(t, err)
	second, err := session.ReadDir()
	require.NoError(t, err)
	require.Len(t, first, 2)
	require.Len(t, second, 2)
	require.Equal(t, first[0].Name(), second[0].Name())
	require.Equal(t, first[1].Name(), second[1].Name())
}
