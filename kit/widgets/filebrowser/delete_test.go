// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
	"github.com/stretchr/testify/require"
)

func press(f *filemodel.Browser, key string) {
	filemodel.Keymap(f, &kit.InputEvent{Keysym: key})
}

func TestFBDeleteConfirm(t *testing.T) {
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
		require.NoError(t, os.Mkdir(sub, 0o755))
		writeFile(t, filepath.Join(sub, "f"), 1, time.Now())
		_, f := newTestBrowser(t, dir)
		i := visIndex(f, "d")
		filemodel.Delete(f, i)
		require.False(t, filemodel.Delete(f, i))
		require.DirExists(t, sub)
		require.Contains(t, f.Err, "not empty")
	})
}

func TestFBRenameNoReplace(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	require.NoError(t, os.WriteFile(a, []byte("A"), 0o644))
	require.NoError(t, os.WriteFile(b, []byte("B"), 0o644))
	require.Error(t, filemodel.RenameTo(a, b))
	got, err := os.ReadFile(b)
	require.NoError(t, err)
	require.Equal(t, "B", string(got))
	require.FileExists(t, a)
	require.NoError(t, filemodel.RenameTo(a, filepath.Join(dir, "c")))
}

func TestFBRenameTargets(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(p)
		require.NoError(t, err)

		return string(b)
	}

	t.Run("dangling symlink target", func(t *testing.T) {
		dir := t.TempDir()
		a, l := filepath.Join(dir, "a"), filepath.Join(dir, "l")
		require.NoError(t, os.WriteFile(a, []byte("A"), 0o644))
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
		require.NoError(t, os.WriteFile(tg, []byte("T"), 0o644))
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
		require.NoError(t, os.WriteFile(a, []byte("A"), 0o644))
		require.NoError(t, os.Link(a, b))
		require.Error(t, filemodel.RenameTo(a, b))
		require.FileExists(t, a)
		require.FileExists(t, b)
	})

	t.Run("hard links differing in case", func(t *testing.T) {
		dir := t.TempDir()
		a, b := filepath.Join(dir, "a"), filepath.Join(dir, "A")
		require.NoError(t, os.WriteFile(a, []byte("A"), 0o644))
		require.NoError(t, os.Link(a, b))
		require.Error(t, filemodel.RenameTo(a, b))
		require.FileExists(t, a)
		require.FileExists(t, b)
	})

	t.Run("case-only", func(t *testing.T) {
		dir := t.TempDir()
		a, b := filepath.Join(dir, "a"), filepath.Join(dir, "A")
		require.NoError(t, os.WriteFile(a, []byte("A"), 0o644))
		require.NoError(t, filemodel.RenameTo(a, b))
		require.Equal(t, "A", read(b))
		ents, err := os.ReadDir(dir)
		require.NoError(t, err)
		require.Len(t, ents, 1)
		require.Equal(t, "A", ents[0].Name())
	})

	t.Run("fallback never replaces", func(t *testing.T) {
		dir := t.TempDir()
		a, b, c := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "c")
		require.NoError(t, os.WriteFile(a, []byte("A"), 0o644))
		require.NoError(t, os.WriteFile(b, []byte("B"), 0o644))

		require.Error(t, filemodel.RenameCheck(a, b))
		require.Equal(t, "B", read(b))
		require.NoError(t, filemodel.RenameCheck(a, c))
		require.Equal(t, "A", read(c))
		require.NoFileExists(t, a)

		require.NoError(t, os.Symlink(filepath.Join(dir, "gone"), a))
		require.Error(t, filemodel.RenameCheck(c, a))
		require.FileExists(t, c)
		require.Error(t, filemodel.RenameCheck(dir, filepath.Join(t.TempDir(), "x")))
	})
}
