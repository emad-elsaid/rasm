// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("FileBrowserMappingAndCallbacks", func(t *testing.T) {
		dir := t.TempDir()
		root := column.New(column.Opt{})
		ctx := coretest.Bind(root)
		changedDir := ""
		var submitted []string
		submittedSet := false
		fb := New(dir, Opt{
			Mode:     FBModeSave,
			File:     "out.png",
			Multiple: true,
			Filters:  []string{"Images\t*.png *.jpg"},
			OnChange: func(d string) { changedDir = d },
			OnSubmit: func(paths []string) { submitted, submittedSet = paths, true },
		})
		root.Add(fb)
		require.Equal(t, "filebrowser", fb.Type())
		require.Equal(t, dir, strings.TrimSuffix(fb.Dir(), "/"))
		require.Equal(t, "out.png", fb.File())
		require.Equal(t, FBModeSave, fb.Mode())
		require.True(t, fb.Multiple())
		require.Equal(t, FBStateBrowsing, fb.State())
		require.False(t, fb.ShowHidden())

		ctx.Deliver(fb, kit.NewEvent(fb, kit.EvChange, nil, 0, 0))
		require.Equal(t, dir, strings.TrimSuffix(changedDir, "/"))
		ctx.Deliver(fb, kit.NewEvent(fb, kit.EvSubmit, nil, 0, 0))
		require.True(t, submittedSet)
		require.Empty(t, submitted)

		other := t.TempDir()
		fb.SetDir(other)
		require.Equal(t, other, strings.TrimSuffix(fb.Dir(), "/"))
		fb.SetFile("next.png")
		require.Equal(t, "next.png", fb.File())
		fb.SetShowHidden(true)
		require.True(t, fb.ShowHidden())
		fb.Refresh()
		fb.CancelDialog()
		require.Equal(t, FBStateCancelled, fb.State())
		require.Empty(t, fb.Result())

		exp := expandUser("~/renders")
		require.NotEqual(t, "~/renders", exp)
		require.Equal(t, "plain/path", expandUser("plain/path"))
	})

	t.Run("FilebrowserSharesStateWithOwnedWidgets", func(t *testing.T) {
		w := New("", Opt{})
		f := w.state
		require.NotNil(t, f)
		require.Same(t, w, f.Self)
		require.Same(t, f, filemodel.Of(w.List().FileLink()))

		for i, n := range w.lists {
			model, category := filemodel.Places(n.FileLink())
			require.Same(t, f, model)
			require.Equal(t, FBCategory(i), category)
		}
	})
}

func TestFileDialog(t *testing.T) {
	t.Run("FileDialogWithoutHost", func(t *testing.T) {
		paths, count, err := FileDialog(nil, "open", FBModeOpen, "", "", nil, false)
		require.ErrorIs(t, err, kit.ErrNoHost)
		require.Nil(t, paths)
		require.Equal(t, -1, count)
	})

	t.Run("FileDialogPumpStops", func(t *testing.T) {
		window := &dialogWindow{}
		paths, count, err := FileDialog(func(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
			require.Equal(t, "Open", title)
			require.NotNil(t, ctx)
			require.Positive(t, w)
			require.Positive(t, h)

			return window, nil
		}, "", FBModeOpen, "", "", nil, false)
		require.NoError(t, err)
		require.Nil(t, paths)
		require.Zero(t, count)
		require.Equal(t, 1, window.shown)
		require.Equal(t, 1, window.pumped)
		require.Equal(t, 1, window.closed)
		require.Equal(t, 1, window.freed)
	})
}

type dialogWindow struct {
	kit.HostWindow
	open   bool
	shown  int
	pumped int
	closed int
	freed  int
}

func (w *dialogWindow) Show() {
	w.open = true
	w.shown++
}

func (w *dialogWindow) IsOpen() bool {
	return w.open
}

func (w *dialogWindow) Pump() int {
	w.pumped++

	return 0
}

func (w *dialogWindow) Close() {
	w.open = false
	w.closed++
}

func (w *dialogWindow) Free() {
	w.freed++
}
