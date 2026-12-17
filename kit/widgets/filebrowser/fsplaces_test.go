// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/filelist"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
	"github.com/stretchr/testify/require"
)

func TestBookmarksRoundTripKeepsLabels(t *testing.T) {
	dir := t.TempDir()
	alpha := filepath.Join(dir, "alpha")
	beta := filepath.Join(dir, "beta")
	require.NoError(t, os.Mkdir(alpha, 0o755))
	require.NoError(t, os.Mkdir(beta, 0o755))

	g := &filemodel.Browser{BookmarksPath: filepath.Join(dir, "cfg", "deep", "bookmarks.txt")}
	filemodel.PlaceAdd(g, FBCatBookmarks, alpha, "Mine", "BOOKMARKS", false)
	filemodel.PlaceAdd(g, FBCatBookmarks, beta, "", "BOOKMARKS", false)
	filemodel.AddRecent(g, beta)
	require.NoError(t, filemodel.WriteBookmarks(g))
	_, err := os.Stat(g.BookmarksPath + ".tmp")
	require.True(t, os.IsNotExist(err))

	h := &filemodel.Browser{BookmarksPath: g.BookmarksPath}
	require.NoError(t, filemodel.ReadBookmarks(h))
	require.Equal(t, g.Places[FBCatBookmarks], h.Places[FBCatBookmarks])
	require.Equal(t, "Mine", h.Places[FBCatBookmarks][0].Label)
	require.Equal(t, "beta", h.Places[FBCatBookmarks][1].Label)
	require.Equal(t, beta+"/", h.Places[FBCatRecent][0].Path)
}

func TestBookmarksWriteSkipsNewlinePaths(t *testing.T) {
	dir := t.TempDir()
	g := &filemodel.Browser{BookmarksPath: filepath.Join(dir, "b.txt")}
	g.Places[FBCatBookmarks] = []FBPlace{{Path: "/a\n/b", Label: "x"}}
	require.NoError(t, filemodel.WriteBookmarks(g))
	data, err := os.ReadFile(g.BookmarksPath)
	require.NoError(t, err)
	require.Equal(t, "[Bookmarks]\n[Recent]\n", string(data))
}

func TestBookmarksWriteErrorIsReported(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o644))
	g := &filemodel.Browser{BookmarksPath: filepath.Join(blocker, "sub", "b.txt")}
	require.Error(t, filemodel.WriteBookmarks(g))
	g.List = filelist.New()
	filemodel.SaveBookmarks(g)
	require.Equal(t, "Could not save bookmarks", g.Err)
}

func TestXDGUserDirsParsedOnce(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	cfg := "# c\nXDG_MUSIC_DIR=\"$HOME/Tunes\"\nXDG_VIDEOS_DIR=\"/abs/v\"\nbad=oops\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "user-dirs.dirs"), []byte(cfg), 0o644))
	got := filemodel.XdgUserDirs("/home/u")
	require.Equal(t, map[string]string{
		"XDG_MUSIC_DIR":  "/home/u/Tunes",
		"XDG_VIDEOS_DIR": "/abs/v",
	}, got)
}

func TestFBReadDirListsLinks(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "d"), 0o755))
	require.NoError(t, os.Symlink(filepath.Join(dir, "d"), filepath.Join(dir, "lnk")))
	require.NoError(t, os.Symlink(filepath.Join(dir, "nope"), filepath.Join(dir, "dead")))
	f := newBareBrowser(dir)

	byName := map[string]FBEntry{}
	for _, e := range f.All {
		byName[e.Name] = e
	}
	require.Equal(t, FBKindDir, byName["lnk"].Kind)
	require.True(t, byName["lnk"].Link)
	require.Equal(t, FBKindFile, byName["dead"].Kind)
	require.True(t, byName["dead"].Link)
}

func TestBookmarksConcurrentSaves(t *testing.T) {
	dir := t.TempDir()
	alpha := filepath.Join(dir, "alpha")
	require.NoError(t, os.Mkdir(alpha, 0o755))
	path := filepath.Join(dir, "cfg", "bookmarks.txt")
	var wg sync.WaitGroup
	errs := make(chan error, 64)

	for range 16 {
		wg.Go(func() {
			g := &filemodel.Browser{BookmarksPath: path}
			filemodel.PlaceAdd(g, FBCatBookmarks, alpha, "Mine", "BOOKMARKS", false)

			for range 20 {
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
	require.Len(t, h.Places[FBCatBookmarks], 1)
}

func TestBookmarksOversizedLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "b.txt")
	orig := "[Bookmarks]\n" + strings.Repeat("x", 2<<20) + "\n" + dir + "\n"
	require.NoError(t, os.WriteFile(path, []byte(orig), 0o644))
	g := &filemodel.Browser{BookmarksPath: path}
	require.Error(t, filemodel.ReadBookmarks(g))
	require.Equal(t, "Could not read bookmarks", g.Err)
	require.Error(t, filemodel.WriteBookmarks(g))
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, orig, string(got))
}
