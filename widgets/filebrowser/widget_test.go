// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("Submission refreshes recent places", func(t *testing.T) {
		dir := t.TempDir()
		fb := New(dir, Opt{Mode: FBModeDirectory})
		fb.SetBookmarksFile(filepath.Join(dir, "bookmarks"))

		s := coretest.New(fb, 1000, 720)

		defer s.Close()

		s.Frame()
		fb.Execute()
		s.Frame()

		recent := fb.state.PlaceMenus[FBCatRecent].Menu
		require.Len(t, recent.Kids, 1)

		other := t.TempDir()
		fb.SetDir(other)
		fb.Execute()
		s.Frame()
		require.Len(t, recent.Kids, 2)
		require.Equal(t, other, filepath.Clean(recent.Kids[0].Desc))

		fb.SetDir(dir)
		fb.Execute()
		s.Frame()
		require.Len(t, recent.Kids, 2)
		require.Equal(t, dir, filepath.Clean(recent.Kids[0].Desc))
	})

	t.Run("Bookmark navigation and deletion", func(t *testing.T) {
		dir, target := t.TempDir(), t.TempDir()
		path := filepath.Join(dir, "bookmarks")
		require.NoError(t, os.WriteFile(path, []byte("[Bookmarks]\n"+target+"\n"), 0o600))

		fb := New(dir, Opt{})
		s := coretest.New(fb, 1000, 720)

		defer s.Close()

		s.Frame()
		fb.SetBookmarksFile(path)
		s.Frame()

		list := fb.state.PlaceMenus[FBCatBookmarks].Menu
		require.Len(t, list.Kids, 1)

		b := list.Kids[0]
		x, y := b.X+b.W/2, b.Y+b.H/2
		s.Motion(x, y, 0)
		require.Same(t, b, s.Ctx.Hover)

		s.Key("", "Return", rasm.Ctrl)
		require.Equal(t, dir, filepath.Clean(fb.Dir()))
		s.KeyRelease("Return", rasm.Ctrl)

		s.Key("", "KP_Enter", 0)
		s.KeyRelease("KP_Enter", 0)
		s.Frame()

		s.Press(x, y, 0)
		s.Release(x+list.W, y, 0)
		require.Equal(t, dir, filepath.Clean(fb.Dir()))

		s.Press(x, y, 0)
		fb.SetBookmarksFile(filepath.Join(dir, "empty"))
		s.Frame()
		require.Empty(t, list.Kids)

		s.Release(x, y, 0)
		require.Equal(t, dir, filepath.Clean(fb.Dir()))

		fb.SetBookmarksFile(path)
		s.Frame()
		s.Click(x, y, 0)
		require.Equal(t, target, filepath.Clean(fb.Dir()))

		s.Frame()
		s.Motion(x, y, 0)
		s.Key("", "Delete", 0)
		s.Frame()
		require.Empty(t, list.Kids)
	})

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
		require.Same(t, f, w.List().Browser())

		for i, menu := range f.PlaceMenus {
			model, category := menu.Places()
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

func TestFilebrowser_SetMode(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o600))

	n := New("", Opt{})
	f := n.state

	f.BookmarksPath = filepath.Join(t.TempDir(), "bookmarks.txt")
	f.Navigate(dir, false)

	w := n
	require.Equal(t, FBModeOpen, w.Mode())
	w.SetMode(FBModeSave)
	require.Equal(t, FBModeSave, f.Mode)
	require.Equal(t, "Save", f.BExec.Text)

	w.SetMultiple(true)
	require.True(t, w.Multiple())
	w.SetShowHidden(true)
	require.True(t, f.ShowHidden())
	require.True(t, w.ShowHidden())
	w.SetSort(FBSortTime)
	require.Equal(t, FBSortTime, f.Sort)
	w.SetInvert(true)
	require.True(t, f.Invert)

	require.Equal(t, f.VisibleCount(), w.Count())

	width, height := w.DialogSize()
	require.Equal(t, fbDialogW*rasm.RendererOf(n).Unit(), width)
	require.Equal(t, fbDialogH*rasm.RendererOf(n).Unit(), height)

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
		require.NoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0o750))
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
