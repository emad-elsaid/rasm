// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExpandUser(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	require.Equal(t, filepath.Join(home, "renders"), expandUser("~/renders"))
	require.Equal(t, "~unknown:invalid/renders", expandUser("~unknown:invalid/renders"))

	want := "~root/renders"
	data, err := os.ReadFile("/etc/passwd")

	if !os.IsNotExist(err) {
		require.NoError(t, err)

		if match := regexp.MustCompile(`(?m)^root:(?:[^:\n]*:){4}([^:\n]*)`).FindSubmatch(data); match != nil {
			want = filepath.Join(string(match[1]), "renders")
		}
	}

	require.Equal(t, want, expandUser("~root/renders"))
}
