// SPDX-License-Identifier: GPL-3.0-or-later

package filelist_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/rename"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestFilelist_Key(t *testing.T) {
	t.Chdir(t.TempDir())

	w := rasm.Init(&filelist.Filelist{})
	require.NotNil(t, w.Browser())
	require.Same(t, w, w.Browser().List)
	require.Equal(t, -1, w.RenameRow)

	w.RenameRow = 3
	require.Equal(t, 3, w.RenameRow)

	w.Browser().OnNavigate = func(bool) { t.Fatal("standalone list navigated") }

	for _, k := range filelist.KeymapTable() {
		require.Zero(t, w.Key(&input.Event{Keysym: k.Keysym, Mods: k.Mods}), k.Keysym)
	}

	entries, err := os.ReadDir(".")
	require.NoError(t, err)
	require.Empty(t, entries, "an unbound listing must not modify the working directory")
}

func TestFilelist_BeginRename(t *testing.T) {
	t.Run("narrow list keeps names usable", func(t *testing.T) {
		for _, width := range []int{256, 350, 800} {
			w := rasm.Init(&filelist.Filelist{})
			w.Browser().Navigate(t.TempDir(), false)

			s := coretest.New(w, width, 200)
			s.Frame()
			w.Browser().SetSort(filelist.FBSortSize)
			s.Click(60, 10, 0)
			require.Equal(t, filelist.FBSortAlpha, w.Browser().Sort())

			w.BeginRename(0, "example.txt")
			s.Ctx.Layout()
			require.True(t, w.Ime().CaretValid)
			s.Close()
		}
	})

	t.Run("compact metadata columns remain sortable", func(t *testing.T) {
		for _, width := range []int{256, 350} {
			w := rasm.Init(&filelist.Filelist{})
			w.Browser().Navigate(t.TempDir(), false)

			s := coretest.New(w, width, 200)

			s.Frame()
			s.Click(width/2+8, 10, 0)
			require.Equal(t, filelist.FBSortTime, w.Browser().Sort())
			s.Click(width-35, 10, 0)
			require.Equal(t, filelist.FBSortSize, w.Browser().Sort())
			s.Close()
		}
	})

	t.Run("before mount", func(t *testing.T) {
		dir := t.TempDir()
		for _, entry := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
			writeFile(t, filepath.Join(dir, entry), 1, time.Now())
		}

		w := rasm.Init(&filelist.Filelist{})
		w.Browser().Navigate(dir, false)

		i := visIndex(w.Browser(), "h")
		require.GreaterOrEqual(t, i, 0)
		w.BeginRename(i, strings.Repeat("abcdefghij", 6))

		s := coretest.New(w, 460, 120)

		defer s.Close()

		row := w.RowRect(i)
		require.True(t, row.In(rasm.NodeRect(w)))
		require.True(t, w.Ime().CaretValid)
		require.Positive(t, w.Edit.Scroll)
		s.Frame()
		require.Equal(t, row, w.RowRect(i))
		require.True(t, w.Ime().CaretValid)
		require.Nil(t, s.Ctx.Focus)

		w.SetView(0, 0)
		s.Ctx.Layout()
		require.False(t, w.Ime().CaretValid)
		w.Reveal(i)
		s.Ctx.Layout()
		require.True(t, w.Ime().CaretValid)
		require.Equal(t, w.RowRect(i).Min.Y, w.Ime().CaretY)
	})

	t.Run("placement without paint", func(t *testing.T) {
		w := rasm.Init(&filelist.Filelist{})
		w.Browser().Navigate(t.TempDir(), false)

		s := coretest.New(w, 200, 120)

		defer s.Close()

		s.Frame()
		w.BeginRename(0, strings.Repeat("abcdefghij", 6))
		s.Ctx.Layout()
		require.Positive(t, w.Edit.Scroll)
		require.True(t, w.Ime().CandValid)

		scroll := w.Edit.Scroll

		s.Frame()
		require.InDelta(t, scroll, w.Edit.Scroll, 1e-6)
		w.SetScroll(10000)
		w.PlaceIME(rasm.RendererOf(w))
		require.False(t, w.Ime().CandValid)
		w.SetScroll(0)
		s.Ctx.Layout()
		require.True(t, w.Ime().CandValid)

		w.RenameRow = w.Browser().VisibleCount()
		w.PlaceIME(rasm.RendererOf(w))
		require.False(t, w.Ime().CandValid)
	})

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a"), 1, time.Now())
	writeFile(t, filepath.Join(dir, "b"), 2, time.Now())

	f := newBareBrowser(dir)
	field := rasm.Init(&textfield.TextField{
		OnChange: func(string) {
			f.SetInvert(true)
		},
	})
	s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field, f.List}}), 480, 240)

	defer s.Close()

	s.Ctx.FocusNode(field)
	s.Key("x", "x", 0)
	f.List.BeginRename(visIndex(f, "a"), "a")
	s.Key("c", "c", 0)
	s.Key("", "Return", 0)
	require.NoFileExists(t, filepath.Join(dir, "a"))
	require.FileExists(t, filepath.Join(dir, "b"))
	require.FileExists(t, filepath.Join(dir, "c"))
}

func TestBrowser_EntryDetails(t *testing.T) {
	dir := t.TempDir()
	old := time.Date(2020, 1, 2, 3, 4, 0, 0, time.Local)
	writeFile(t, filepath.Join(dir, "c.bin"), 0, old)

	f := rasm.Init(&filelist.Filelist{}).Browser()

	var now, yesterday time.Time

	for {
		now = time.Now()
		yesterday = now.Add(-24 * time.Hour)
		writeFile(t, filepath.Join(dir, "a.txt"), 1536, now)
		writeFile(t, filepath.Join(dir, "b.bin"), 0, yesterday)
		f.Navigate(dir, false)

		if time.Now().Day() == now.Day() {
			break
		}
	}

	s := coretest.New(f.List, 640, 320)

	defer s.Close()

	s.Frame()

	icon, date, size := f.EntryDetails(visIndex(f, "a.txt"))
	require.Equal(t, "Today "+now.Format("15:04"), date)
	require.Equal(t, "2 KB", size)
	require.NotZero(t, icon)

	_, date, _ = f.EntryDetails(visIndex(f, "b.bin"))
	require.Equal(t, "Yesterday "+yesterday.Format("15:04"), date)

	_, date, _ = f.EntryDetails(visIndex(f, "c.bin"))
	require.Equal(t, "02 Jan 2020 03:04", date)

	icon, date, size = f.EntryDetails(0)
	require.Empty(t, date)
	require.Empty(t, size)
	require.NotZero(t, icon)
}

func TestBrowser_CreateFolder(t *testing.T) {
	t.Run("new folder and rename", func(t *testing.T) {
		dir := t.TempDir()
		browser, f := newTestBrowser(t, dir)
		f.CreateFolder()
		require.True(t, filelist.PathIsDir(filepath.Join(dir, "untitled")))

		e := f.VisEntry(f.Active())
		require.NotNil(t, e)
		require.Equal(t, "untitled", e.Name)
		require.True(t, e.Sel)

		browser.List().Edit = nil
		browser.List().RenameRow = -1

		probe := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(probe, "a"), 0o750))

		err := filelist.RenameTo(filepath.Join(probe, "a"), filepath.Join(probe, "b"))
		if err != nil {
			require.ErrorIs(t, err, syscall.ENOTSUP)
			require.False(t, f.Rename(f.Active(), "renamed"))
			require.Contains(t, f.Err, "Could not rename")
			require.DirExists(t, filepath.Join(dir, "untitled"))
			require.NoDirExists(t, filepath.Join(dir, "renamed"))

			return
		}

		require.True(t, f.Rename(f.Active(), "renamed"))
		require.False(t, filelist.PathExists(filepath.Join(dir, "untitled")))
		require.True(t, filelist.PathIsDir(filepath.Join(dir, "renamed")))
		require.Equal(t, "renamed", f.VisEntry(f.Active()).Name)
	})

	t.Run("new folder collision", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(dir, "untitled"), 0o750))
		require.NoError(t, os.Mkdir(filepath.Join(dir, "untitled.001"), 0o750))

		_, f := newTestBrowser(t, dir)
		f.CreateFolder()
		require.True(t, filelist.PathIsDir(filepath.Join(dir, "untitled.002")))
	})

	t.Run("rename refusals", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "b"), 1, time.Now())

		_, f := newTestBrowser(t, dir)
		ia := visIndex(f, "a")
		require.GreaterOrEqual(t, ia, 0)

		require.False(t, f.Rename(ia, "b")) // exists
		require.Contains(t, f.Err, "Could not rename")
		require.False(t, f.Rename(ia, "x/y")) // separator
		require.False(t, f.Rename(ia, "a"))   // unchanged
		require.True(t, f.Rename(ia, "c"))
		require.True(t, filelist.PathExists(filepath.Join(dir, "c")))
	})

	t.Run("delete", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "kill.txt"), 1, time.Now())

		_, f := newTestBrowser(t, dir)
		require.False(t, f.Delete(0)) // ".."

		i := visIndex(f, "kill.txt")

		require.GreaterOrEqual(t, i, 0)
		require.False(t, f.Delete(i)) // arms
		require.True(t, filelist.PathExists(filepath.Join(dir, "kill.txt")))
		require.True(t, f.Delete(i))
		require.False(t, filelist.PathExists(filepath.Join(dir, "kill.txt")))
		require.Equal(t, -1, visIndex(f, "kill.txt"))
	})

	t.Run("navigation and history", func(t *testing.T) {
		dir := t.TempDir()
		sub := filepath.Join(dir, "sub")
		require.NoError(t, os.Mkdir(sub, 0o750))

		_, f := newTestBrowser(t, dir)
		f.Navigate(sub, true)
		require.Equal(t, sub+string(os.PathSeparator), f.Dir())
		require.True(t, f.CanGoBack())
		f.GoBack()

		require.Equal(t, dir+string(os.PathSeparator), f.Dir())
		require.True(t, f.CanGoForward())
		f.GoForward()
		require.Equal(t, sub+string(os.PathSeparator), f.Dir())
		f.GoParent()
		require.Equal(t, dir+string(os.PathSeparator), f.Dir())
	})

	t.Run("execute", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a.txt"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "b.txt"), 1, time.Now())

		n, f := newTestBrowser(t, dir)
		w := n
		w.SetMultiple(true)
		f.ClickSelect(1, 0)
		f.ClickSelect(2, input.Ctrl)
		w.Execute()

		require.Equal(t, filebrowser.FBStateChosen, w.State())
		require.Equal(t, []string{filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")}, w.Result())

		require.Equal(t, w.Result()[0], w.Path())
	})

	t.Run("execute missing file", func(t *testing.T) {
		dir := t.TempDir()
		w, f := newTestBrowser(t, dir)

		w.SetFile("nope.txt")
		w.Execute()
		require.Equal(t, filebrowser.FBStateBrowsing, w.State())
		require.Contains(t, f.Err, "File not found")
	})
}

func TestBrowser_Keymap(t *testing.T) {
	tests := []struct {
		name   string
		cancel func(f *filelist.Browser)
	}{
		{"other key", func(f *filelist.Browser) { press(f, "Down") }},
		{"escape", func(f *filelist.Browser) { press(f, "Escape") }},
		{"selection change", func(f *filelist.Browser) { f.ClickSelect(visIndex(f, "b"), 0) }},
		{"directory change", func(f *filelist.Browser) { f.Navigate(f.Dir(), false) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			a := filepath.Join(dir, "a")
			writeFile(t, a, 1, time.Now())
			writeFile(t, filepath.Join(dir, "b"), 1, time.Now())

			_, f := newTestBrowser(t, dir)

			f.ClickSelect(visIndex(f, "a"), 0)
			press(f, "Delete")
			require.FileExists(t, a)
			require.Contains(t, f.ConfirmText(), `delete "a"`)

			tc.cancel(f)
			require.Empty(t, f.ConfirmText())

			f.ClickSelect(visIndex(f, "a"), 0)
			press(f, "Delete")
			require.FileExists(t, a)
			press(f, "Delete")
			require.NoFileExists(t, a)
		})
	}

	t.Run("typing in filename cancels", func(t *testing.T) {
		dir := t.TempDir()
		a := filepath.Join(dir, "a")
		writeFile(t, a, 1, time.Now())

		w, f := newTestBrowser(t, dir)
		f.ClickSelect(visIndex(f, "a"), 0)
		press(f, "Delete")

		w.SetFile("ax")
		press(f, "Delete")
		require.FileExists(t, a)
		press(f, "Delete")
		require.NoFileExists(t, a)
	})

	t.Run("second press deletes", func(t *testing.T) {
		dir := t.TempDir()
		a := filepath.Join(dir, "a")
		writeFile(t, a, 1, time.Now())

		_, f := newTestBrowser(t, dir)
		f.ClickSelect(visIndex(f, "a"), 0)
		press(f, "Delete")
		press(f, "Delete")
		require.NoFileExists(t, a)
		require.Empty(t, f.ConfirmText())
	})

	t.Run("symlink removes only the link", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		writeFile(t, target, 1, time.Now())
		require.NoError(t, os.Symlink(target, filepath.Join(dir, "link")))

		_, f := newTestBrowser(t, dir)
		i := visIndex(f, "link")
		require.False(t, f.Delete(i))
		require.True(t, f.Delete(i))
		require.FileExists(t, target)

		_, err := os.Lstat(filepath.Join(dir, "link"))
		require.True(t, os.IsNotExist(err))
	})

	t.Run("non-empty dir refused", func(t *testing.T) {
		dir := t.TempDir()
		sub := filepath.Join(dir, "d")
		require.NoError(t, os.Mkdir(sub, 0o750))
		writeFile(t, filepath.Join(sub, "f"), 1, time.Now())

		_, f := newTestBrowser(t, dir)
		i := visIndex(f, "d")
		f.Delete(i)
		require.False(t, f.Delete(i))
		require.DirExists(t, sub)

		requireDeleteError(t, sub, f.Err)
	})
}

func TestRenameTo(t *testing.T) {
	t.Run("FBRenameNoReplace", func(t *testing.T) {
		dir := t.TempDir()
		a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
		require.NoError(t, os.WriteFile(a, []byte("A"), 0o600))
		require.NoError(t, os.WriteFile(b, []byte("B"), 0o600))
		require.Error(t, filelist.RenameTo(a, b))

		got, err := fs.ReadFile(os.DirFS(dir), "b")

		require.NoError(t, err)
		require.Equal(t, "B", string(got))
		require.FileExists(t, a)
		require.NoError(t, filelist.RenameTo(a, filepath.Join(dir, "c")))
	})

	t.Run("FBRenameTargets", func(t *testing.T) {
		read := func(dir, name string) string {
			b, err := fs.ReadFile(os.DirFS(dir), name)
			require.NoError(t, err)

			return string(b)
		}

		t.Run("dangling symlink target", func(t *testing.T) {
			dir := t.TempDir()
			a, l := filepath.Join(dir, "a"), filepath.Join(dir, "l")
			require.NoError(t, os.WriteFile(a, []byte("A"), 0o600))
			require.NoError(t, os.Symlink(filepath.Join(dir, "gone"), l))
			require.Error(t, filelist.RenameTo(a, l))
			require.FileExists(t, a)

			_, err := os.Readlink(l)
			require.NoError(t, err)
			require.NoFileExists(t, filepath.Join(dir, "gone"))
		})

		t.Run("two symlinks to one target", func(t *testing.T) {
			dir := t.TempDir()
			tg := filepath.Join(dir, "t")
			require.NoError(t, os.WriteFile(tg, []byte("T"), 0o600))

			l1, l2 := filepath.Join(dir, "l1"), filepath.Join(dir, "l2")
			require.NoError(t, os.Symlink(tg, l1))
			require.NoError(t, os.Symlink(tg, l2))
			require.Error(t, filelist.RenameTo(l1, l2))

			_, err := os.Lstat(l1)
			require.NoError(t, err)
		})

		t.Run("hard links", func(t *testing.T) {
			dir := t.TempDir()
			a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
			require.NoError(t, os.WriteFile(a, []byte("A"), 0o600))
			require.NoError(t, os.Link(a, b))
			require.Error(t, filelist.RenameTo(a, b))
			require.FileExists(t, a)
			require.FileExists(t, b)
		})

		t.Run("hard links differing in case", func(t *testing.T) {
			dir := t.TempDir()
			a, b := filepath.Join(dir, "a"), filepath.Join(dir, "A")
			require.NoError(t, os.WriteFile(a, []byte("A"), 0o600))

			_, err := os.Lstat(b)
			if err == nil {
				other := filepath.Join(dir, "other")
				require.NoError(t, os.Link(a, other))
				require.NoError(t, filelist.RenameTo(a, b))
				require.Equal(t, "A", read(dir, "other"))
				require.Equal(t, "A", read(dir, "A"))

				return
			}

			require.ErrorIs(t, err, os.ErrNotExist)
			require.NoError(t, os.Link(a, b))
			require.FileExists(t, b)
			require.Error(t, filelist.RenameTo(a, b))
			require.FileExists(t, a)
			require.FileExists(t, b)
		})

		t.Run("case-only", func(t *testing.T) {
			dir := t.TempDir()
			a, b := filepath.Join(dir, "a"), filepath.Join(dir, "A")
			require.NoError(t, os.WriteFile(a, []byte("A"), 0o600))
			require.NoError(t, filelist.RenameTo(a, b))
			require.Equal(t, "A", read(dir, "A"))

			ents, err := os.ReadDir(dir)
			require.NoError(t, err)
			require.Len(t, ents, 1)
			require.Equal(t, "A", ents[0].Name())
		})

		t.Run("fallback never replaces", func(t *testing.T) {
			dir := t.TempDir()
			a, b, c := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "c")
			require.NoError(t, os.WriteFile(a, []byte("A"), 0o600))
			require.NoError(t, os.WriteFile(b, []byte("B"), 0o600))

			require.Error(t, rename.Link(a, b))
			require.Equal(t, "B", read(dir, "b"))
			require.NoError(t, rename.Link(a, c))
			require.Equal(t, "A", read(dir, "c"))
			require.NoFileExists(t, a)

			require.NoError(t, os.Symlink(filepath.Join(dir, "gone"), a))
			require.Error(t, rename.Link(c, a))
			require.FileExists(t, c)
			require.Error(t, rename.Link(dir, filepath.Join(t.TempDir(), "x")))
		})
	})
}

func TestBrowser_Rename(t *testing.T) {
	t.Run("FBRenameRefusesBadNames", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a"), 1, time.Now())

		_, f := newTestBrowser(t, dir)
		ia := visIndex(f, "a")
		require.GreaterOrEqual(t, ia, 0)

		for _, name := range []string{".", "..", "sub/../b", "../" + filepath.Base(dir) + "/b", strings.Repeat("x", 1022) + "é"} {
			require.False(t, f.Rename(ia, name), name)
		}

		require.True(t, filelist.PathExists(filepath.Join(dir, "a")))
	})

	t.Run("FBRenameCaseOnly", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a"), 1, time.Now())

		_, f := newTestBrowser(t, dir)
		require.True(t, f.Rename(visIndex(f, "a"), "A"))

		_, err := os.Stat(filepath.Join(dir, "A"))
		require.NoError(t, err)
	})
}

func TestBrowser_Delete(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "full")
	require.NoError(t, os.Mkdir(sub, 0o750))
	writeFile(t, filepath.Join(sub, "f"), 1, time.Now())

	_, f := newTestBrowser(t, dir)
	i := visIndex(f, "full")
	require.False(t, f.Delete(i))
	require.False(t, f.Delete(i))
	requireDeleteError(t, sub, f.Err)
}

func TestFileIcon(t *testing.T) {
	cases := []struct{ name, want string }{
		{"README", "FILE_BLANK"},
		{"script.py", "FILE_SCRIPT"},
		{"notes.txt", "FILE_TEXT"},
		{"font.TTF", "FILE_FONT"},
		{"archive.zip", "FILE_ARCHIVE"},
		{"model.obj", "FILE_3D"},
		{"photo.PNG", "FILE_IMAGE"},
		{"clip.mp4", "FILE_MOVIE"},
		{"sound.mp3", "FILE_SOUND"},
		{"scene.blend", "FILE_BLEND"},
		{"scene.BLEND", "FILE_BLEND"},
		{"scene.blend1", "FILE_BACKUP"},
		{"scene.BLEND1", "FILE_BLANK"},
	}
	for _, c := range cases {
		require.Equal(t, c.want, filelist.FileIcon(c.name).Name(), c.name)
	}
}

func TestBrowser_ReadDir(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "d"), 0o750))
	require.NoError(t, os.Symlink(filepath.Join(dir, "d"), filepath.Join(dir, "lnk")))
	require.NoError(t, os.Symlink(filepath.Join(dir, "nope"), filepath.Join(dir, "dead")))

	f := newBareBrowser(dir)

	byName := map[string]filelist.FBEntry{}

	for i := range f.VisibleCount() {
		e := f.VisEntry(i)

		byName[e.Name] = *e
	}

	require.Equal(t, filelist.FBKindDir, byName["lnk"].Kind)
	require.True(t, byName["lnk"].Link)
	require.Equal(t, filelist.FBKindFile, byName["dead"].Kind)
	require.True(t, byName["dead"].Link)
}

func TestBrowser_Navigate(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), 1, time.Now())

	f := newBareBrowser(dir)
	f.ClickSelect(1, 0)

	row := f.VisEntry(1)

	row.Name = "changed"
	row.Sel = false

	f.Navigate(filepath.Join(dir, "missing"), true)
	require.Equal(t, filelist.PathSlashEnsure(dir), f.Dir())
	require.False(t, f.CanGoBack())
	require.Equal(t, "a.txt", f.VisEntry(f.Active()).Name)
	requireSelection(t, f, 1, 1)
}

func TestBrowser_FilterSort(t *testing.T) {
	t.Run("filter shrinks a scrolled listing", func(t *testing.T) {
		dir := t.TempDir()
		for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
			require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0o600))
		}

		f := newBareBrowser(dir)
		s := coretest.New(f.List, 300, 100)

		defer s.Close()

		f.List.SetScroll(200)
		s.Frame()
		require.Positive(t, f.List.Scroll)

		f.SetSearch("missing")
		s.Frame()
		require.Zero(t, f.List.Scroll)
	})

	t.Run("FBListingSort", func(t *testing.T) {
		dir := t.TempDir()
		base := time.Date(2026, 12, 7, 12, 0, 0, 0, time.Local)
		writeFile(t, filepath.Join(dir, "b.txt"), 100, base.Add(-3*time.Hour))
		writeFile(t, filepath.Join(dir, "a10.txt"), 300, base.Add(-1*time.Hour))
		writeFile(t, filepath.Join(dir, "a2.txt"), 200, base.Add(-2*time.Hour))
		writeFile(t, filepath.Join(dir, ".hidden"), 10, base)
		require.NoError(t, os.Mkdir(filepath.Join(dir, "Zdir"), 0o750))

		f := newBareBrowser(dir)
		require.Empty(t, f.Err)

		require.Equal(t, []string{"..", "Zdir", "a2.txt", "a10.txt", "b.txt"}, visibleNames(f))

		t.Run("hidden", func(t *testing.T) {
			f.SetShowHidden(true)
			require.Equal(t, 6, f.VisibleCount())
			require.Equal(t, []string{"..", "Zdir", ".hidden", "a2.txt", "a10.txt", "b.txt"},
				visibleNames(f))

			f.SetShowHidden(false)
		})

		t.Run("time", func(t *testing.T) {
			f.SetSort(filelist.FBSortTime)
			require.Equal(t, []string{"..", "Zdir", "a10.txt", "a2.txt", "b.txt"}, visibleNames(f))

			f.SetSort(filelist.FBSortAlpha)
		})

		t.Run("size", func(t *testing.T) {
			f.SetSort(filelist.FBSortSize)
			require.Equal(t, []string{"..", "Zdir", "a10.txt", "a2.txt", "b.txt"}, visibleNames(f))

			f.SetSort(filelist.FBSortAlpha)
		})

		t.Run("invert", func(t *testing.T) {
			f.SetInvert(true)
			require.Equal(t, []string{"..", "Zdir", "b.txt", "a10.txt", "a2.txt"}, visibleNames(f))

			f.SetInvert(false)
		})

		t.Run("search", func(t *testing.T) {
			f.SetSearch("a")
			require.Equal(t, []string{"..", "a2.txt", "a10.txt"}, visibleNames(f))

			f.SetSearch("")
		})

		t.Run("directory mode", func(t *testing.T) {
			f.SetDirectoriesOnly(true)
			require.Equal(t, []string{"..", "Zdir"}, visibleNames(f))

			f.SetDirectoriesOnly(false)
		})

		t.Run("same second mtime tie", func(t *testing.T) {
			d := t.TempDir()
			sec := time.Unix(1765000000, 0)
			writeFile(t, filepath.Join(d, "alpha"), 1, sec.Add(300*time.Millisecond))
			writeFile(t, filepath.Join(d, "beta"), 1, sec.Add(100*time.Millisecond))
			writeFile(t, filepath.Join(d, "gamma"), 1, sec.Add(200*time.Millisecond))

			g := newBareBrowser(d)

			g.SetSort(filelist.FBSortTime)
			// Modification times have whole-second precision; names break ties.
			require.Equal(t, []string{"..", "alpha", "beta", "gamma"}, visibleNames(g))
		})
	})

	t.Run("FBActiveFollowsEntryAcrossSort", func(t *testing.T) {
		setup := func(t *testing.T) (string, *filelist.Browser) {
			t.Helper()

			dir := t.TempDir()
			for _, n := range []string{"a", "b", "c"} {
				writeFile(t, filepath.Join(dir, n), 1, time.Now())
			}

			_, f := newTestBrowser(t, dir)
			f.ClickSelect(visIndex(f, "a"), 0)

			f.SetInvert(true)
			require.Equal(t, "a", f.VisEntry(f.Active()).Name)

			return dir, f
		}
		t.Run("delete", func(t *testing.T) {
			dir, f := setup(t)
			filelist.ActDelete(f, 0)
			filelist.ActDelete(f, 0)
			require.NoFileExists(t, filepath.Join(dir, "a"))
			require.FileExists(t, filepath.Join(dir, "b"))
			require.FileExists(t, filepath.Join(dir, "c"))
		})
		t.Run("rename", func(t *testing.T) {
			dir, f := setup(t)
			require.True(t, f.Rename(f.Active(), "z"))
			require.FileExists(t, filepath.Join(dir, "z"))
			require.NoFileExists(t, filepath.Join(dir, "a"))
		})
		t.Run("filtered out clears", func(t *testing.T) {
			_, f := setup(t)
			f.SetSearch("b")
			require.Equal(t, -1, f.Active())
		})
	})
}

func TestGlobMatch(t *testing.T) {
	t.Run("glob", func(t *testing.T) {
		cases := []struct {
			pat, s string
			want   bool
		}{
			{"*.txt", "a.txt", true},
			{"*.TXT", "a.txt", true},
			{"a?c", "abc", true},
			{"a?c", "ac", false},
			{"[a-c].txt", "b.txt", true},
			{"[a-c].txt", "d.txt", false},
			{"[!a-c].txt", "d.txt", true},
			{"[!a-c].txt", "a.txt", false},
			{"[^a-c].txt", "a.txt", false},
			{`\*.txt`, "*.txt", true},
			{"[abc", "[abc", true},
			{`\`, `\`, false},
			{"*", "", true},
			{"*x", "abcx", true},
			{"*x", "abc", false},
		}
		for _, c := range cases {
			require.Equal(t, c.want, filelist.GlobMatch(c.pat, c.s), c.pat+" vs "+c.s)
		}
	})

	t.Run("parse", func(t *testing.T) {
		flt := filelist.ParseFilter("Label\t.py *.txt")
		require.Equal(t, "Label", flt.Label)
		require.Equal(t, []string{"*.py", "*.txt"}, flt.Pats)

		flt = filelist.ParseFilter(".py")
		require.Equal(t, ".py", flt.Label)
		require.Equal(t, []string{"*.py"}, flt.Pats)

		flt = filelist.ParseFilter("a b,c;d")
		require.Equal(t, "a b,c;d", flt.Label)
		require.Equal(t, []string{"a", "b", "c", "d"}, flt.Pats)

		flt = filelist.ParseFilter("")
		require.Empty(t, flt.Label)
		require.Empty(t, flt.Pats)

		flt = filelist.ParseFilter("  ;,a")
		require.Equal(t, []string{"a"}, flt.Pats)
	})

	t.Run("full search pattern", func(t *testing.T) {
		f := &filelist.Browser{}
		query := strings.Repeat("x", 254) + "é" + strings.Repeat("y", 41) + "é"
		f.SetSearch(query)
		require.Equal(t, query, f.Search())
		require.Equal(t, "*"+query+"*", filelist.SearchPattern(f.Search()))
	})

	t.Run("filter selection", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a.txt"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "b.py"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "c.bin"), 1, time.Now())

		f := newBareBrowser(dir)

		labels := f.SetFilters([]string{"Scripts\t.py", "Text\t.txt .md"})
		require.Equal(t, []string{"Scripts", "Text"}, labels)
		require.Equal(t, []string{"..", "b.py"}, visibleNames(f))

		f.SetFilter(10)
		require.Equal(t, 1, f.FilterIndex())
		require.Equal(t, []string{"..", "a.txt"}, visibleNames(f))

		f.SetFilter(0)
		require.Equal(t, []string{"..", "b.py"}, visibleNames(f))
	})
}

func TestBrowser_ClickSelect(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a", "b", "c", "d"} {
		writeFile(t, filepath.Join(dir, name), 1, time.Now())
	}

	f := newBareBrowser(dir)

	f.Multiple = true
	// index 0 is "..", then a, b, c, d
	require.Equal(t, []string{"..", "a", "b", "c", "d"}, visibleNames(f))

	f.ClickSelect(1, 0)
	require.True(t, f.VisEntry(1).Sel)
	require.False(t, f.VisEntry(2).Sel)
	require.Equal(t, 1, f.Active())
	require.Equal(t, 1, f.Anchor())

	f.ClickSelect(2, input.Ctrl)
	require.True(t, f.VisEntry(1).Sel)
	require.True(t, f.VisEntry(2).Sel)
	require.Equal(t, 2, f.Active())

	f.ClickSelect(3, input.Shift)
	requireSelection(t, f, 2, 3) // Shift without Ctrl clears, then 2..3
	require.False(t, f.VisEntry(1).Sel)

	// a plain click clears the multi selection
	f.ClickSelect(3, 0)
	requireSelection(t, f, 1, 3)
	require.True(t, f.VisEntry(3).Sel)

	// Shift from the anchor fills a range and the parent never selects
	f.ClickSelect(1, 0)
	f.SelectNone()
	f.ClickSelect(3, input.Shift)
	requireSelection(t, f, 3, 3) // 1..3
	require.False(t, f.VisEntry(0).Sel)

	// select all / none only touches files
	f.SelectAll(true)
	requireSelection(t, f, 4, 4)
	require.False(t, f.VisEntry(0).Sel)
	f.SelectAll(false)
	requireSelection(t, f, 0, -1)

	// a non-multiple click never toggles
	f.Multiple = false
	f.ClickSelect(1, input.Ctrl)
	require.True(t, f.VisEntry(1).Sel)
	requireSelection(t, f, 1, 1)

	t.Run("walk", func(t *testing.T) {
		f.Multiple = true
		f.Navigate(dir, false)
		f.Walk(2, input.Shift)
		require.Equal(t, 2, f.Active())
		requireSelection(t, f, 2, 2) // 1..2
		f.Walk(2, 0)
		requireSelection(t, f, 1, f.Active())
	})

	t.Run("stale anchor after filtering", func(t *testing.T) {
		f.Multiple = true
		f.ClickSelect(4, 0)
		f.SetSearch("a")
		require.Equal(t, -1, f.Anchor())
		f.ClickSelect(1, input.Shift) // must not index past the list
		require.Equal(t, 1, f.Active())
	})

	t.Run("search shrinks under the anchor, then shift-extend", func(t *testing.T) {
		sdir := t.TempDir()
		for _, name := range []string{"b1", "b2", "b3", "c"} {
			writeFile(t, filepath.Join(sdir, name), 1, time.Now())
		}

		g := newBareBrowser(sdir)

		g.Multiple = true

		last := visIndex(g, "c")
		g.ClickSelect(last, 0) // the anchor points at the last entry
		require.Equal(t, last, g.Anchor())

		g.SetSearch("b") // ".." and the three b files remain
		require.Equal(t, []string{"..", "b1", "b2", "b3"}, visibleNames(g))
		require.Equal(t, -1, g.Anchor()) // its entry is gone; a clamped row would be another entry

		g.ClickSelect(1, input.Shift) // no Anchor: a plain select
		require.Equal(t, 1, g.Active())
		requireSelection(t, g, 1, 1)
	})
}

func TestPathJoin(t *testing.T) {
	root, a, ab := nativePath("/"), nativePath("/a"), nativePath("/a/b")
	aDir := nativePath("/a/")

	t.Run("join", func(t *testing.T) {
		require.Equal(t, ab, filelist.PathJoin(a, "b"))
		require.Equal(t, ab, filelist.PathJoin(aDir, "b"))
		require.Equal(t, "b", filelist.PathJoin("", "b"))
	})
	t.Run("slash ensure and strip", func(t *testing.T) {
		require.Equal(t, aDir, filelist.PathSlashEnsure(a))
		require.Equal(t, aDir, filelist.PathSlashEnsure(aDir))
		require.Equal(t, root, filelist.PathSlashEnsure(root))
		require.Equal(t, ab, filelist.PathStripSlash(nativePath("/a/b/")))
		require.Equal(t, root, filelist.PathStripSlash(root))
	})
	t.Run("parent", func(t *testing.T) {
		cases := [][2]string{
			{ab, aDir}, {nativePath("/a/b/"), aDir}, {a, root}, {aDir, root},
		}
		for _, c := range cases {
			got, ok := filelist.PathParent(c[0])
			require.True(t, ok, c[0])
			require.Equal(t, c[1], got, c[0])
		}

		_, ok := filelist.PathParent(root)
		require.False(t, ok)
	})
	t.Run("basename", func(t *testing.T) {
		require.Equal(t, "b", filelist.PathBasename(nativePath("/a/b/")))
		require.Equal(t, "a", filelist.PathBasename(a))
		require.Empty(t, filelist.PathBasename("/"))
	})
	t.Run("normalize", func(t *testing.T) {
		require.Equal(t, nativePath("/a/c/d"), filelist.PathNormalize(nativePath("/a/b/../c/./d//")))
		require.Equal(t, root, filelist.PathNormalize(nativePath("/a/../..")))
		require.Equal(t, nativePath("/x"), filelist.PathNormalize(nativePath("/x/.")))
	})
	t.Run("home", func(t *testing.T) {
		t.Setenv("HOME", nativePath("/home/tester"))
		require.Equal(t, nativePath("/home/tester/docs"), filelist.PathNormalize("~/docs"))
		require.Equal(t, nativePath("/home/tester"), filelist.PathNormalize("~"))
	})
	t.Run("resolve", func(t *testing.T) {
		require.Equal(t, nativePath("/a/b/d"), filelist.PathResolve(ab, "c/../d"))
		require.Equal(t, nativePath("/y"), filelist.PathResolve(ab, nativePath("/x/../y")))
		require.Equal(t, ab, filelist.PathResolve(ab, ""))
	})
}

func TestPathCollapse(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"/a/b/../..", "/"},
		{"/a//b/./c", "/a/b/c"},
		{"//", "/"},
		{"/..", "/"},
		{"/a/b/../c/", "/a/c"},
		{"/", "/"},
	} {
		t.Run(c.in, func(t *testing.T) {
			require.Equal(t, nativePath(c.want), filelist.PathCollapse(nativePath(c.in)))
		})
	}
}

func TestPathResolve(t *testing.T) {
	require.Equal(t, nativePath("/tmp/x"), filelist.PathResolve(nativePath("/d/"), nativePath("/tmp/x")))
	require.Equal(t, nativePath("/d/sub/f"), filelist.PathResolve(nativePath("/d/"), "sub/f"))
	require.Equal(t, nativePath("/d/f"), filelist.PathResolve(nativePath("/d/e/"), "../f"))
}

func TestMountUnescape(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`/mnt/a\040b`, "/mnt/a b"},
		{`/mnt/plain`, "/mnt/plain"},
		{`/mnt/t\011ab`, "/mnt/t\tab"},
		{`/mnt/bad\0x`, `/mnt/bad\0x`},
		{`/mnt/end\04`, `/mnt/end\04`},
	} {
		require.Equal(t, c.want, filelist.MountUnescape(c.in), c.in)
	}
}

func TestXdgUserDirs(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	cfg := "# c\nXDG_MUSIC_DIR=\"$HOME/Tunes\"\nXDG_VIDEOS_DIR=\"/abs/v\"\nbad=oops\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "user-dirs.dirs"), []byte(cfg), 0o600))

	got := filelist.XdgUserDirs("/home/u")
	require.Equal(t, map[string]string{
		"XDG_MUSIC_DIR":  "/home/u/Tunes",
		"XDG_VIDEOS_DIR": "/abs/v",
	}, got)
}

func TestFBPlaces_Load(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "custom.txt")
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("RASM_BOOKMARKS", filepath.Join(dir, "default.txt"))
	require.NoError(t, os.WriteFile(path, []byte("[Bookmarks]\n"+dir+"\n"), 0o600))

	f := &filelist.FBPlaces{BookmarksPath: path}
	require.NoError(t, f.Load())
	require.Equal(t, filelist.PathSlashEnsure(dir), f.At(filelist.FBCatSystem, 0).Path)

	f.Add(filelist.FBCatVolumes, dir, "", icons.DiskDrive(), true)

	home := t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, f.Load())
	require.Equal(t, 1, f.Len(filelist.FBCatSystem))
	require.Equal(t, filelist.PathSlashEnsure(home), f.At(filelist.FBCatSystem, 0).Path)

	for i := range f.Len(filelist.FBCatVolumes) {
		require.NotEqual(t, filelist.PathSlashEnsure(dir), f.At(filelist.FBCatVolumes, i).Path)
	}

	require.Equal(t, path, f.BookmarksPath)
	require.Equal(t, filelist.PathSlashEnsure(dir), f.At(filelist.FBCatBookmarks, 0).Path)
}

func TestFBPlaces_Add(t *testing.T) {
	dir := t.TempDir()
	alpha := filepath.Join(dir, "alpha")
	beta := filepath.Join(dir, "beta")

	require.NoError(t, os.Mkdir(alpha, 0o750))
	require.NoError(t, os.Mkdir(beta, 0o750))

	f := &filelist.FBPlaces{}
	f.Add(filelist.FBCatBookmarks, beta, "", icons.Bookmarks(), false)
	f.Add(filelist.FBCatBookmarks, alpha, "", icons.Bookmarks(), false)
	f.Add(filelist.FBCatBookmarks, beta, "", icons.Bookmarks(), false) // no duplicate
	require.Equal(t, 2, f.Len(filelist.FBCatBookmarks))
	require.Equal(t, "beta", f.At(filelist.FBCatBookmarks, 0).Label)

	t.Run("invalid categories", func(t *testing.T) {
		g := &filelist.FBPlaces{BookmarksPath: filepath.Join(dir, "invalid.txt")}
		for _, cat := range []filelist.FBCategory{-1, filelist.FBCatNum} {
			g.Add(cat, alpha, "", icons.Bookmarks(), false)
			require.Zero(t, g.Len(cat))
			require.Zero(t, g.At(cat, 0))
			g.Remove(cat, 0)
			require.NoError(t, g.RemoveAndSave(cat, 0))
		}

		require.NoFileExists(t, g.BookmarksPath)
	})

	t.Run("sorted", func(t *testing.T) {
		g := &filelist.FBPlaces{}
		g.Add(filelist.FBCatVolumes, nativePath("/z"), "", icons.DiskDrive(), true)
		g.Add(filelist.FBCatVolumes, nativePath("/a"), "", icons.DiskDrive(), true)
		g.Add(filelist.FBCatVolumes, nativePath("/m"), "", icons.DiskDrive(), true)
		require.Equal(t, []string{nativePath("/a/"), nativePath("/m/"), nativePath("/z/")}, []string{
			g.At(filelist.FBCatVolumes, 0).Path, g.At(filelist.FBCatVolumes, 1).Path,
			g.At(filelist.FBCatVolumes, 2).Path,
		})
	})

	t.Run("recent", func(t *testing.T) {
		g := &filelist.FBPlaces{}
		g.AddRecent(filelist.PathSlashEnsure(alpha))
		g.AddRecent(beta)
		require.Equal(t, filelist.PathSlashEnsure(alpha), g.At(filelist.FBCatRecent, 1).Path)

		g.AddRecent(alpha) // moves to the front
		require.Equal(t, 2, g.Len(filelist.FBCatRecent))
		require.Equal(t, filelist.PathSlashEnsure(alpha), g.At(filelist.FBCatRecent, 0).Path)
		require.Equal(t, filelist.PathSlashEnsure(beta), g.At(filelist.FBCatRecent, 1).Path)
	})

	t.Run("native root separators", func(t *testing.T) {
		g := &filelist.FBPlaces{}
		g.AddRecent(`C:\`)
		g.AddRecent("C:/")

		if os.PathSeparator == '\\' {
			require.Equal(t, 1, g.Len(filelist.FBCatRecent))
			require.Equal(t, `C:\`, g.At(filelist.FBCatRecent, 0).Path)
		} else {
			require.Equal(t, 2, g.Len(filelist.FBCatRecent))
			require.Equal(t, `C:\/`, g.At(filelist.FBCatRecent, 1).Path)
		}
	})

	t.Run("repeated separators preserve distinct recents", func(t *testing.T) {
		root := nativePath("/")
		g := &filelist.FBPlaces{RecentLimit: 3}
		g.AddRecent(root)
		g.AddRecent(filelist.PathSlashEnsure(alpha))
		g.AddRecent(beta)
		g.AddRecent(alpha + filepath.FromSlash("//"))
		require.Equal(t, root, g.At(filelist.FBCatRecent, 2).Path)
		require.Equal(t, filelist.PathSlashEnsure(alpha), g.At(filelist.FBCatRecent, 0).Path)
	})

	t.Run("loaded recents ignore repeated separators", func(t *testing.T) {
		path := filepath.Join(dir, "recent.txt")
		content := "[Recent]\n" + alpha + filepath.FromSlash("//") + "\n" + beta + "\n" + alpha + "\n"
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

		g := &filelist.FBPlaces{BookmarksPath: path}
		require.NoError(t, g.ReadBookmarks())
		require.Equal(t, 2, g.Len(filelist.FBCatRecent))
		require.Equal(t, filelist.PathSlashEnsure(alpha), g.At(filelist.FBCatRecent, 0).Path)
	})

	t.Run("write and read", func(t *testing.T) {
		g := &filelist.FBPlaces{BookmarksPath: filepath.Join(dir, "cfg", "bookmarks.txt")}
		g.Add(filelist.FBCatBookmarks, alpha, "", icons.Bookmarks(), false)
		g.AddRecent(beta)
		require.NoError(t, g.WriteBookmarks())

		data, err := os.ReadFile(g.BookmarksPath)
		require.NoError(t, err)

		text := string(data)
		require.True(t, strings.HasPrefix(text, "[Bookmarks]\n"))
		require.Contains(t, text, alpha)
		require.Contains(t, text, beta)

		h := &filelist.FBPlaces{BookmarksPath: g.BookmarksPath}
		require.NoError(t, h.ReadBookmarks())
		require.Equal(t, alpha+string(os.PathSeparator), h.At(filelist.FBCatBookmarks, 0).Path)
		require.Equal(t, beta+string(os.PathSeparator), h.At(filelist.FBCatRecent, 0).Path)
	})

	t.Run("read skips labels and gone paths", func(t *testing.T) {
		path := filepath.Join(dir, "bookmarks.txt")
		content := "[Bookmarks]\n!#!My label\n" + filepath.Join(dir, "gone") + "\n" + alpha + "\n"
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

		g := &filelist.FBPlaces{BookmarksPath: path}
		require.NoError(t, g.ReadBookmarks())
		require.Equal(t, 1, g.Len(filelist.FBCatBookmarks))
		require.Equal(t, alpha+string(os.PathSeparator), g.At(filelist.FBCatBookmarks, 0).Path)
	})

	t.Run("default paths", func(t *testing.T) {
		t.Setenv("RASM_BOOKMARKS", "/tmp/custom.txt")
		require.Equal(t, "/tmp/custom.txt", filelist.DefaultBookmarksPath())
		t.Setenv("XDG_CONFIG_HOME", dir)
		require.Equal(t, filepath.Join(dir, "rasm", "bookmarks.txt"), filelist.OSBookmarksPath())
	})
}

func TestFBPlaces_ReadBookmarks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bookmarks.txt")
	saved := "[Bookmarks]\n" + dir + "\n[Recent]\n" + dir + "\n"
	require.NoError(t, os.WriteFile(path, []byte(saved), 0o600))

	f := &filelist.FBPlaces{BookmarksPath: path}
	require.NoError(t, f.ReadBookmarks())

	partial := "[Bookmarks]\n" + t.TempDir() + "\n" + strings.Repeat("x", 2<<20)
	require.NoError(t, os.WriteFile(path, []byte(partial), 0o600))
	require.Error(t, f.Load())
	require.Error(t, f.WriteBookmarks())

	for _, cat := range []filelist.FBCategory{filelist.FBCatBookmarks, filelist.FBCatRecent} {
		require.Equal(t, 1, f.Len(cat))
		require.Equal(t, filelist.PathSlashEnsure(dir), f.At(cat, 0).Path)
	}

	require.NoError(t, os.Remove(path))
	require.NoError(t, f.ReadBookmarks())
	require.Zero(t, f.Len(filelist.FBCatBookmarks))
	require.Zero(t, f.Len(filelist.FBCatRecent))
	require.NoError(t, f.WriteBookmarks())
	require.FileExists(t, path)
}

func TestFBPlaces_WriteBookmarks(t *testing.T) {
	t.Run("BookmarksRoundTripKeepsLabels", func(t *testing.T) {
		dir := t.TempDir()
		alpha := filepath.Join(dir, "alpha")
		beta := filepath.Join(dir, "beta")

		require.NoError(t, os.Mkdir(alpha, 0o750))
		require.NoError(t, os.Mkdir(beta, 0o750))

		g := &filelist.FBPlaces{BookmarksPath: filepath.Join(dir, "cfg", "deep", "bookmarks.txt")}
		g.Add(filelist.FBCatBookmarks, alpha, "Mine", icons.Bookmarks(), false)
		g.Add(filelist.FBCatBookmarks, beta, "", icons.Bookmarks(), false)
		g.AddRecent(beta)
		require.NoError(t, g.WriteBookmarks())

		_, err := os.Stat(g.BookmarksPath + ".tmp")
		require.True(t, os.IsNotExist(err))

		h := &filelist.FBPlaces{BookmarksPath: g.BookmarksPath}
		require.NoError(t, h.ReadBookmarks())
		require.Equal(t, g.Len(filelist.FBCatBookmarks), h.Len(filelist.FBCatBookmarks))

		for i := range g.Len(filelist.FBCatBookmarks) {
			require.Equal(t, g.At(filelist.FBCatBookmarks, i), h.At(filelist.FBCatBookmarks, i))
		}

		require.Equal(t, "Mine", h.At(filelist.FBCatBookmarks, 0).Label)
		require.Equal(t, "beta", h.At(filelist.FBCatBookmarks, 1).Label)
		require.Equal(t, beta+string(os.PathSeparator), h.At(filelist.FBCatRecent, 0).Path)
	})

	t.Run("BookmarksWriteSkipsNewlinePaths", func(t *testing.T) {
		dir := t.TempDir()
		g := &filelist.FBPlaces{BookmarksPath: filepath.Join(dir, "b.txt")}

		g.Add(filelist.FBCatBookmarks, "/a\n/b", "x", icons.Bookmarks(), false)
		require.NoError(t, g.WriteBookmarks())

		data, err := os.ReadFile(g.BookmarksPath)
		require.NoError(t, err)
		require.Equal(t, "[Bookmarks]\n[Recent]\n", string(data))
	})

	t.Run("BookmarksWriteErrorIsReported", func(t *testing.T) {
		dir := t.TempDir()
		blocker := filepath.Join(dir, "file")
		require.NoError(t, os.WriteFile(blocker, nil, 0o600))

		g := &filelist.FBPlaces{BookmarksPath: filepath.Join(blocker, "sub", "b.txt")}
		require.Error(t, g.WriteBookmarks())

		browser := rasm.Init(&filelist.Filelist{}).Browser()

		browser.Places().BookmarksPath = g.BookmarksPath
		browser.SaveBookmarks()
		require.Equal(t, "Could not save bookmarks", browser.Err)
	})

	t.Run("BookmarksConcurrentSaves", func(t *testing.T) {
		dir := t.TempDir()
		alpha := filepath.Join(dir, "alpha")
		require.NoError(t, os.Mkdir(alpha, 0o750))

		path := filepath.Join(dir, "cfg", "bookmarks.txt")

		var wg sync.WaitGroup

		const writers, saves = 16, 20

		errs := make(chan error, writers*saves)

		for range writers {
			wg.Go(func() {
				g := &filelist.FBPlaces{BookmarksPath: path}
				g.Add(filelist.FBCatBookmarks, alpha, "Mine", icons.Bookmarks(), false)

				for range saves {
					if err := g.WriteBookmarks(); err != nil {
						errs <- err
					}
				}
			})
		}

		wg.Wait()
		close(errs)

		for err := range errs {
			require.NoError(t, err)
		}

		ents, err := os.ReadDir(filepath.Dir(path))
		require.NoError(t, err)
		require.Len(t, ents, 1)

		h := &filelist.FBPlaces{BookmarksPath: path}
		require.NoError(t, h.ReadBookmarks())
		require.Equal(t, 1, h.Len(filelist.FBCatBookmarks))
	})

	t.Run("BookmarksOversizedLine", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "b.txt")
		orig := "[Bookmarks]\n" + strings.Repeat("x", 2<<20) + "\n" + dir + "\n"
		require.NoError(t, os.WriteFile(path, []byte(orig), 0o600))

		g := &filelist.FBPlaces{BookmarksPath: path}
		require.Error(t, g.ReadBookmarks())
		require.Error(t, g.WriteBookmarks())

		got, err := fs.ReadFile(os.DirFS(dir), "b.txt")

		require.NoError(t, err)
		require.Equal(t, orig, string(got))
	})
}

func TestStrcasecmpNatural(t *testing.T) {
	// digit runs compare numerically: file2 < file10
	require.Negative(t, filelist.StrcasecmpNatural("file2", "file10"))
	require.Positive(t, filelist.StrcasecmpNatural("file10", "file2"))
	// Break case-insensitive ties by byte order, uppercase first.
	require.Negative(t, filelist.StrcasecmpNatural("Cube.001", "cube.001"))
	// more leading zeros sort after, as the tie breaker
	require.Positive(t, filelist.StrcasecmpNatural("a01b", "a1b"))
	require.Negative(t, filelist.StrcasecmpNatural("a1b", "a01b"))
	// "foo.bar" comes before "foo 1.bar"
	require.Negative(t, filelist.StrcasecmpNatural("foo.bar", "foo 1.bar"))
	// case-only difference falls back to plain comparison
	require.Negative(t, filelist.StrcasecmpNatural("ABC", "abc"))
	// a shorter prefix sorts in front
	require.Negative(t, filelist.StrcasecmpNatural("foo", "foo 1.bar"))
	require.Positive(t, filelist.StrcasecmpNatural("foo\x00z", "foo\x00a"))
}

func TestStrFormatByteUnit(t *testing.T) {
	require.Equal(t, "0 B", filelist.StrFormatByteUnit(0, true))
	require.Equal(t, "999 B", filelist.StrFormatByteUnit(999, false))
	// With zero decimals, 1.5 rounds to 2.
	require.Equal(t, "2 KiB", filelist.StrFormatByteUnit(1536, false))
	require.Equal(t, "2 KB", filelist.StrFormatByteUnit(1500, true))
	// one decimal is kept even when the fraction is zero
	require.Equal(t, "2.0 MiB", filelist.StrFormatByteUnit(2*1024*1024, false))
	require.Equal(t, "2.5 MiB", filelist.StrFormatByteUnit(2621440, false))
	// fractions are stripped to the shortest form
	require.Equal(t, "1.5 GiB", filelist.StrFormatByteUnit(int64(1.5*1024*1024*1024), false))
	require.Equal(t, "1.0 TiB", filelist.StrFormatByteUnit(1024*1024*1024*1024, false))
	require.Equal(t, "-1.0 MiB", filelist.StrFormatByteUnit(-1024*1024, false))
	require.Equal(t, "-1 KiB", filelist.StrFormatByteUnit(-1024, false))
}

func newTestBrowser(t *testing.T, dir string) (*filebrowser.Filebrowser, *filelist.Browser) {
	t.Helper()

	n := rasm.Init(&filebrowser.Filebrowser{})
	require.NotNil(t, n)

	f := n.List().Browser()

	f.Places().BookmarksPath = filepath.Join(t.TempDir(), "bookmarks.txt")
	f.Navigate(dir, false)

	return n, f
}

func press(f *filelist.Browser, key string) {
	f.Keymap(&input.Event{Keysym: key})
}

func requireDeleteError(t *testing.T, dir, message string) {
	t.Helper()

	var err *os.PathError

	require.ErrorAs(t, os.Remove(dir), &err)
	require.Equal(t, `Could not delete "`+filepath.Base(dir)+`": `+err.Err.Error(), message)
}

func newBareBrowser(dir string) *filelist.Browser {
	list := rasm.Init(&filelist.Filelist{})
	f := list.Browser()

	f.Navigate(dir, false)

	return f
}

func writeFile(t *testing.T, path string, size int, mtime time.Time) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, make([]byte, size), 0o600))
	require.NoError(t, os.Chtimes(path, mtime, mtime))
}

func visIndex(f *filelist.Browser, name string) int {
	for i := range f.VisibleCount() {
		if f.VisEntry(i).Name == name {
			return i
		}
	}

	return -1
}

func visibleNames(f *filelist.Browser) []string {
	names := make([]string, f.VisibleCount())
	for i := range f.VisibleCount() {
		names[i] = f.VisEntry(i).Name
	}

	return names
}

func requireSelection(t *testing.T, f *filelist.Browser, count, last int) {
	t.Helper()

	gotCount, gotLast := f.CountSelected(false)
	require.Equal(t, count, gotCount)
	require.Equal(t, last, gotLast)
}

func nativePath(path string) string {
	return filepath.VolumeName(os.TempDir()) + filepath.FromSlash(path)
}
