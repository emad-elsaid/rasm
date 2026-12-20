// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
	"github.com/stretchr/testify/require"
)

func TestFilebrowser_SetMode(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644))
	n := New("", Opt{})
	f := n.state
	f.BookmarksPath = filepath.Join(t.TempDir(), "bookmarks.txt")
	filemodel.Navigate(f, dir, false)

	w := n
	require.Equal(t, FBModeOpen, w.Mode())
	w.SetMode(FBModeSave)
	require.Equal(t, FBModeSave, f.Mode)
	require.Equal(t, "Save", f.BExec.Text)

	w.SetMultiple(true)
	require.True(t, w.Multiple())
	w.SetShowHidden(true)
	require.True(t, filemodel.ShowHidden(f))
	require.True(t, w.ShowHidden())
	w.SetSort(FBSortTime)
	require.Equal(t, FBSortTime, f.Sort)
	w.SetInvert(true)
	require.True(t, f.Invert)

	require.Equal(t, f.Nvis, w.Count())
	width, height := w.DialogSize()
	require.Equal(t, fbDialogW*kit.RendererOf(n).Unit(), width)
	require.Equal(t, fbDialogH*kit.RendererOf(n).Unit(), height)

	t.Run("filters", func(t *testing.T) {
		w.SetFilters([]string{"Text\t.txt", "All\t*"})
		require.Len(t, f.Filters, 2)
		require.Equal(t, []string{"Text", "All"}, f.FilterDD.Items)
		w.SetFilter(0)
		require.Zero(t, w.Filter())
	})

	t.Run("file path property", func(t *testing.T) {
		w.SetDir(dir)
		p := filepath.Join(dir, "sub", "name.txt")
		require.NoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0o755))
		w.SetFile(p)
		require.Equal(t, filepath.Join(dir, "sub")+string(os.PathSeparator), f.Dir)
		require.Equal(t, "name.txt", f.Fname.Text)
		require.Equal(t, "name.txt", w.File())
	})

	t.Run("overwrite label", func(t *testing.T) {
		w.SetDir(dir)
		w.SetFile(filepath.Join(dir, "a.txt"))
		w.SetMode(FBModeSave)
		require.Equal(t, "Overwrite", f.BExec.Text) // saving over a file wins
		w.SetFile(filepath.Join(dir, "new.txt"))
		w.SetButton("Pick")
		require.Equal(t, "Pick", f.BExec.Text) // the custom label otherwise
	})

	t.Run("getters", func(t *testing.T) {
		require.Equal(t, f.Dir, w.Dir())
		require.Equal(t, FBSortTime, w.Sort())
		require.True(t, w.Invert())
	})

	t.Run("state", func(t *testing.T) {
		w.SetState(FBStateChosen)
		require.Equal(t, FBStateChosen, f.State)
		w.SetState(FBStateCancelled)
		require.Equal(t, FBStateCancelled, f.State)
		w.SetState(FBStateBrowsing)
		require.Equal(t, FBStateBrowsing, f.State)
	})
}
