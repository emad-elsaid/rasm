// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/internal/filemodel"

	"github.com/emad-elsaid/rasm"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("LightInlineRename", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "example.txt"), nil, 0o600))

		fb := New(dir, Opt{})
		ctx := coretest.Bind(fb)
		t.Cleanup(ctx.Free)

		r := gpu.NewRaster(1000, 620)
		_, drawErr := ctx.Render(r, 1000, 620, true)
		require.NoError(t, drawErr)
		require.True(t, ctx.SetTheme("light"))

		_, drawErr = ctx.Render(r, 1000, 620, false)
		require.NoError(t, drawErr)

		row := fb.List().RowRect(1)
		x, y := row.Xmin+100, row.Ymin+row.H()/2
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)
		ctx.Key("", "F2", 0)
		require.Equal(t, 1, fb.List().RenameRow)

		_, drawErr = ctx.Render(r, 1000, 620, false)
		require.NoError(t, drawErr)
		require.Less(t, r.Pixels()[y*r.Width()+x+50]&255, uint32(65), "rename needs the text field background")
	})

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
		require.Equal(t, dir+string(os.PathSeparator), fb.Dir())
		require.Equal(t, "out.png", fb.File())
		require.Equal(t, FBModeSave, fb.Mode())
		require.True(t, fb.Multiple())
		require.Equal(t, FBStateBrowsing, fb.State())
		require.False(t, fb.ShowHidden())

		ctx.Deliver(fb, rasm.NewEvent(fb, rasm.EvChange, nil, 0, 0))
		require.Equal(t, dir+string(os.PathSeparator), changedDir)
		ctx.Deliver(fb, rasm.NewEvent(fb, rasm.EvSubmit, nil, 0, 0))
		require.True(t, submittedSet)
		require.Empty(t, submitted)

		other := t.TempDir()
		fb.SetDir(other)
		require.Equal(t, other+string(os.PathSeparator), fb.Dir())
		fb.SetFile("next.png")
		require.Equal(t, "next.png", fb.File())
		fb.SetShowHidden(true)
		require.True(t, fb.ShowHidden())
		fb.Refresh()
		fb.CancelDialog()

		require.Equal(t, FBStateCancelled, fb.State())
		require.Empty(t, fb.Result())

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
		require.ErrorIs(t, err, rasm.ErrNoHost)
		require.Nil(t, paths)
		require.Equal(t, -1, count)
	})

	t.Run("FileDialogPumpStops", func(t *testing.T) {
		window := &dialogWindow{}
		paths, count, err := FileDialog(func(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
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
	rasm.HostWindow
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
