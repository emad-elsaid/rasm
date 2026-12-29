// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/fsmenu"
	"github.com/stretchr/testify/require"
)

type dialogWindow struct {
	rasm.HostWindow

	open   bool
	shown  int
	pumped int
	closed int
	freed  int
}

func TestFilebrowser_Layout(t *testing.T) {
	fb := rasm.Init(&Filebrowser{Directory: t.TempDir()})
	defer fb.Free()

	rd := rasm.NewRenderer()

	rd.ViewScale = 1.25
	rasm.Layout(fb, rd, rasm.Tight(800.5, 480.5)).At(rd, 0.25, 0.75)

	f := fb.state
	require.InDelta(t, 245.25, f.List.Box().LayoutRect.Xmin, 0.0001)
	require.InDelta(t, 52.2, f.List.Box().LayoutRect.Ymin, 0.0001)
	require.InDelta(
		t,
		fb.Box().LayoutRect.Ymax-(fbBarScale+2*fbMargin)*rd.LayoutUnit(),
		f.List.Box().LayoutRect.Ymax,
		0.0001,
	)
	require.InDelta(t, f.BPrev.Box().LayoutRect.Xmax, f.BNext.Box().LayoutRect.Xmin, 0.0001)
	require.Equal(t, f.BPrev.Box().X+f.BPrev.Box().W, f.BNext.Box().X)

	u := rd.LayoutUnit()
	rasm.Layout(fb, rd, rasm.Tight(20*u, 18*u)).At(rd, 0, 0)
	require.InDelta(t, (20-fbMargin)*u, f.BHidden.Box().LayoutRect.Xmax, 0.001)
	require.InDelta(t, f.BHidden.Box().LayoutRect.Xmin-fbSpace*u, f.SearchF.Box().LayoutRect.Xmax, 0.001)
}

func TestFilebrowser_Init(t *testing.T) {
	t.Run("Only the browser can release its controls", func(t *testing.T) {
		fb := rasm.Init(&Filebrowser{Directory: t.TempDir()})
		defer fb.Free()

		other := rasm.Init(&column.Column{})
		defer other.Free()

		require.Equal(t, 14, fb.ChildCount())
		require.Nil(t, fb.Child(-1))
		require.Nil(t, fb.Child(fb.ChildCount()))
		require.Same(t, fb.List(), fb.Child(9))

		for i, child := range fb.ChildBases() {
			require.False(t, other.Add(child), "control %d", i)
			require.Nil(t, rasm.Replace(fb, child, &column.Column{}))
			child.Free()
			require.Same(t, fb, child.ParentWidget())
			require.Same(t, child.Widget(), fb.Child(i))
		}
	})

	t.Run("Initial directory precedence", func(t *testing.T) {
		cwd, home, target := t.TempDir(), t.TempDir(), t.TempDir()
		t.Chdir(cwd)
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)

		for _, name := range []string{"a.png", ".hidden.png", "b.txt"} {
			require.NoError(t, os.WriteFile(filepath.Join(target, name), nil, 0o600))
		}

		for _, tc := range []struct{ name, dir, file, want string }{
			{"filename", "~", "a.png", home},
			{"tilde file path", target, "~/a.png", home},
			{"file path", "~", filepath.Join(target, "a.png"), target},
			{"invalid parent", "~", "missing/a.png", home},
			{"invalid paths", "missing", "missing/a.png", cwd},
		} {
			t.Run(tc.name, func(t *testing.T) {
				w := rasm.Init(&Filebrowser{
					Directory: tc.dir,
					Filename:  tc.file,
					Filters:   []string{"Images\t*.png"},
					OnChange:  func(string) { t.Fatal("change during construction") },
				})
				defer w.Free()

				require.Equal(t, filelist.PathSlashEnsure(tc.want), w.Dir())
				require.Equal(t, "a.png", w.File())

				if tc.want == target {
					require.Equal(t, 2, w.state.VisibleCount())
					require.Equal(t, "a.png", w.state.VisEntry(1).Name)
				}
			})
		}
	})

	t.Run("Reordering cannot redirect a rename", func(t *testing.T) {
		dir := t.TempDir()
		for _, name := range []string{"a", "b"} {
			require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600))
		}

		fb := rasm.Init(&Filebrowser{Directory: dir})

		s := coretest.New(fb, 800, 480)
		defer s.Close()

		s.Frame()

		row := fb.List().RowRect(1)
		s.Click(row.Min.X+10, row.Min.Y+row.Dy()/2, 0)
		s.Key("", "F2", 0)
		require.NotNil(t, fb.List().Edit)
		s.Key("x", "x", 0)
		fb.SetInvert(true)
		s.Key("", "Return", 0)

		require.FileExists(t, filepath.Join(dir, "b"))
		require.FileExists(t, filepath.Join(dir, "x"))
		require.NoFileExists(t, filepath.Join(dir, "a"))
	})

	t.Run("Filtering out the rename target cancels editing", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "a"), nil, 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "b"), nil, 0o600))

		fb := rasm.Init(&Filebrowser{Directory: dir})

		s := coretest.New(fb, 800, 480)
		defer s.Close()

		s.Frame()

		row := fb.List().RowRect(1)
		s.Click(row.Min.X+10, row.Min.Y+row.Dy()/2, 0)
		s.Key("", "F2", 0)
		require.NotNil(t, fb.List().Edit)
		fb.SetSearch("b")
		require.Nil(t, fb.List().Edit)
		require.Nil(t, s.Focus())
		require.Equal(t, -1, fb.List().RenameRow)
	})

	t.Run("Free detaches the dialog from retained directory state", func(t *testing.T) {
		fb := rasm.Init(&Filebrowser{Directory: t.TempDir()})
		state := fb.List().Browser()
		require.Same(t, fb.List(), state.List)

		menus := dialogMenus(fb)
		fb.Free()

		require.Zero(t, fb.ChildCount())
		require.Nil(t, fb.Child(9))
		require.Nil(t, fb.List())
		require.Nil(t, state.List)

		for _, m := range menus {
			model, _ := m.Places()
			require.Nil(t, model)
		}

		require.Nil(t, state.OnNavigate)
		require.Nil(t, state.OnSelect)
		require.Nil(t, state.OnCancel)
		require.Nil(t, state.OnSubmit)
		require.Nil(t, state.OnHidden)
		require.Nil(t, state.FieldText)
	})

	t.Run("Only navigation replaces the path and only file selection replaces the name", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "a"), nil, 0o600))

		fb := rasm.Init(&Filebrowser{Directory: dir, MultiSelect: true})
		s := coretest.New(fb, 1000, 720)

		defer s.Close()

		s.Frame()

		f := fb.state

		f.Path.Text, f.Fname.Text = "pending", "draft"

		row := fb.List().RowRect(1)
		s.Motion(row.Min.X+10, row.Min.Y+row.Dy()/2, 0)
		require.Equal(t, 1, s.Key("", "a", 0))
		require.Equal(t, 1, fb.SelectedCount())
		require.Equal(t, "draft", fb.File())
		require.Equal(t, "pending", f.Path.Text)

		s.Click(row.Min.X+10, row.Min.Y+row.Dy()/2, 0)
		require.Equal(t, "a", fb.File())
		require.Equal(t, "pending", f.Path.Text)

		f.Fname.Text = "draft"

		fb.SetDir(t.TempDir())
		require.Equal(t, fb.Dir(), f.Path.Text)
		require.Equal(t, "draft", fb.File())
	})

	t.Run("Submission refreshes recent places", func(t *testing.T) {
		dir := t.TempDir()
		fb := rasm.Init(&Filebrowser{Directory: dir, InitialMode: FBModeDirectory})
		fb.SetBookmarksFile(filepath.Join(dir, "bookmarks"))

		s := coretest.New(fb, 1000, 720)

		defer s.Close()

		s.Frame()
		fb.Execute()
		s.Frame()

		recent := dialogMenus(fb)[filelist.FBCatRecent]
		require.Equal(t, 1, recent.ChildCount())

		other := t.TempDir()
		fb.SetDir(other)
		fb.Execute()
		s.Frame()
		require.Equal(t, 2, recent.ChildCount())
		require.Equal(t, other, filepath.Clean(tooltip.Of(recent.ChildBase(0))))

		fb.SetDir(dir)
		fb.Execute()
		s.Frame()
		require.Equal(t, 2, recent.ChildCount())
		require.Equal(t, dir, filepath.Clean(tooltip.Of(recent.ChildBase(0))))
	})

	t.Run("Bookmark navigation and deletion", func(t *testing.T) {
		dir, target := t.TempDir(), t.TempDir()
		path := filepath.Join(dir, "bookmarks")
		require.NoError(t, os.WriteFile(path, []byte("[Bookmarks]\n"+target+"\n"), 0o600))

		fb := rasm.Init(&Filebrowser{Directory: dir})
		s := coretest.New(fb, 1000, 720)

		defer s.Close()

		s.Frame()
		fb.SetBookmarksFile(path)
		s.Frame()

		list := dialogMenus(fb)[filelist.FBCatBookmarks]
		require.Equal(t, 1, list.ChildCount())

		b := list.ChildBase(0)
		x, y := b.Box().X+b.Box().W/2, b.Box().Y+b.Box().H/2
		s.Motion(x, y, 0)
		require.Same(t, b, s.Ctx.Hover)

		s.Key("", "Return", input.Ctrl)
		require.Equal(t, dir, filepath.Clean(fb.Dir()))
		s.KeyRelease("Return", input.Ctrl)

		s.Key("", "KP_Enter", 0)
		s.KeyRelease("KP_Enter", 0)
		s.Frame()

		s.Press(x, y, 0)
		s.Release(x+list.Box().W, y, 0)
		require.Equal(t, dir, filepath.Clean(fb.Dir()))

		s.Press(x, y, 0)
		fb.SetBookmarksFile(filepath.Join(dir, "empty"))
		s.Frame()
		require.Zero(t, list.ChildCount())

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
		require.Zero(t, list.ChildCount())
	})

	t.Run("LightInlineRename", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "example.txt"), nil, 0o600))

		fb := rasm.Init(&Filebrowser{Directory: dir})
		ctx := coretest.Bind(fb)
		t.Cleanup(ctx.Free)

		r := gpu.NewRaster(1000, 620)
		_, drawErr := ctx.Render(r, 1000, 620, true)
		require.NoError(t, drawErr)
		require.True(t, ctx.SetTheme("light"))

		_, drawErr = ctx.Render(r, 1000, 620, false)
		require.NoError(t, drawErr)

		row := fb.List().RowRect(1)
		x, y := row.Min.X+100, row.Min.Y+row.Dy()/2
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
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)

		defer ctx.Free()

		changedDir := ""

		var submitted []string

		submittedSet := false
		fb := rasm.Init(&Filebrowser{
			Directory:   dir,
			InitialMode: FBModeSave,
			Filename:    "out.png",
			MultiSelect: true,
			Filters:     []string{"Images\t*.png *.jpg"},
			OnChange:    func(d string) { changedDir = d },
			OnSubmit:    func(paths []string) { submitted, submittedSet = paths, true },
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

		fb.OnChange = func(d string) { changedDir = filepath.Clean(d) }
		fb.SetDir(other)
		require.Equal(t, other, changedDir)
		require.Equal(t, other+string(os.PathSeparator), fb.Dir())
		fb.SetFile("next.png")
		require.Equal(t, "next.png", fb.File())
		fb.SetShowHidden(true)
		require.True(t, fb.ShowHidden())
		fb.Refresh()

		var cancelled bool

		fb.OnSubmit = func(paths []string) { cancelled = len(paths) == 0 }
		fb.CancelDialog()
		require.True(t, cancelled)
		require.Equal(t, FBStateCancelled, fb.State())
		require.Empty(t, fb.Result())

		require.Equal(t, "plain/path", expandUser("plain/path"))
	})

	t.Run("FilebrowserSharesStateWithOwnedWidgets", func(t *testing.T) {
		w := rasm.Init(&Filebrowser{})
		f := w.state
		require.NotNil(t, f)
		require.Same(t, w, f.Self)
		require.Same(t, f.Browser, w.List().Browser())

		for i, menu := range dialogMenus(w) {
			model, category := menu.Places()
			require.Same(t, f.Places(), model)
			require.Equal(t, filelist.FBCategory(i), category)
		}
	})
}

func TestFilebrowser_List(t *testing.T) {
	fb := rasm.Init(&Filebrowser{Directory: t.TempDir()})
	defer fb.Free()

	list := fb.List()

	list.Browser().List = nil
	require.Same(t, list, fb.List())
	require.Same(t, list, fb.Child(9))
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

func TestFilebrowser_SetButton(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0o600))

	fb := &Filebrowser{Directory: dir, InitialMode: FBModeSave, Button: "Write"}
	s := coretest.New(fb, 1000, 480)

	defer s.Close()

	s.Frame()

	exec := &fb.state.BExec
	require.Equal(t, "Write", exec.TextValue())

	width := exec.Box().W

	fb.Button = "Export selection"
	fb.Redraw()
	s.Frame()
	require.Equal(t, fb.Button, exec.TextValue())
	require.Greater(t, exec.Box().W, width)

	fb.SetFilters([]string{"All\t*", "Text\t*.txt"})
	fb.SetFilter(1)
	s.Frame()

	row := fb.List().RowRect(1)
	s.Click(row.Min.X+10, row.Min.Y+row.Dy()/2, 0)
	fb.SetButton("Publish")
	require.Equal(t, "Publish", fb.Button)

	s.Ctx.Redraw()
	s.Frame()
	require.Equal(t, "Overwrite", exec.TextValue())
	require.Equal(t, "a.txt", fb.File())
	require.Equal(t, 1, fb.SelectedCount())
	require.Equal(t, 1, fb.Filter())

	fb.SetFile("b.txt")
	require.Equal(t, "Publish", exec.TextValue())

	fb.Button = ""

	s.Ctx.Redraw()
	s.Frame()
	require.Equal(t, "Save", exec.TextValue())
}

func TestFilebrowser_SetMode(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o600))

	n := rasm.Init(&Filebrowser{})
	f := n.state

	f.Places().BookmarksPath = filepath.Join(t.TempDir(), "bookmarks.txt")
	f.Navigate(dir, false)

	w := n
	require.Equal(t, FBModeOpen, w.Mode())
	w.SetMode(FBModeSave)
	require.Equal(t, FBModeSave, f.Mode)
	require.Equal(t, "Save", f.BExec.TextValue())

	w.SetMultiple(true)
	require.True(t, w.Multiple())
	w.SetShowHidden(true)
	require.True(t, f.ShowHidden())
	require.True(t, w.ShowHidden())
	w.SetSort(filelist.FBSortTime)
	require.Equal(t, filelist.FBSortTime, f.Sort())
	w.SetInvert(true)
	require.True(t, f.Invert())

	require.Equal(t, f.VisibleCount(), w.Count())

	width, height := w.DialogSize()
	require.Equal(t, fbDialogW*rasm.RendererOf(n).Unit(), width)
	require.Equal(t, fbDialogH*rasm.RendererOf(n).Unit(), height)

	t.Run("filters", func(t *testing.T) {
		w.SetFilters([]string{"Text\t.txt", "All\t*"})
		require.Equal(t, []string{"Text", "All"}, f.FilterDD.Items)
		w.SetFilter(0)
		require.Zero(t, w.Filter())
	})

	t.Run("file path property", func(t *testing.T) {
		w.SetDir(dir)

		p := filepath.Join(dir, "sub", "name.txt")
		require.NoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0o750))
		w.SetFile(p)
		require.Equal(t, filepath.Join(dir, "sub")+string(os.PathSeparator), f.Dir())
		require.Equal(t, "name.txt", f.Fname.Text)
		require.Equal(t, "name.txt", w.File())
	})

	t.Run("overwrite label", func(t *testing.T) {
		w.SetDir(dir)
		w.SetFile(filepath.Join(dir, "a.txt"))
		w.SetMode(FBModeSave)
		require.Equal(t, "Overwrite", f.BExec.TextValue()) // saving over a file wins
		w.SetFile(filepath.Join(dir, "new.txt"))
		w.SetButton("Pick")
		require.Equal(t, "Pick", f.BExec.TextValue()) // the custom label otherwise
	})

	t.Run("getters", func(t *testing.T) {
		require.Equal(t, f.Dir(), w.Dir())
		require.Equal(t, filelist.FBSortTime, w.Sort())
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

func dialogMenus(w *Filebrowser) []*fsmenu.Fsmenu {
	menus := make([]*fsmenu.Fsmenu, w.state.Side.ChildCount())
	for i, panel := range w.state.Side.ChildBases() {
		menu := coretest.FindWidget(panel, func(n *rasm.Base) bool { return rasm.Is[*fsmenu.Fsmenu](n) })

		menus[i] = rasm.As[*fsmenu.Fsmenu](menu)
	}

	return menus
}
