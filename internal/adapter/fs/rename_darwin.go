package fs

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func formatStatIdentity(stat *unix.Stat_t) (string, error) {
	if stat.Btim.Sec <= 0 && stat.Btim.Nsec <= 0 {
		return "", fmt.Errorf("filesystem does not provide stable entry birth identity")
	}
	return fmt.Sprintf("%d:%d:%d:%d:%d", stat.Dev, stat.Ino, stat.Mode&unix.S_IFMT, stat.Btim.Sec, stat.Btim.Nsec), nil
}

func entryIdentity(fd int, name string) (string, error) {
	var stat unix.Stat_t
	if err := unix.Fstatat(fd, name, &stat, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return "", err
	}
	return formatStatIdentity(&stat)
}

func fileIdentity(fd int) (string, error) {
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return "", err
	}
	return formatStatIdentity(&stat)
}

func directoryCaseSensitive(fd int) (bool, bool) {
	// Darwin <unistd.h>: _PC_CASE_SENSITIVE. x/sys does not export it.
	const pcCaseSensitive = 11
	value, err := unix.Fpathconf(fd, pcCaseSensitive)
	return value == 1, err == nil && (value == 0 || value == 1)
}

func renameExclusive(oldFD int, oldName string, newFD int, newName string) error {
	return unix.RenameatxNp(oldFD, oldName, newFD, newName, unix.RENAME_EXCL)
}
