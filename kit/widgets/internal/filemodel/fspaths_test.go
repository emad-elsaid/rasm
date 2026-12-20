// SPDX-License-Identifier: GPL-3.0-or-later

package filemodel_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
	"github.com/stretchr/testify/require"
)

func nativePath(path string) string {
	return filepath.VolumeName(os.TempDir()) + filepath.FromSlash(path)
}

func TestPathJoin(t *testing.T) {
	root, a, ab := nativePath("/"), nativePath("/a"), nativePath("/a/b")
	aDir := nativePath("/a/")
	t.Run("join", func(t *testing.T) {
		require.Equal(t, ab, filemodel.PathJoin(a, "b"))
		require.Equal(t, ab, filemodel.PathJoin(aDir, "b"))
		require.Equal(t, "b", filemodel.PathJoin("", "b"))
	})
	t.Run("slash ensure and strip", func(t *testing.T) {
		require.Equal(t, aDir, filemodel.PathSlashEnsure(a))
		require.Equal(t, aDir, filemodel.PathSlashEnsure(aDir))
		require.Equal(t, root, filemodel.PathSlashEnsure(root))
		require.Equal(t, ab, filemodel.PathStripSlash(nativePath("/a/b/")))
		require.Equal(t, root, filemodel.PathStripSlash(root))
	})
	t.Run("parent", func(t *testing.T) {
		cases := [][2]string{
			{ab, aDir}, {nativePath("/a/b/"), aDir}, {a, root}, {aDir, root},
		}
		for _, c := range cases {
			got, ok := filemodel.PathParent(c[0])
			require.True(t, ok, c[0])
			require.Equal(t, c[1], got, c[0])
		}
		_, ok := filemodel.PathParent(root)
		require.False(t, ok)
	})
	t.Run("basename", func(t *testing.T) {
		require.Equal(t, "b", filemodel.PathBasename(nativePath("/a/b/")))
		require.Equal(t, "a", filemodel.PathBasename(a))
		require.Equal(t, "", filemodel.PathBasename("/"))
	})
	t.Run("normalize", func(t *testing.T) {
		require.Equal(t, nativePath("/a/c/d"), filemodel.PathNormalize(nativePath("/a/b/../c/./d//")))
		require.Equal(t, root, filemodel.PathNormalize(nativePath("/a/../..")))
		require.Equal(t, nativePath("/x"), filemodel.PathNormalize(nativePath("/x/.")))
	})
	t.Run("home", func(t *testing.T) {
		t.Setenv("HOME", nativePath("/home/tester"))
		require.Equal(t, nativePath("/home/tester/docs"), filemodel.PathNormalize("~/docs"))
		require.Equal(t, nativePath("/home/tester"), filemodel.PathNormalize("~"))
	})
	t.Run("resolve", func(t *testing.T) {
		require.Equal(t, nativePath("/a/b/d"), filemodel.PathResolve(ab, "c/../d"))
		require.Equal(t, nativePath("/y"), filemodel.PathResolve(ab, nativePath("/x/../y")))
		require.Equal(t, ab, filemodel.PathResolve(ab, ""))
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
			require.Equal(t, nativePath(c.want), filemodel.PathCollapse(nativePath(c.in)))
		})
	}
}

func TestPathResolve(t *testing.T) {
	require.Equal(t, nativePath("/tmp/x"), filemodel.PathResolve(nativePath("/d/"), nativePath("/tmp/x")))
	require.Equal(t, nativePath("/d/sub/f"), filemodel.PathResolve(nativePath("/d/"), "sub/f"))
	require.Equal(t, nativePath("/d/f"), filemodel.PathResolve(nativePath("/d/e/"), "../f"))
}
