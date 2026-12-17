// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"

	"github.com/stretchr/testify/require"
)

func TestFBPathCollapse(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX path semantics")
	}

	for _, c := range []struct{ in, want string }{
		{"/a/b/../..", "/"},
		{"/a//b/./c", "/a/b/c"},
		{"//", "/"},
		{"/..", "/"},
		{"/a/b/../c/", "/a/c"},
		{"/", "/"},
	} {
		t.Run(c.in, func(t *testing.T) {
			require.Equal(t, c.want, fbPathCollapse(c.in))
		})
	}
}

func TestFBPathResolve(t *testing.T) {
	require.Equal(t, "/tmp/x", fbPathResolve("/d/", "/tmp/x"))
	require.Equal(t, "/d/sub/f", fbPathResolve("/d/", "sub/f"))
	require.Equal(t, "/d/f", fbPathResolve("/d/e/", "../f"))
}

func TestOverwriteLabelForTypedAbsolutePath(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	existing := filepath.Join(other, "x.txt")
	writeFile(t, existing, 1, time.Now())
	n, f := newTestBrowser(t, dir)
	kit.SetPropNum(n, "mode", float64(kit.FBModeSave))
	f.fname.Text = existing
	fbUpdateExec(f)
	require.Equal(t, "Overwrite", f.bExec.Text)
}

func TestMountUnescape(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`/mnt/a\040b`, "/mnt/a b"},
		{`/mnt/plain`, "/mnt/plain"},
		{`/mnt/t\011ab`, "/mnt/t\tab"},
		{`/mnt/bad\0x`, `/mnt/bad\0x`},
		{`/mnt/end\04`, `/mnt/end\04`},
	} {
		require.Equal(t, c.want, mountUnescape(c.in), c.in)
	}
}

func TestFBRenameRefusesBadNames(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a"), 1, time.Now())
	_, f := newTestBrowser(t, dir)
	ia := visIndex(f, "a")
	require.GreaterOrEqual(t, ia, 0)

	for _, name := range []string{".", ".."} {
		require.False(t, fbRename(f, ia, name), name)
	}
	require.True(t, fbPathExists(filepath.Join(dir, "a")))
}

func TestFBRenameCaseOnly(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a"), 1, time.Now())
	_, f := newTestBrowser(t, dir)
	require.True(t, fbRename(f, visIndex(f, "a"), "A"))
	_, err := os.Stat(filepath.Join(dir, "A"))
	require.NoError(t, err)
}

func TestFBDeleteReportsReason(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "full")
	require.NoError(t, os.Mkdir(sub, 0o755))
	writeFile(t, filepath.Join(sub, "f"), 1, time.Now())
	_, f := newTestBrowser(t, dir)
	i := visIndex(f, "full")
	require.False(t, fbDelete(f, i))
	require.False(t, fbDelete(f, i))
	require.Contains(t, f.err, "Could not delete")
	require.Contains(t, f.err, "not empty")
}
