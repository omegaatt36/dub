//go:build darwin

package fs

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestFormatStatIdentityValidatesBirthTime(t *testing.T) {
	for _, tc := range []struct {
		name      string
		sec, nsec int64
		wantErr   bool
	}{
		{"zero", 0, 0, true},
		{"negative sec", -1, 0, true},
		{"valid nsec", 0, 123, false},
		{"valid sec", 1700000000, 42, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stat := unix.Stat_t{
				Dev:  1,
				Ino:  2,
				Mode: unix.S_IFREG,
				Btim: unix.Timespec{Sec: tc.sec, Nsec: tc.nsec},
			}
			id, err := formatStatIdentity(&stat)
			if tc.wantErr {
				require.ErrorContains(t, err, "birth identity")
				require.Empty(t, id)
			} else {
				require.NoError(t, err)
				require.NotEmpty(t, id)
			}
		})
	}
}
