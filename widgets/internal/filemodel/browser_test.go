// SPDX-License-Identifier: GPL-3.0-or-later

package filemodel_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/internal/filemodel"
	"github.com/stretchr/testify/require"
)

func newTestBrowser(t *testing.T, dir string) (*filebrowser.Filebrowser, *filemodel.Browser) {
	t.Helper()

	n := filebrowser.New("", filebrowser.Opt{})
	require.NotNil(t, n)

	f := filemodel.Of(n.List().FileLink())

	f.BookmarksPath = filepath.Join(t.TempDir(), "bookmarks.txt")
	filemodel.Navigate(f, dir, false)

	return n, f
}

func press(f *filemodel.Browser, key string) {
	filemodel.Keymap(f, &rasm.InputEvent{Keysym: key})
}

func requireDeleteError(t *testing.T, dir, message string) {
	t.Helper()

	var err *os.PathError

	require.ErrorAs(t, os.Remove(dir), &err)
	require.Equal(t, `Could not delete "`+filepath.Base(dir)+`": `+err.Err.Error(), message)
}

func TestCreateFolder(t *testing.T) {
	t.Run("new folder and rename", func(t *testing.T) {
		dir := t.TempDir()
		browser, f := newTestBrowser(t, dir)
		filemodel.CreateFolder(f)
		require.True(t, filemodel.PathIsDir(filepath.Join(dir, "untitled")))

		e := filemodel.VisEntry(f, f.Active)
		require.NotNil(t, e)
		require.Equal(t, "untitled", e.Name)
		require.True(t, e.Sel)

		browser.List().Edit = nil
		browser.List().RenameRow = -1

		probe := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(probe, "a"), 0o750))

		err := filemodel.RenameTo(filepath.Join(probe, "a"), filepath.Join(probe, "b"))
		if err != nil {
			require.ErrorIs(t, err, syscall.ENOTSUP)
			require.False(t, filemodel.Rename(f, f.Active, "renamed"))
			require.Contains(t, f.Err, "Could not rename")
			require.DirExists(t, filepath.Join(dir, "untitled"))
			require.NoDirExists(t, filepath.Join(dir, "renamed"))

			return
		}

		require.True(t, filemodel.Rename(f, f.Active, "renamed"))
		require.False(t, filemodel.PathExists(filepath.Join(dir, "untitled")))
		require.True(t, filemodel.PathIsDir(filepath.Join(dir, "renamed")))
		require.Equal(t, "renamed", filemodel.VisEntry(f, f.Active).Name)
	})

	t.Run("new folder collision", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(dir, "untitled"), 0o750))
		require.NoError(t, os.Mkdir(filepath.Join(dir, "untitled.001"), 0o750))

		_, f := newTestBrowser(t, dir)
		filemodel.CreateFolder(f)
		require.True(t, filemodel.PathIsDir(filepath.Join(dir, "untitled.002")))
	})

	t.Run("rename refusals", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "b"), 1, time.Now())

		_, f := newTestBrowser(t, dir)
		ia := visIndex(f, "a")
		require.GreaterOrEqual(t, ia, 0)

		require.False(t, filemodel.Rename(f, ia, "b")) // exists
		require.Contains(t, f.Err, "Could not rename")
		require.False(t, filemodel.Rename(f, ia, "x/y")) // separator
		require.False(t, filemodel.Rename(f, ia, "a"))   // unchanged
		require.True(t, filemodel.Rename(f, ia, "c"))
		require.True(t, filemodel.PathExists(filepath.Join(dir, "c")))
	})

	t.Run("delete", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "kill.txt"), 1, time.Now())

		_, f := newTestBrowser(t, dir)
		require.False(t, filemodel.Delete(f, 0)) // ".."

		i := visIndex(f, "kill.txt")

		require.GreaterOrEqual(t, i, 0)
		require.False(t, filemodel.Delete(f, i)) // arms
		require.True(t, filemodel.PathExists(filepath.Join(dir, "kill.txt")))
		require.True(t, filemodel.Delete(f, i))
		require.False(t, filemodel.PathExists(filepath.Join(dir, "kill.txt")))
		require.Equal(t, -1, visIndex(f, "kill.txt"))
	})

	t.Run("navigation and history", func(t *testing.T) {
		dir := t.TempDir()
		sub := filepath.Join(dir, "sub")
		require.NoError(t, os.Mkdir(sub, 0o750))

		_, f := newTestBrowser(t, dir)
		filemodel.Navigate(f, sub, true)
		require.Equal(t, sub+string(os.PathSeparator), f.Dir)
		require.Len(t, f.Back, 1)
		filemodel.GoBack(f)

		require.Equal(t, dir+string(os.PathSeparator), f.Dir)
		require.Len(t, f.Fwd, 1)
		filemodel.GoForward(f)
		require.Equal(t, sub+string(os.PathSeparator), f.Dir)
		filemodel.GoParent(f)
		require.Equal(t, dir+string(os.PathSeparator), f.Dir)
	})

	t.Run("execute", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a.txt"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "b.txt"), 1, time.Now())

		n, f := newTestBrowser(t, dir)
		w := n
		w.SetMultiple(true)
		filemodel.ClickSelect(f, 1, 0)
		filemodel.ClickSelect(f, 2, rasm.Ctrl)
		filemodel.Submit(f)

		require.Equal(t, filemodel.FBStateChosen, f.State)
		require.Equal(t, []string{filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")}, f.Result)
		require.Equal(t, f.Result[0], w.Path())
	})

	t.Run("execute missing file", func(t *testing.T) {
		dir := t.TempDir()
		_, f := newTestBrowser(t, dir)

		f.Fname.Text = "nope.txt"
		filemodel.Submit(f)
		require.Equal(t, filemodel.FBStateBrowsing, f.State)
		require.Contains(t, f.Err, "File not found")
	})
}

func TestKeymap(t *testing.T) {
	tests := []struct {
		name   string
		cancel func(f *filemodel.Browser)
	}{
		{"other key", func(f *filemodel.Browser) { press(f, "Down") }},
		{"escape", func(f *filemodel.Browser) { press(f, "Escape") }},
		{"selection change", func(f *filemodel.Browser) { filemodel.ClickSelect(f, visIndex(f, "b"), 0) }},
		{"directory change", func(f *filemodel.Browser) { filemodel.Navigate(f, f.Dir, false) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			a := filepath.Join(dir, "a")
			writeFile(t, a, 1, time.Now())
			writeFile(t, filepath.Join(dir, "b"), 1, time.Now())

			_, f := newTestBrowser(t, dir)

			filemodel.ClickSelect(f, visIndex(f, "a"), 0)
			press(f, "Delete")
			require.FileExists(t, a)
			require.Contains(t, filemodel.ConfirmText(f), `delete "a"`)

			tc.cancel(f)
			require.Empty(t, filemodel.ConfirmText(f))

			filemodel.ClickSelect(f, visIndex(f, "a"), 0)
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

		_, f := newTestBrowser(t, dir)
		filemodel.ClickSelect(f, visIndex(f, "a"), 0)
		press(f, "Delete")

		f.Fname.Text += "x"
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
		filemodel.ClickSelect(f, visIndex(f, "a"), 0)
		press(f, "Delete")
		press(f, "Delete")
		require.NoFileExists(t, a)
		require.Empty(t, filemodel.ConfirmText(f))
	})

	t.Run("symlink removes only the link", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		writeFile(t, target, 1, time.Now())
		require.NoError(t, os.Symlink(target, filepath.Join(dir, "link")))

		_, f := newTestBrowser(t, dir)
		i := visIndex(f, "link")
		require.False(t, filemodel.Delete(f, i))
		require.True(t, filemodel.Delete(f, i))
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
		filemodel.Delete(f, i)
		require.False(t, filemodel.Delete(f, i))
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
		require.Error(t, filemodel.RenameTo(a, b))

		got, err := fs.ReadFile(os.DirFS(dir), "b")

		require.NoError(t, err)
		require.Equal(t, "B", string(got))
		require.FileExists(t, a)
		require.NoError(t, filemodel.RenameTo(a, filepath.Join(dir, "c")))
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
			require.Error(t, filemodel.RenameTo(a, l))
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
			require.Error(t, filemodel.RenameTo(l1, l2))

			_, err := os.Lstat(l1)
			require.NoError(t, err)
		})

		t.Run("hard links", func(t *testing.T) {
			dir := t.TempDir()
			a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
			require.NoError(t, os.WriteFile(a, []byte("A"), 0o600))
			require.NoError(t, os.Link(a, b))
			require.Error(t, filemodel.RenameTo(a, b))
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
				require.NoError(t, filemodel.RenameTo(a, b))
				require.Equal(t, "A", read(dir, "other"))
				require.Equal(t, "A", read(dir, "A"))

				return
			}

			require.ErrorIs(t, err, os.ErrNotExist)
			require.NoError(t, os.Link(a, b))
			require.FileExists(t, b)
			require.Error(t, filemodel.RenameTo(a, b))
			require.FileExists(t, a)
			require.FileExists(t, b)
		})

		t.Run("case-only", func(t *testing.T) {
			dir := t.TempDir()
			a, b := filepath.Join(dir, "a"), filepath.Join(dir, "A")
			require.NoError(t, os.WriteFile(a, []byte("A"), 0o600))
			require.NoError(t, filemodel.RenameTo(a, b))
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

			require.Error(t, filemodel.RenameCheck(a, b))
			require.Equal(t, "B", read(dir, "b"))
			require.NoError(t, filemodel.RenameCheck(a, c))
			require.Equal(t, "A", read(dir, "c"))
			require.NoFileExists(t, a)

			require.NoError(t, os.Symlink(filepath.Join(dir, "gone"), a))
			require.Error(t, filemodel.RenameCheck(c, a))
			require.FileExists(t, c)
			require.Error(t, filemodel.RenameCheck(dir, filepath.Join(t.TempDir(), "x")))
		})
	})
}

func TestUpdateExec(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	existing := filepath.Join(other, "x.txt")
	writeFile(t, existing, 1, time.Now())

	n, f := newTestBrowser(t, dir)
	n.SetMode(filebrowser.FBModeSave)

	f.Fname.Text = existing
	filemodel.UpdateExec(f)
	require.Equal(t, "Overwrite", f.BExec.Text)
}

func TestRename(t *testing.T) {
	t.Run("FBRenameRefusesBadNames", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a"), 1, time.Now())

		_, f := newTestBrowser(t, dir)
		ia := visIndex(f, "a")
		require.GreaterOrEqual(t, ia, 0)

		for _, name := range []string{".", "..", "sub/../b", "../" + filepath.Base(dir) + "/b", strings.Repeat("x", 1022) + "é"} {
			require.False(t, filemodel.Rename(f, ia, name), name)
		}

		require.True(t, filemodel.PathExists(filepath.Join(dir, "a")))
	})

	t.Run("FBRenameCaseOnly", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a"), 1, time.Now())

		_, f := newTestBrowser(t, dir)
		require.True(t, filemodel.Rename(f, visIndex(f, "a"), "A"))

		_, err := os.Stat(filepath.Join(dir, "A"))
		require.NoError(t, err)
	})
}

func TestDelete(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "full")
	require.NoError(t, os.Mkdir(sub, 0o750))
	writeFile(t, filepath.Join(sub, "f"), 1, time.Now())

	_, f := newTestBrowser(t, dir)
	i := visIndex(f, "full")
	require.False(t, filemodel.Delete(f, i))
	require.False(t, filemodel.Delete(f, i))
	requireDeleteError(t, sub, f.Err)
}
