// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/emad-elsaid/bui-go/kit"
)

func press(f *fileBrowser, key string) {
	fbKeymap(f, &kit.InputEvent{Keysym: key})
}

func TestFBDeleteConfirm(t *testing.T) {
	tests := []struct {
		name   string
		cancel func(f *fileBrowser)
	}{
		{"other key", func(f *fileBrowser) { press(f, "Down") }},
		{"escape", func(f *fileBrowser) { press(f, "Escape") }},
		{"selection change", func(f *fileBrowser) { fbClickSelect(f, visIndex(f, "b"), 0) }},
		{"directory change", func(f *fileBrowser) { fbNavigate(f, f.dir, false) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			a := filepath.Join(dir, "a")
			writeFile(t, a, 1, time.Now())
			writeFile(t, filepath.Join(dir, "b"), 1, time.Now())
			_, f := newTestBrowser(t, dir)
			fbClickSelect(f, visIndex(f, "a"), 0)
			press(f, "Delete")
			require.FileExists(t, a)
			require.Contains(t, fbConfirmText(f), `delete "a"`)
			tc.cancel(f)
			require.Empty(t, fbConfirmText(f))
			fbClickSelect(f, visIndex(f, "a"), 0)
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
		fbClickSelect(f, visIndex(f, "a"), 0)
		press(f, "Delete")
		f.fname.Text += "x"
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
		fbClickSelect(f, visIndex(f, "a"), 0)
		press(f, "Delete")
		press(f, "Delete")
		require.NoFileExists(t, a)
		require.Empty(t, fbConfirmText(f))
	})
	t.Run("symlink removes only the link", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		writeFile(t, target, 1, time.Now())
		require.NoError(t, os.Symlink(target, filepath.Join(dir, "link")))
		_, f := newTestBrowser(t, dir)
		i := visIndex(f, "link")
		require.False(t, fbDelete(f, i))
		require.True(t, fbDelete(f, i))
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
		fbDelete(f, i)
		require.False(t, fbDelete(f, i))
		require.DirExists(t, sub)
		require.Contains(t, f.err, "not empty")
	})
}

func TestFBRenameNoReplace(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	require.NoError(t, os.WriteFile(a, []byte("A"), 0o644))
	require.NoError(t, os.WriteFile(b, []byte("B"), 0o644))
	require.Error(t, fbRenameTo(a, b))
	got, err := os.ReadFile(b)
	require.NoError(t, err)
	require.Equal(t, "B", string(got))
	require.FileExists(t, a)
	require.NoError(t, fbRenameTo(a, filepath.Join(dir, "c")))
}
