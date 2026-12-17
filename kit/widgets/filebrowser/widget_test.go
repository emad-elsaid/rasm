// Tests for the file browser: paths, listing and sort, filters, bookmarks,
// selection, column formatting and file operations in a temp folder.
// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/filelist"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
	"github.com/stretchr/testify/require"
)

// -- helpers -----------------------------------------------------------

// newBareBrowser builds just enough state for the pure listing/model tests.
func newBareBrowser(dir string) *filemodel.Browser {
	list := filelist.New()
	f := filemodel.Of(list)
	f.Dir = dir
	f.Fname = text.New("", "", text.Opt{})
	f.BExec = button.New("", button.Opt{})
	f.BExec.Text = "Open"

	filemodel.ReadDir(f)
	filemodel.FilterSort(f)

	return f
}

// newTestBrowser uses the public constructor, so parts and properties are wired.
func newTestBrowser(t *testing.T, dir string) (*Filebrowser, *filemodel.Browser) {
	t.Helper()
	n := New("", Opt{})
	require.NotNil(t, n)
	f := n.state
	f.BookmarksPath = filepath.Join(t.TempDir(), "bookmarks.txt")
	filemodel.Navigate(f, dir, false)

	return n, f
}

func writeFile(t *testing.T, path string, size int, mtime time.Time) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, make([]byte, size), 0o644))
	require.NoError(t, os.Chtimes(path, mtime, mtime))
}

func visIndex(f *filemodel.Browser, name string) int {
	for i := range f.Nvis {
		if filemodel.VisEntry(f, i).Name == name {
			return i
		}
	}

	return -1
}

func visibleNames(f *filemodel.Browser) []string {
	names := make([]string, f.Nvis)
	for i := range f.Nvis {
		names[i] = filemodel.VisEntry(f, i).Name
	}

	return names
}

// -- paths -------------------------------------------------------------

func TestFBPathHelpers(t *testing.T) {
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

// -- column formatting -------------------------------------------------

func TestFBFileIconName(t *testing.T) {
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
		require.Equal(t, c.want, filemodel.FileIconName(c.name), c.name)
	}
}

func TestFBEntryDetailsFormat(t *testing.T) {
	now := time.Date(2026, 12, 7, 14, 5, 0, 0, time.Local)
	f := &filemodel.Browser{Today: now, Yesterday: now.Add(-24 * time.Hour)}

	e := &FBEntry{Name: "a.txt", Kind: FBKindFile, Size: 1536, Mtime: now}
	filemodel.EntryDetails(f, e)
	require.True(t, e.HasDetails)
	require.Equal(t, "Today 14:05", e.Date)
	require.Equal(t, "2 KB", e.SizeStr) // BLI_str_format_byte_unit(base_10)
	require.NotZero(t, e.Icon)

	y := &FBEntry{Name: "b.bin", Kind: FBKindFile, Mtime: now.Add(-24 * time.Hour)}
	filemodel.EntryDetails(f, y)
	require.Equal(t, "Yesterday 14:05", y.Date)

	old := &FBEntry{
		Name: "c.bin", Kind: FBKindFile,
		Mtime: time.Date(2020, 1, 2, 3, 4, 0, 0, time.Local),
	}
	filemodel.EntryDetails(f, old)
	require.Equal(t, "02 Jan 2020 03:04", old.Date)

	p := &FBEntry{Name: "..", Kind: FBKindParent}
	filemodel.EntryDetails(f, p)
	require.Empty(t, p.Date)
	require.Empty(t, p.SizeStr)
	require.NotZero(t, p.Icon)
}

// -- listing, sort and filters ----------------------------------------

func TestFBListingSort(t *testing.T) {
	dir := t.TempDir()
	base := time.Date(2026, 12, 7, 12, 0, 0, 0, time.Local)
	writeFile(t, filepath.Join(dir, "b.txt"), 100, base.Add(-3*time.Hour))
	writeFile(t, filepath.Join(dir, "a10.txt"), 300, base.Add(-1*time.Hour))
	writeFile(t, filepath.Join(dir, "a2.txt"), 200, base.Add(-2*time.Hour))
	writeFile(t, filepath.Join(dir, ".hidden"), 10, base)
	require.NoError(t, os.Mkdir(filepath.Join(dir, "Zdir"), 0o755))

	f := newBareBrowser(dir)
	require.Empty(t, f.Err)
	require.Equal(t, 1+4+1, len(f.All)) // "..", Zdir, three files, hidden
	require.Equal(t, []string{"..", "Zdir", "a2.txt", "a10.txt", "b.txt"}, visibleNames(f))

	t.Run("hidden", func(t *testing.T) {
		f.BHidden = toggle.New("", false, toggle.Opt{})
		f.BHidden.Value = 1
		filemodel.FilterSort(f)
		require.Equal(t, []string{"..", "Zdir", ".hidden", "a2.txt", "a10.txt", "b.txt"},
			visibleNames(f))
		f.BHidden = nil
		filemodel.FilterSort(f)
	})

	t.Run("time", func(t *testing.T) {
		f.Sort = FBSortTime
		filemodel.FilterSort(f)
		require.Equal(t, []string{"..", "Zdir", "a10.txt", "a2.txt", "b.txt"}, visibleNames(f))
		f.Sort = FBSortAlpha
	})

	t.Run("size", func(t *testing.T) {
		f.Sort = FBSortSize
		filemodel.FilterSort(f)
		require.Equal(t, []string{"..", "Zdir", "a10.txt", "a2.txt", "b.txt"}, visibleNames(f))
		f.Sort = FBSortAlpha
	})

	t.Run("invert", func(t *testing.T) {
		f.Invert = true
		filemodel.FilterSort(f)
		require.Equal(t, []string{"..", "Zdir", "b.txt", "a10.txt", "a2.txt"}, visibleNames(f))
		f.Invert = false
		filemodel.FilterSort(f)
	})

	t.Run("search", func(t *testing.T) {
		f.Search = "a"
		filemodel.FilterSort(f)
		require.Equal(t, []string{"..", "a2.txt", "a10.txt"}, visibleNames(f))
		f.Search = ""
		filemodel.FilterSort(f)
	})

	t.Run("directory mode", func(t *testing.T) {
		f.Mode = kit.FBModeDirectory
		filemodel.FilterSort(f)
		require.Equal(t, []string{"..", "Zdir"}, visibleNames(f))
		f.Mode = kit.FBModeOpen
		filemodel.FilterSort(f)
	})

	t.Run("same second mtime tie", func(t *testing.T) {
		d := t.TempDir()
		sec := time.Unix(1765000000, 0)
		writeFile(t, filepath.Join(d, "alpha"), 1, sec.Add(300*time.Millisecond))
		writeFile(t, filepath.Join(d, "beta"), 1, sec.Add(100*time.Millisecond))
		writeFile(t, filepath.Join(d, "gamma"), 1, sec.Add(200*time.Millisecond))
		g := newBareBrowser(d)
		g.Sort = FBSortTime
		filemodel.FilterSort(g)
		// time_t has whole seconds: ties fall through to the name
		require.Equal(t, []string{"..", "alpha", "beta", "gamma"}, visibleNames(g))
	})
}

func TestFBGlobAndFilters(t *testing.T) {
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
			require.Equal(t, c.want, filemodel.GlobMatch(c.pat, c.s), c.pat+" vs "+c.s)
		}
	})

	t.Run("parse", func(t *testing.T) {
		flt := filemodel.ParseFilter("Label\t.py *.txt")
		require.Equal(t, "Label", flt.Label)
		require.Equal(t, []string{"*.py", "*.txt"}, flt.Pats)

		flt = filemodel.ParseFilter(".py")
		require.Equal(t, ".py", flt.Label)
		require.Equal(t, []string{"*.py"}, flt.Pats)

		flt = filemodel.ParseFilter("a b,c;d")
		require.Equal(t, "a b,c;d", flt.Label)
		require.Equal(t, []string{"a", "b", "c", "d"}, flt.Pats)

		flt = filemodel.ParseFilter("")
		require.Empty(t, flt.Label)
		require.Empty(t, flt.Pats)

		flt = filemodel.ParseFilter("  ;,a")
		require.Equal(t, []string{"a"}, flt.Pats)
	})

	t.Run("fixed buffers", func(t *testing.T) {
		f := &filemodel.Browser{}
		filemodel.SearchSet(f, strings.Repeat("x", 400))
		require.Len(t, f.Search, filemodel.SearchMax)
		// "*search*" into char[300]: the closing '*' is the truncated byte
		require.Equal(t, "*"+strings.Repeat("x", filemodel.GlobMax-1),
			filemodel.SearchPattern(strings.Repeat("x", 400)))
		require.Len(t, filemodel.RenameName(strings.Repeat("y", 2000)), filemodel.RenameMax)
	})

	t.Run("filter selection", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a.txt"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "b.py"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "c.bin"), 1, time.Now())
		f := newBareBrowser(dir)
		f.FilterDD = dropdown.New("", nil, "", dropdown.Opt{})
		filemodel.FiltersSet(f, []string{"Scripts\t.py", "Text\t.txt .md"})
		require.Equal(t, []string{"Scripts", "Text"}, f.FilterDD.Items)

		f.FilterDD.Value = 1
		filemodel.FilterSort(f)
		require.Equal(t, []string{"..", "a.txt"}, visibleNames(f))

		f.FilterDD.Value = 0
		filemodel.FilterSort(f)
		require.Equal(t, []string{"..", "b.py"}, visibleNames(f))
	})
}

// -- bookmarks and places ----------------------------------------------

func TestFBPlacesBookmarks(t *testing.T) {
	dir := t.TempDir()
	alpha := filepath.Join(dir, "alpha")
	beta := filepath.Join(dir, "beta")
	require.NoError(t, os.Mkdir(alpha, 0o755))
	require.NoError(t, os.Mkdir(beta, 0o755))

	f := &filemodel.Browser{}
	filemodel.PlaceAdd(f, FBCatBookmarks, beta, "", "BOOKMARKS", false)
	filemodel.PlaceAdd(f, FBCatBookmarks, alpha, "", "BOOKMARKS", false)
	filemodel.PlaceAdd(f, FBCatBookmarks, beta, "", "BOOKMARKS", false) // no duplicate
	require.Len(t, f.Places[FBCatBookmarks], 2)
	require.Equal(t, "beta", f.Places[FBCatBookmarks][0].Label)

	t.Run("sorted", func(t *testing.T) {
		g := &filemodel.Browser{}
		filemodel.PlaceAdd(g, FBCatVolumes, "/z", "", "DISK_DRIVE", true)
		filemodel.PlaceAdd(g, FBCatVolumes, "/a", "", "DISK_DRIVE", true)
		filemodel.PlaceAdd(g, FBCatVolumes, "/m", "", "DISK_DRIVE", true)
		require.Equal(t, []string{"/a/", "/m/", "/z/"}, []string{
			g.Places[FBCatVolumes][0].Path, g.Places[FBCatVolumes][1].Path,
			g.Places[FBCatVolumes][2].Path,
		})
	})

	t.Run("recent", func(t *testing.T) {
		g := &filemodel.Browser{}
		filemodel.AddRecent(g, alpha)
		filemodel.AddRecent(g, beta)
		require.Equal(t, []string{beta, alpha}, []string{
			g.Places[FBCatRecent][0].Path, g.Places[FBCatRecent][1].Path,
		})
		filemodel.AddRecent(g, alpha) // moves to the front
		require.Equal(t, alpha, g.Places[FBCatRecent][0].Path)
	})

	t.Run("write and read", func(t *testing.T) {
		g := &filemodel.Browser{BookmarksPath: filepath.Join(dir, "cfg", "bookmarks.txt")}
		filemodel.PlaceAdd(g, FBCatBookmarks, alpha, "", "BOOKMARKS", false)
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
		require.Equal(t, alpha+"/", h.Places[FBCatBookmarks][0].Path)
		require.Equal(t, beta+"/", h.Places[FBCatRecent][0].Path)
	})

	t.Run("read skips labels and gone paths", func(t *testing.T) {
		path := filepath.Join(dir, "bookmarks.txt")
		content := "[Bookmarks]\n!#!My label\n" + filepath.Join(dir, "gone") + "\n" + alpha + "\n"
		require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
		g := &filemodel.Browser{BookmarksPath: path}
		require.NoError(t, filemodel.ReadBookmarks(g))
		require.Len(t, g.Places[FBCatBookmarks], 1)
		require.Equal(t, alpha+"/", g.Places[FBCatBookmarks][0].Path)
	})

	t.Run("default paths", func(t *testing.T) {
		t.Setenv("BUI_BOOKMARKS", "/tmp/custom.txt")
		require.Equal(t, "/tmp/custom.txt", filemodel.DefaultBookmarksPath())
		t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")
		require.Equal(t, "/tmp/xdg/bui/bookmarks.txt", filemodel.OSBookmarksPath())
	})
}

// -- selection ---------------------------------------------------------

func TestFBSelection(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a", "b", "c", "d"} {
		writeFile(t, filepath.Join(dir, name), 1, time.Now())
	}
	f := newBareBrowser(dir)
	f.Multiple = true
	// index 0 is "..", then a, b, c, d
	require.Equal(t, []string{"..", "a", "b", "c", "d"}, visibleNames(f))

	filemodel.ClickSelect(f, 1, 0)
	require.True(t, filemodel.VisEntry(f, 1).Sel)
	require.False(t, filemodel.VisEntry(f, 2).Sel)
	require.Equal(t, 1, f.Active)
	require.Equal(t, 1, f.Anchor)
	require.Equal(t, "a", f.Fname.Text)

	filemodel.ClickSelect(f, 2, kit.Ctrl)
	require.True(t, filemodel.VisEntry(f, 1).Sel)
	require.True(t, filemodel.VisEntry(f, 2).Sel)
	require.Equal(t, 2, f.Active)

	filemodel.ClickSelect(f, 3, kit.Shift)
	requireSelection(t, f, 2, 3) // Shift without Ctrl clears, then 2..3
	require.False(t, filemodel.VisEntry(f, 1).Sel)

	// a plain click clears the multi selection
	filemodel.ClickSelect(f, 3, 0)
	requireSelection(t, f, 1, 3)
	require.True(t, filemodel.VisEntry(f, 3).Sel)

	// Shift from the anchor fills a range and the parent never selects
	f.Anchor = 1
	filemodel.SelectNone(f)
	filemodel.ClickSelect(f, 3, kit.Shift)
	requireSelection(t, f, 3, 3) // 1..3
	require.False(t, filemodel.VisEntry(f, 0).Sel)

	// select all / none only touches files
	filemodel.SelectAll(f, true)
	requireSelection(t, f, 4, 4)
	require.False(t, filemodel.VisEntry(f, 0).Sel)
	filemodel.SelectAll(f, false)
	requireSelection(t, f, 0, -1)

	// a non-multiple click never toggles
	f.Multiple = false
	filemodel.ClickSelect(f, 1, kit.Ctrl)
	require.True(t, filemodel.VisEntry(f, 1).Sel)
	requireSelection(t, f, 1, 1)

	t.Run("walk", func(t *testing.T) {
		f.Multiple = true
		f.Active, f.Anchor = -1, -1
		filemodel.SelectNone(f)
		filemodel.Walk(f, 2, kit.Shift)
		require.Equal(t, 2, f.Active)
		requireSelection(t, f, 2, 2) // 1..2
		filemodel.Walk(f, 2, 0)
		requireSelection(t, f, 1, f.Active)
	})

	t.Run("stale anchor after filtering", func(t *testing.T) {
		f.Multiple = true
		f.Anchor = 99
		filemodel.FilterSort(f)
		require.LessOrEqual(t, f.Anchor, f.Nvis-1)
		filemodel.ClickSelect(f, 1, kit.Shift) // must not index past the list
		require.Equal(t, 1, f.Active)
	})

	t.Run("search shrinks under the anchor, then shift-extend", func(t *testing.T) {
		sdir := t.TempDir()
		for _, name := range []string{"b1", "b2", "b3", "c"} {
			writeFile(t, filepath.Join(sdir, name), 1, time.Now())
		}
		g := newBareBrowser(sdir)
		g.Multiple = true
		last := visIndex(g, "c")
		filemodel.ClickSelect(g, last, 0) // the anchor points at the last entry
		require.Equal(t, last, g.Anchor)

		filemodel.SearchSet(g, "b") // ".." and the three b files remain
		require.Equal(t, []string{"..", "b1", "b2", "b3"}, visibleNames(g))
		require.Equal(t, -1, g.Anchor) // its entry is gone; a clamped row would be another entry

		filemodel.ClickSelect(g, 1, kit.Shift) // no Anchor: a plain select
		require.Equal(t, 1, g.Active)
		requireSelection(t, g, 1, 1)
	})
}

func requireSelection(t *testing.T, f *filemodel.Browser, count, last int) {
	t.Helper()
	gotCount, gotLast := filemodel.CountSelected(f, false)
	require.Equal(t, count, gotCount)
	require.Equal(t, last, gotLast)
}

// -- file operations ---------------------------------------------------

func TestFBOps(t *testing.T) {
	t.Run("new folder and rename", func(t *testing.T) {
		dir := t.TempDir()
		_, f := newTestBrowser(t, dir)
		filemodel.CreateFolder(f)
		require.True(t, filemodel.PathIsDir(filepath.Join(dir, "untitled")))
		e := filemodel.VisEntry(f, f.Active)
		require.NotNil(t, e)
		require.Equal(t, "untitled", e.Name)
		require.True(t, e.Sel)

		f.List.(*filelist.Filelist).Edit = nil
		f.List.(*filelist.Filelist).RenameRow = -1
		require.True(t, filemodel.Rename(f, f.Active, "renamed"))
		require.False(t, filemodel.PathExists(filepath.Join(dir, "untitled")))
		require.True(t, filemodel.PathIsDir(filepath.Join(dir, "renamed")))
		require.Equal(t, "renamed", filemodel.VisEntry(f, f.Active).Name)
	})

	t.Run("new folder collision", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(dir, "untitled"), 0o755))
		require.NoError(t, os.Mkdir(filepath.Join(dir, "untitled.001"), 0o755))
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
		require.True(t, ia >= 0)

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
		require.True(t, i >= 0)
		require.False(t, filemodel.Delete(f, i)) // arms
		require.True(t, filemodel.PathExists(filepath.Join(dir, "kill.txt")))
		require.True(t, filemodel.Delete(f, i))
		require.False(t, filemodel.PathExists(filepath.Join(dir, "kill.txt")))
		require.Equal(t, -1, visIndex(f, "kill.txt"))
	})

	t.Run("navigation and history", func(t *testing.T) {
		dir := t.TempDir()
		sub := filepath.Join(dir, "sub")
		require.NoError(t, os.Mkdir(sub, 0o755))
		_, f := newTestBrowser(t, dir)
		filemodel.Navigate(f, sub, true)
		require.Equal(t, sub+"/", f.Dir)
		require.Len(t, f.Back, 1)
		filemodel.GoBack(f)
		require.Equal(t, dir+"/", f.Dir)
		require.Len(t, f.Fwd, 1)
		filemodel.GoForward(f)
		require.Equal(t, sub+"/", f.Dir)
		filemodel.GoParent(f)
		require.Equal(t, dir+"/", f.Dir)
	})

	t.Run("execute", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a.txt"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "b.txt"), 1, time.Now())
		n, f := newTestBrowser(t, dir)
		w := n
		w.SetMultiple(true)
		filemodel.ClickSelect(f, 1, 0)
		filemodel.ClickSelect(f, 2, kit.Ctrl)
		filemodel.Submit(f)
		require.Equal(t, FBStateChosen, f.State)
		require.Equal(t, []string{filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")}, f.Result)
		require.Equal(t, f.Result[0], w.Path())
	})

	t.Run("execute missing file", func(t *testing.T) {
		dir := t.TempDir()
		_, f := newTestBrowser(t, dir)
		f.Fname.Text = "nope.txt"
		filemodel.Submit(f)
		require.Equal(t, FBStateBrowsing, f.State)
		require.Contains(t, f.Err, "File not found")
	})
}

// -- properties --------------------------------------------------------

func TestFBProperties(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), 1, time.Now())
	n, f := newTestBrowser(t, dir)

	w := n
	require.Equal(t, kit.FBModeOpen, w.Mode())
	w.SetMode(kit.FBModeSave)
	require.Equal(t, kit.FBModeSave, f.Mode)
	require.Equal(t, "Save", f.BExec.Text)

	w.SetMultiple(true)
	require.True(t, w.Multiple())
	w.SetShowHidden(true)
	require.True(t, filemodel.ShowHidden(f))
	require.True(t, w.ShowHidden())
	w.SetSort(FBSortTime)
	require.Equal(t, FBSortTime, f.Sort)
	w.SetInvert(true)
	require.True(t, f.Invert)

	require.Equal(t, f.Nvis, w.Count())
	width, height := w.DialogSize()
	require.Equal(t, fbDialogW*kit.RendererOf(n).Unit(), width)
	require.Equal(t, fbDialogH*kit.RendererOf(n).Unit(), height)

	t.Run("filters", func(t *testing.T) {
		w.SetFilters([]string{"Text\t.txt", "All\t*"})
		require.Len(t, f.Filters, 2)
		require.Equal(t, []string{"Text", "All"}, f.FilterDD.Items)
		w.SetFilter(0)
		require.Zero(t, w.Filter())
	})

	t.Run("file path property", func(t *testing.T) {
		w.SetDir(dir)
		p := filepath.Join(dir, "sub", "name.txt")
		require.NoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0o755))
		w.SetFile(p)
		require.Equal(t, filepath.Join(dir, "sub")+"/", f.Dir)
		require.Equal(t, "name.txt", f.Fname.Text)
		require.Equal(t, "name.txt", w.File())
	})

	t.Run("overwrite label", func(t *testing.T) {
		w.SetDir(dir)
		w.SetFile(filepath.Join(dir, "a.txt"))
		w.SetMode(kit.FBModeSave)
		require.Equal(t, "Overwrite", f.BExec.Text) // saving over a file wins
		w.SetFile(filepath.Join(dir, "new.txt"))
		w.SetButton("Pick")
		require.Equal(t, "Pick", f.BExec.Text) // the custom label otherwise
	})

	t.Run("getters", func(t *testing.T) {
		require.Equal(t, f.Dir, w.Dir())
		require.Equal(t, FBSortTime, w.Sort())
		require.True(t, w.Invert())
	})

	t.Run("state", func(t *testing.T) {
		w.SetState(FBStateChosen)
		require.Equal(t, FBStateChosen, f.State)
		w.SetState(FBStateCancelled)
		require.Equal(t, FBStateCancelled, f.State)
		w.SetState(FBStateBrowsing)
		require.Equal(t, FBStateBrowsing, f.State)
	})
}

func TestFBActiveFollowsEntryAcrossSort(t *testing.T) {
	setup := func(t *testing.T) (string, *filemodel.Browser) {
		dir := t.TempDir()
		for _, n := range []string{"a", "b", "c"} {
			writeFile(t, filepath.Join(dir, n), 1, time.Now())
		}
		_, f := newTestBrowser(t, dir)
		filemodel.ClickSelect(f, visIndex(f, "a"), 0)
		f.Invert = true
		filemodel.FilterSort(f)
		require.Equal(t, "a", filemodel.VisEntry(f, f.Active).Name)

		return dir, f
	}
	t.Run("delete", func(t *testing.T) {
		dir, f := setup(t)
		filemodel.ActDelete(f, 0)
		filemodel.ActDelete(f, 0)
		require.NoFileExists(t, filepath.Join(dir, "a"))
		require.FileExists(t, filepath.Join(dir, "b"))
		require.FileExists(t, filepath.Join(dir, "c"))
	})
	t.Run("rename", func(t *testing.T) {
		dir, f := setup(t)
		require.True(t, filemodel.Rename(f, f.Active, "z"))
		require.FileExists(t, filepath.Join(dir, "z"))
		require.NoFileExists(t, filepath.Join(dir, "a"))
	})
	t.Run("filtered out clears", func(t *testing.T) {
		_, f := setup(t)
		filemodel.SearchSet(f, "b")
		require.Equal(t, -1, f.Active)
	})
}
