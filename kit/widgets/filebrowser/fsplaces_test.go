// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"github.com/emad-elsaid/bui-go/kit"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBookmarksRoundTripKeepsLabels(t *testing.T) {
	dir := t.TempDir()
	alpha := filepath.Join(dir, "alpha")
	beta := filepath.Join(dir, "beta")
	require.NoError(t, os.Mkdir(alpha, 0o755))
	require.NoError(t, os.Mkdir(beta, 0o755))

	g := &fileBrowser{bookmarksPath: filepath.Join(dir, "cfg", "deep", "bookmarks.txt")}
	fbPlaceAdd(g, FBCatBookmarks, alpha, "Mine", "BOOKMARKS", false)
	fbPlaceAdd(g, FBCatBookmarks, beta, "", "BOOKMARKS", false)
	fbAddRecent(g, beta)
	require.NoError(t, fbWriteBookmarks(g))
	_, err := os.Stat(g.bookmarksPath + ".tmp")
	require.True(t, os.IsNotExist(err))

	h := &fileBrowser{bookmarksPath: g.bookmarksPath}
	require.NoError(t, fbReadBookmarks(h))
	require.Equal(t, g.places[FBCatBookmarks], h.places[FBCatBookmarks])
	require.Equal(t, "Mine", h.places[FBCatBookmarks][0].Label)
	require.Equal(t, "beta", h.places[FBCatBookmarks][1].Label)
	require.Equal(t, beta+"/", h.places[FBCatRecent][0].Path)
}

func TestBookmarksWriteSkipsNewlinePaths(t *testing.T) {
	dir := t.TempDir()
	g := &fileBrowser{bookmarksPath: filepath.Join(dir, "b.txt")}
	g.places[FBCatBookmarks] = []FBPlace{{Path: "/a\n/b", Label: "x"}}
	require.NoError(t, fbWriteBookmarks(g))
	data, err := os.ReadFile(g.bookmarksPath)
	require.NoError(t, err)
	require.Equal(t, "[Bookmarks]\n[Recent]\n", string(data))
}

func TestBookmarksWriteErrorIsReported(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o644))
	g := &fileBrowser{bookmarksPath: filepath.Join(blocker, "sub", "b.txt")}
	require.Error(t, fbWriteBookmarks(g))
	g.list = kit.NewColumn().BaseWidget()
	fbSaveBookmarks(g)
	require.Equal(t, "Could not save bookmarks", g.err)
}

func TestXDGUserDirsParsedOnce(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	cfg := "# c\nXDG_MUSIC_DIR=\"$HOME/Tunes\"\nXDG_VIDEOS_DIR=\"/abs/v\"\nbad=oops\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "user-dirs.dirs"), []byte(cfg), 0o644))
	got := xdgUserDirs("/home/u")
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
	for _, e := range f.all {
		byName[e.Name] = e
	}
	require.Equal(t, FBKindDir, byName["lnk"].Kind)
	require.True(t, byName["lnk"].Link)
	require.Equal(t, FBKindFile, byName["dead"].Kind)
	require.True(t, byName["dead"].Link)
}

func TestFBPlacesHotGoesStale(t *testing.T) {
	g := &fileBrowser{}
	fbPlaceAdd(g, FBCatBookmarks, "/a", "", "BOOKMARKS", false)
	fbPlaceAdd(g, FBCatBookmarks, "/b", "", "BOOKMARKS", false)
	n := NewFsmenu().BaseWidget()
	n.Widget.(*Fsmenu).view = fbPlacesView{f: g, cat: FBCatBookmarks}
	n.Hot, n.Desc = 1, "/b/"
	require.Equal(t, 1, fbPlacesHot(n))
	fbPlaceRemove(g, FBCatBookmarks, 0)
	require.Equal(t, -1, fbPlacesHot(n))
}

func TestBookmarksConcurrentSaves(t *testing.T) {
	dir := t.TempDir()
	alpha := filepath.Join(dir, "alpha")
	require.NoError(t, os.Mkdir(alpha, 0o755))
	path := filepath.Join(dir, "cfg", "bookmarks.txt")
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			g := &fileBrowser{bookmarksPath: path}
			fbPlaceAdd(g, FBCatBookmarks, alpha, "Mine", "BOOKMARKS", false)
			for j := 0; j < 20; j++ {
				if err := fbWriteBookmarks(g); err != nil {
					errs <- err
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	ents, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	require.Len(t, ents, 1)
	h := &fileBrowser{bookmarksPath: path}
	require.NoError(t, fbReadBookmarks(h))
	require.Len(t, h.places[FBCatBookmarks], 1)
}

func TestBookmarksOversizedLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "b.txt")
	orig := "[Bookmarks]\n" + strings.Repeat("x", 2<<20) + "\n" + dir + "\n"
	require.NoError(t, os.WriteFile(path, []byte(orig), 0o644))
	g := &fileBrowser{bookmarksPath: path}
	require.Error(t, fbReadBookmarks(g))
	require.Equal(t, "Could not read bookmarks", g.err)
	require.Error(t, fbWriteBookmarks(g))
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, orig, string(got))
}
