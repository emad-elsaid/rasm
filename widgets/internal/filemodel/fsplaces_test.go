// SPDX-License-Identifier: GPL-3.0-or-later

package filemodel_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/internal/filemodel"
	"github.com/stretchr/testify/require"
)

func TestMountUnescape(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`/mnt/a\040b`, "/mnt/a b"},
		{`/mnt/plain`, "/mnt/plain"},
		{`/mnt/t\011ab`, "/mnt/t\tab"},
		{`/mnt/bad\0x`, `/mnt/bad\0x`},
		{`/mnt/end\04`, `/mnt/end\04`},
	} {
		require.Equal(t, c.want, filemodel.MountUnescape(c.in), c.in)
	}
}

func TestXdgUserDirs(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	cfg := "# c\nXDG_MUSIC_DIR=\"$HOME/Tunes\"\nXDG_VIDEOS_DIR=\"/abs/v\"\nbad=oops\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "user-dirs.dirs"), []byte(cfg), 0o600))

	got := filemodel.XdgUserDirs("/home/u")
	require.Equal(t, map[string]string{
		"XDG_MUSIC_DIR":  "/home/u/Tunes",
		"XDG_VIDEOS_DIR": "/abs/v",
	}, got)
}

func TestPlaceAdd(t *testing.T) {
	dir := t.TempDir()
	alpha := filepath.Join(dir, "alpha")
	beta := filepath.Join(dir, "beta")

	require.NoError(t, os.Mkdir(alpha, 0o750))
	require.NoError(t, os.Mkdir(beta, 0o750))

	f := &filemodel.Browser{}
	filemodel.PlaceAdd(f, filemodel.FBCatBookmarks, beta, "", icons.Bookmarks(), false)
	filemodel.PlaceAdd(f, filemodel.FBCatBookmarks, alpha, "", icons.Bookmarks(), false)
	filemodel.PlaceAdd(f, filemodel.FBCatBookmarks, beta, "", icons.Bookmarks(), false) // no duplicate
	require.Len(t, f.Places[filemodel.FBCatBookmarks], 2)
	require.Equal(t, "beta", f.Places[filemodel.FBCatBookmarks][0].Label)

	t.Run("sorted", func(t *testing.T) {
		g := &filemodel.Browser{}
		filemodel.PlaceAdd(g, filemodel.FBCatVolumes, nativePath("/z"), "", icons.DiskDrive(), true)
		filemodel.PlaceAdd(g, filemodel.FBCatVolumes, nativePath("/a"), "", icons.DiskDrive(), true)
		filemodel.PlaceAdd(g, filemodel.FBCatVolumes, nativePath("/m"), "", icons.DiskDrive(), true)
		require.Equal(t, []string{nativePath("/a/"), nativePath("/m/"), nativePath("/z/")}, []string{
			g.Places[filemodel.FBCatVolumes][0].Path, g.Places[filemodel.FBCatVolumes][1].Path,
			g.Places[filemodel.FBCatVolumes][2].Path,
		})
	})

	t.Run("recent", func(t *testing.T) {
		g := &filemodel.Browser{}
		filemodel.AddRecent(g, alpha)
		filemodel.AddRecent(g, beta)
		require.Equal(t, []string{beta, alpha}, []string{
			g.Places[filemodel.FBCatRecent][0].Path, g.Places[filemodel.FBCatRecent][1].Path,
		})
		filemodel.AddRecent(g, alpha) // moves to the front
		require.Equal(t, alpha, g.Places[filemodel.FBCatRecent][0].Path)
	})

	t.Run("write and read", func(t *testing.T) {
		g := &filemodel.Browser{BookmarksPath: filepath.Join(dir, "cfg", "bookmarks.txt")}
		filemodel.PlaceAdd(g, filemodel.FBCatBookmarks, alpha, "", icons.Bookmarks(), false)
		filemodel.AddRecent(g, beta)
		require.NoError(t, filemodel.WriteBookmarks(g))

		data, err := os.ReadFile(g.BookmarksPath)
		require.NoError(t, err)

		text := string(data)
		require.True(t, strings.HasPrefix(text, "[Bookmarks]\n"))
		require.Contains(t, text, alpha)
		require.Contains(t, text, beta)

		h := &filemodel.Browser{BookmarksPath: g.BookmarksPath}
		require.NoError(t, filemodel.ReadBookmarks(h))
		require.Equal(t, alpha+string(os.PathSeparator), h.Places[filemodel.FBCatBookmarks][0].Path)
		require.Equal(t, beta+string(os.PathSeparator), h.Places[filemodel.FBCatRecent][0].Path)
	})

	t.Run("read skips labels and gone paths", func(t *testing.T) {
		path := filepath.Join(dir, "bookmarks.txt")
		content := "[Bookmarks]\n!#!My label\n" + filepath.Join(dir, "gone") + "\n" + alpha + "\n"
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

		g := &filemodel.Browser{BookmarksPath: path}
		require.NoError(t, filemodel.ReadBookmarks(g))
		require.Len(t, g.Places[filemodel.FBCatBookmarks], 1)
		require.Equal(t, alpha+string(os.PathSeparator), g.Places[filemodel.FBCatBookmarks][0].Path)
	})

	t.Run("default paths", func(t *testing.T) {
		t.Setenv("RASM_BOOKMARKS", "/tmp/custom.txt")
		require.Equal(t, "/tmp/custom.txt", filemodel.DefaultBookmarksPath())
		t.Setenv("XDG_CONFIG_HOME", dir)
		require.Equal(t, filepath.Join(dir, "rasm", "bookmarks.txt"), filemodel.OSBookmarksPath())
	})
}

func TestWriteBookmarks(t *testing.T) {
	t.Run("BookmarksRoundTripKeepsLabels", func(t *testing.T) {
		dir := t.TempDir()
		alpha := filepath.Join(dir, "alpha")
		beta := filepath.Join(dir, "beta")

		require.NoError(t, os.Mkdir(alpha, 0o750))
		require.NoError(t, os.Mkdir(beta, 0o750))

		g := &filemodel.Browser{BookmarksPath: filepath.Join(dir, "cfg", "deep", "bookmarks.txt")}
		filemodel.PlaceAdd(g, filemodel.FBCatBookmarks, alpha, "Mine", icons.Bookmarks(), false)
		filemodel.PlaceAdd(g, filemodel.FBCatBookmarks, beta, "", icons.Bookmarks(), false)
		filemodel.AddRecent(g, beta)
		require.NoError(t, filemodel.WriteBookmarks(g))

		_, err := os.Stat(g.BookmarksPath + ".tmp")
		require.True(t, os.IsNotExist(err))

		h := &filemodel.Browser{BookmarksPath: g.BookmarksPath}
		require.NoError(t, filemodel.ReadBookmarks(h))
		require.Equal(t, g.Places[filemodel.FBCatBookmarks], h.Places[filemodel.FBCatBookmarks])
		require.Equal(t, "Mine", h.Places[filemodel.FBCatBookmarks][0].Label)
		require.Equal(t, "beta", h.Places[filemodel.FBCatBookmarks][1].Label)
		require.Equal(t, beta+string(os.PathSeparator), h.Places[filemodel.FBCatRecent][0].Path)
	})

	t.Run("BookmarksWriteSkipsNewlinePaths", func(t *testing.T) {
		dir := t.TempDir()
		g := &filemodel.Browser{BookmarksPath: filepath.Join(dir, "b.txt")}

		g.Places[filemodel.FBCatBookmarks] = []filemodel.FBPlace{{Path: "/a\n/b", Label: "x"}}
		require.NoError(t, filemodel.WriteBookmarks(g))

		data, err := os.ReadFile(g.BookmarksPath)
		require.NoError(t, err)
		require.Equal(t, "[Bookmarks]\n[Recent]\n", string(data))
	})

	t.Run("BookmarksWriteErrorIsReported", func(t *testing.T) {
		dir := t.TempDir()
		blocker := filepath.Join(dir, "file")
		require.NoError(t, os.WriteFile(blocker, nil, 0o600))

		g := &filemodel.Browser{BookmarksPath: filepath.Join(blocker, "sub", "b.txt")}
		require.Error(t, filemodel.WriteBookmarks(g))

		g.List = filelist.New()
		filemodel.SaveBookmarks(g)
		require.Equal(t, "Could not save bookmarks", g.Err)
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
				g := &filemodel.Browser{BookmarksPath: path}
				filemodel.PlaceAdd(g, filemodel.FBCatBookmarks, alpha, "Mine", icons.Bookmarks(), false)

				for range saves {
					if err := filemodel.WriteBookmarks(g); err != nil {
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

		h := &filemodel.Browser{BookmarksPath: path}
		require.NoError(t, filemodel.ReadBookmarks(h))
		require.Len(t, h.Places[filemodel.FBCatBookmarks], 1)
	})

	t.Run("BookmarksOversizedLine", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "b.txt")
		orig := "[Bookmarks]\n" + strings.Repeat("x", 2<<20) + "\n" + dir + "\n"
		require.NoError(t, os.WriteFile(path, []byte(orig), 0o600))

		g := &filemodel.Browser{BookmarksPath: path}
		require.Error(t, filemodel.ReadBookmarks(g))
		require.Equal(t, "Could not read bookmarks", g.Err)
		require.Error(t, filemodel.WriteBookmarks(g))

		got, err := fs.ReadFile(os.DirFS(dir), "b.txt")

		require.NoError(t, err)
		require.Equal(t, orig, string(got))
	})
}
