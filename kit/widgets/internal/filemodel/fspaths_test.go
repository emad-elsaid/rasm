// SPDX-License-Identifier: GPL-3.0-or-later

package filemodel_test

import (
	"runtime"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
	"github.com/stretchr/testify/require"
)

func TestPathJoin(t *testing.T) {
	t.Run("join", func(t *testing.T) {
		require.Equal(t, "/a/b", filemodel.PathJoin("/a", "b"))
		require.Equal(t, "/a/b", filemodel.PathJoin("/a/", "b"))
		require.Equal(t, "b", filemodel.PathJoin("", "b"))
	})
	t.Run("slash ensure and strip", func(t *testing.T) {
		require.Equal(t, "/a/", filemodel.PathSlashEnsure("/a"))
		require.Equal(t, "/a/", filemodel.PathSlashEnsure("/a/"))
		require.Equal(t, "/", filemodel.PathSlashEnsure("/"))
		require.Equal(t, "/a/b", filemodel.PathStripSlash("/a/b/"))
		require.Equal(t, "/", filemodel.PathStripSlash("/"))
	})
	t.Run("parent", func(t *testing.T) {
		cases := [][2]string{
			{"/a/b", "/a/"}, {"/a/b/", "/a/"}, {"/a", "/"}, {"/a/", "/"},
		}
		for _, c := range cases {
			got, ok := filemodel.PathParent(c[0])
			require.True(t, ok, c[0])
			require.Equal(t, c[1], got, c[0])
		}
		_, ok := filemodel.PathParent("/")
		require.False(t, ok)
	})
	t.Run("basename", func(t *testing.T) {
		require.Equal(t, "b", filemodel.PathBasename("/a/b/"))
		require.Equal(t, "a", filemodel.PathBasename("/a"))
		require.Equal(t, "", filemodel.PathBasename("/"))
	})
	t.Run("normalize", func(t *testing.T) {
		require.Equal(t, "/a/c/d", filemodel.PathNormalize("/a/b/../c/./d//"))
		require.Equal(t, "/", filemodel.PathNormalize("/a/../.."))
		require.Equal(t, "/x", filemodel.PathNormalize("/x/."))
	})
	t.Run("home", func(t *testing.T) {
		t.Setenv("HOME", "/home/tester")
		require.Equal(t, "/home/tester/docs", filemodel.PathNormalize("~/docs"))
		require.Equal(t, "/home/tester", filemodel.PathNormalize("~"))
	})
	t.Run("resolve", func(t *testing.T) {
		require.Equal(t, "/a/b/d", filemodel.PathResolve("/a/b", "c/../d"))
		require.Equal(t, "/y", filemodel.PathResolve("/a/b", "/x/../y"))
		require.Equal(t, "/a/b", filemodel.PathResolve("/a/b", ""))
	})
}

func TestPathCollapse(t *testing.T) {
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
			require.Equal(t, c.want, filemodel.PathCollapse(c.in))
		})
	}
}

func TestPathResolve(t *testing.T) {
	require.Equal(t, "/tmp/x", filemodel.PathResolve("/d/", "/tmp/x"))
	require.Equal(t, "/d/sub/f", filemodel.PathResolve("/d/", "sub/f"))
	require.Equal(t, "/d/f", filemodel.PathResolve("/d/e/", "../f"))
}
