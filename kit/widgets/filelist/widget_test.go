// SPDX-License-Identifier: GPL-3.0-or-later

package filelist

import (
	"os"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
	"github.com/stretchr/testify/require"
)

func TestStandaloneKeys(t *testing.T) {
	t.Chdir(t.TempDir())
	w := New()
	require.NotNil(t, filemodel.Of(w))
	require.Same(t, w, filemodel.Of(w).List)
	require.Equal(t, -1, w.RenameRow)
	w.RenameRow = 3
	require.Equal(t, 3, w.RenameRow)

	for _, k := range filemodel.KeymapTable {
		require.Zero(t, w.Key(&kit.InputEvent{Keysym: k.Keysym, Mods: k.Mods}), k.Keysym)
	}

	entries, err := os.ReadDir(".")
	require.NoError(t, err)
	require.Empty(t, entries, "an unbound listing must not modify the working directory")
}
