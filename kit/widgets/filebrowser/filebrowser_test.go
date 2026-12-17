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
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

// -- helpers -----------------------------------------------------------

// newBareBrowser builds just enough state for the pure listing/model tests.
func newBareBrowser(dir string) *fileBrowser {
	f := &fileBrowser{dir: dir, active: -1, anchor: -1}
	f.fname = text.NewText().BaseWidget()
	f.bExec = controls.NewButton().BaseWidget()
	f.bExec.Text = "Open"
	f.list = kit.InitBase(&Filelist{state: f, RenameRow: -1})
	f.list.Widget.(*Filelist).state = f
	fbReadDir(f)
	fbFilterSort(f)

	return f
}

// newTestBrowser uses the public constructor, so parts and properties are wired.
func newTestBrowser(t *testing.T, dir string) (*kit.Node, *fileBrowser) {
	t.Helper()
	n := NewFilebrowser().BaseWidget()
	require.NotNil(t, n)
	f := fileBrowserOf(n)
	f.bookmarksPath = filepath.Join(t.TempDir(), "bookmarks.txt")
	fbNavigate(f, dir, false)

	return n, f
}

func writeFile(t *testing.T, path string, size int, mtime time.Time) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, make([]byte, size), 0o644))
	require.NoError(t, os.Chtimes(path, mtime, mtime))
}

func visIndex(f *fileBrowser, name string) int {
	for i := range f.nvis {
		if fbVisEntry(f, i).Name == name {
			return i
		}
	}

	return -1
}

func visibleNames(f *fileBrowser) []string {
	names := make([]string, f.nvis)
	for i := range f.nvis {
		names[i] = fbVisEntry(f, i).Name
	}

	return names
}

// -- paths -------------------------------------------------------------

func TestFBPathHelpers(t *testing.T) {
	t.Run("join", func(t *testing.T) {
		require.Equal(t, "/a/b", fbPathJoin("/a", "b"))
		require.Equal(t, "/a/b", fbPathJoin("/a/", "b"))
		require.Equal(t, "b", fbPathJoin("", "b"))
	})
	t.Run("slash ensure and strip", func(t *testing.T) {
		require.Equal(t, "/a/", fbPathSlashEnsure("/a"))
		require.Equal(t, "/a/", fbPathSlashEnsure("/a/"))
		require.Equal(t, "/", fbPathSlashEnsure("/"))
		require.Equal(t, "/a/b", fbPathStripSlash("/a/b/"))
		require.Equal(t, "/", fbPathStripSlash("/"))
	})
	t.Run("parent", func(t *testing.T) {
		cases := [][2]string{
			{"/a/b", "/a/"}, {"/a/b/", "/a/"}, {"/a", "/"}, {"/a/", "/"},
		}
		for _, c := range cases {
			got, ok := fbPathParent(c[0])
			require.True(t, ok, c[0])
			require.Equal(t, c[1], got, c[0])
		}
		_, ok := fbPathParent("/")
		require.False(t, ok)
	})
	t.Run("basename", func(t *testing.T) {
		require.Equal(t, "b", fbPathBasename("/a/b/"))
		require.Equal(t, "a", fbPathBasename("/a"))
		require.Equal(t, "", fbPathBasename("/"))
	})
	t.Run("normalize", func(t *testing.T) {
		require.Equal(t, "/a/c/d", fbPathNormalize("/a/b/../c/./d//"))
		require.Equal(t, "/", fbPathNormalize("/a/../.."))
		require.Equal(t, "/x", fbPathNormalize("/x/."))
	})
	t.Run("home", func(t *testing.T) {
		t.Setenv("HOME", "/home/tester")
		require.Equal(t, "/home/tester/docs", fbPathNormalize("~/docs"))
		require.Equal(t, "/home/tester", fbPathNormalize("~"))
	})
	t.Run("resolve", func(t *testing.T) {
		require.Equal(t, "/a/b/d", fbPathResolve("/a/b", "c/../d"))
		require.Equal(t, "/y", fbPathResolve("/a/b", "/x/../y"))
		require.Equal(t, "/a/b", fbPathResolve("/a/b", ""))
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
		require.Equal(t, c.want, fbFileIconName(c.name), c.name)
	}
}

func TestFBEntryDetailsFormat(t *testing.T) {
	now := time.Date(2026, 12, 7, 14, 5, 0, 0, time.Local)
	f := &fileBrowser{today: now, yesterday: now.Add(-24 * time.Hour)}

	e := &FBEntry{Name: "a.txt", Kind: FBKindFile, Size: 1536, Mtime: now}
	fbEntryDetails(f, e)
	require.True(t, e.HasDetails)
	require.Equal(t, "Today 14:05", e.Date)
	require.Equal(t, "2 KB", e.SizeStr) // BLI_str_format_byte_unit(base_10)
	require.NotZero(t, e.Icon)

	y := &FBEntry{Name: "b.bin", Kind: FBKindFile, Mtime: now.Add(-24 * time.Hour)}
	fbEntryDetails(f, y)
	require.Equal(t, "Yesterday 14:05", y.Date)

	old := &FBEntry{
		Name: "c.bin", Kind: FBKindFile,
		Mtime: time.Date(2020, 1, 2, 3, 4, 0, 0, time.Local),
	}
	fbEntryDetails(f, old)
	require.Equal(t, "02 Jan 2020 03:04", old.Date)

	p := &FBEntry{Name: "..", Kind: FBKindParent}
	fbEntryDetails(f, p)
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
	require.Empty(t, f.err)
	require.Equal(t, 1+4+1, len(f.all)) // "..", Zdir, three files, hidden
	require.Equal(t, []string{"..", "Zdir", "a2.txt", "a10.txt", "b.txt"}, visibleNames(f))

	t.Run("hidden", func(t *testing.T) {
		f.bHidden = controls.NewToggle().BaseWidget()
		f.bHidden.Value = 1
		fbFilterSort(f)
		require.Equal(t, []string{"..", "Zdir", ".hidden", "a2.txt", "a10.txt", "b.txt"},
			visibleNames(f))
		f.bHidden = nil
		fbFilterSort(f)
	})

	t.Run("time", func(t *testing.T) {
		f.sort = FBSortTime
		fbFilterSort(f)
		require.Equal(t, []string{"..", "Zdir", "a10.txt", "a2.txt", "b.txt"}, visibleNames(f))
		f.sort = FBSortAlpha
	})

	t.Run("size", func(t *testing.T) {
		f.sort = FBSortSize
		fbFilterSort(f)
		require.Equal(t, []string{"..", "Zdir", "a10.txt", "a2.txt", "b.txt"}, visibleNames(f))
		f.sort = FBSortAlpha
	})

	t.Run("invert", func(t *testing.T) {
		f.invert = true
		fbFilterSort(f)
		require.Equal(t, []string{"..", "Zdir", "b.txt", "a10.txt", "a2.txt"}, visibleNames(f))
		f.invert = false
		fbFilterSort(f)
	})

	t.Run("search", func(t *testing.T) {
		f.search = "a"
		fbFilterSort(f)
		require.Equal(t, []string{"..", "a2.txt", "a10.txt"}, visibleNames(f))
		f.search = ""
		fbFilterSort(f)
	})

	t.Run("directory mode", func(t *testing.T) {
		f.mode = kit.FBModeDirectory
		fbFilterSort(f)
		require.Equal(t, []string{"..", "Zdir"}, visibleNames(f))
		f.mode = kit.FBModeOpen
		fbFilterSort(f)
	})

	t.Run("same second mtime tie", func(t *testing.T) {
		d := t.TempDir()
		sec := time.Unix(1765000000, 0)
		writeFile(t, filepath.Join(d, "alpha"), 1, sec.Add(300*time.Millisecond))
		writeFile(t, filepath.Join(d, "beta"), 1, sec.Add(100*time.Millisecond))
		writeFile(t, filepath.Join(d, "gamma"), 1, sec.Add(200*time.Millisecond))
		g := newBareBrowser(d)
		g.sort = FBSortTime
		fbFilterSort(g)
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
			require.Equal(t, c.want, fbGlobMatch(c.pat, c.s), c.pat+" vs "+c.s)
		}
	})

	t.Run("parse", func(t *testing.T) {
		flt := fbParseFilter("Label\t.py *.txt")
		require.Equal(t, "Label", flt.Label)
		require.Equal(t, []string{"*.py", "*.txt"}, flt.Pats)

		flt = fbParseFilter(".py")
		require.Equal(t, ".py", flt.Label)
		require.Equal(t, []string{"*.py"}, flt.Pats)

		flt = fbParseFilter("a b,c;d")
		require.Equal(t, "a b,c;d", flt.Label)
		require.Equal(t, []string{"a", "b", "c", "d"}, flt.Pats)

		flt = fbParseFilter("")
		require.Empty(t, flt.Label)
		require.Empty(t, flt.Pats)

		flt = fbParseFilter("  ;,a")
		require.Equal(t, []string{"a"}, flt.Pats)
	})

	t.Run("fixed buffers", func(t *testing.T) {
		f := &fileBrowser{}
		fbSearchSet(f, strings.Repeat("x", 400))
		require.Len(t, f.search, fbSearchMax)
		// "*search*" into char[300]: the closing '*' is the truncated byte
		require.Equal(t, "*"+strings.Repeat("x", fbGlobMax-1),
			fbSearchPattern(strings.Repeat("x", 400)))
		require.Len(t, fbRenameName(strings.Repeat("y", 2000)), fbRenameMax)
	})

	t.Run("filter selection", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a.txt"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "b.py"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "c.bin"), 1, time.Now())
		f := newBareBrowser(dir)
		f.filterDD = menus.NewDropdown().BaseWidget()
		fbFiltersSet(f, []string{"Scripts\t.py", "Text\t.txt .md"})
		require.Equal(t, []string{"Scripts", "Text"}, f.filterDD.Items.V)

		f.filterDD.Value = 1
		fbFilterSort(f)
		require.Equal(t, []string{"..", "a.txt"}, visibleNames(f))

		f.filterDD.Value = 0
		fbFilterSort(f)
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

	f := &fileBrowser{}
	fbPlaceAdd(f, FBCatBookmarks, beta, "", "BOOKMARKS", false)
	fbPlaceAdd(f, FBCatBookmarks, alpha, "", "BOOKMARKS", false)
	fbPlaceAdd(f, FBCatBookmarks, beta, "", "BOOKMARKS", false) // no duplicate
	require.Len(t, f.places[FBCatBookmarks], 2)
	require.Equal(t, "beta", f.places[FBCatBookmarks][0].Label)

	t.Run("sorted", func(t *testing.T) {
		g := &fileBrowser{}
		fbPlaceAdd(g, FBCatVolumes, "/z", "", "DISK_DRIVE", true)
		fbPlaceAdd(g, FBCatVolumes, "/a", "", "DISK_DRIVE", true)
		fbPlaceAdd(g, FBCatVolumes, "/m", "", "DISK_DRIVE", true)
		require.Equal(t, []string{"/a/", "/m/", "/z/"}, []string{
			g.places[FBCatVolumes][0].Path, g.places[FBCatVolumes][1].Path,
			g.places[FBCatVolumes][2].Path,
		})
	})

	t.Run("recent", func(t *testing.T) {
		g := &fileBrowser{}
		fbAddRecent(g, alpha)
		fbAddRecent(g, beta)
		require.Equal(t, []string{beta, alpha}, []string{
			g.places[FBCatRecent][0].Path, g.places[FBCatRecent][1].Path,
		})
		fbAddRecent(g, alpha) // moves to the front
		require.Equal(t, alpha, g.places[FBCatRecent][0].Path)
	})

	t.Run("write and read", func(t *testing.T) {
		g := &fileBrowser{bookmarksPath: filepath.Join(dir, "cfg", "bookmarks.txt")}
		fbPlaceAdd(g, FBCatBookmarks, alpha, "", "BOOKMARKS", false)
		fbAddRecent(g, beta)
		require.NoError(t, fbWriteBookmarks(g))

		data, err := os.ReadFile(g.bookmarksPath)
		require.NoError(t, err)
		text := string(data)
		require.True(t, strings.HasPrefix(text, "[Bookmarks]\n"))
		require.Contains(t, text, alpha)
		require.Contains(t, text, beta)

		h := &fileBrowser{bookmarksPath: g.bookmarksPath}
		require.NoError(t, fbReadBookmarks(h))
		require.Equal(t, alpha+"/", h.places[FBCatBookmarks][0].Path)
		require.Equal(t, beta+"/", h.places[FBCatRecent][0].Path)
	})

	t.Run("read skips labels and gone paths", func(t *testing.T) {
		path := filepath.Join(dir, "bookmarks.txt")
		content := "[Bookmarks]\n!#!My label\n" + filepath.Join(dir, "gone") + "\n" + alpha + "\n"
		require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
		g := &fileBrowser{bookmarksPath: path}
		require.NoError(t, fbReadBookmarks(g))
		require.Len(t, g.places[FBCatBookmarks], 1)
		require.Equal(t, alpha+"/", g.places[FBCatBookmarks][0].Path)
	})

	t.Run("default paths", func(t *testing.T) {
		t.Setenv("BUI_BOOKMARKS", "/tmp/custom.txt")
		require.Equal(t, "/tmp/custom.txt", fbDefaultBookmarksPath())
		t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")
		require.Equal(t, "/tmp/xdg/bui/bookmarks.txt", fbOSBookmarksPath())
	})
}

// -- selection ---------------------------------------------------------

func TestFBSelection(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a", "b", "c", "d"} {
		writeFile(t, filepath.Join(dir, name), 1, time.Now())
	}
	f := newBareBrowser(dir)
	f.multiple = true
	// index 0 is "..", then a, b, c, d
	require.Equal(t, []string{"..", "a", "b", "c", "d"}, visibleNames(f))

	fbClickSelect(f, 1, 0)
	require.True(t, fbVisEntry(f, 1).Sel)
	require.False(t, fbVisEntry(f, 2).Sel)
	require.Equal(t, 1, f.active)
	require.Equal(t, 1, f.anchor)
	require.Equal(t, "a", f.fname.Text)

	fbClickSelect(f, 2, kit.Ctrl)
	require.True(t, fbVisEntry(f, 1).Sel)
	require.True(t, fbVisEntry(f, 2).Sel)
	require.Equal(t, 2, f.active)

	fbClickSelect(f, 3, kit.Shift)
	requireSelection(t, f, 2, 3) // Shift without Ctrl clears, then 2..3
	require.False(t, fbVisEntry(f, 1).Sel)

	// a plain click clears the multi selection
	fbClickSelect(f, 3, 0)
	requireSelection(t, f, 1, 3)
	require.True(t, fbVisEntry(f, 3).Sel)

	// Shift from the anchor fills a range and the parent never selects
	f.anchor = 1
	fbSelectNone(f)
	fbClickSelect(f, 3, kit.Shift)
	requireSelection(t, f, 3, 3) // 1..3
	require.False(t, fbVisEntry(f, 0).Sel)

	// select all / none only touches files
	fbSelectAll(f, true)
	requireSelection(t, f, 4, 4)
	require.False(t, fbVisEntry(f, 0).Sel)
	fbSelectAll(f, false)
	requireSelection(t, f, 0, -1)

	// a non-multiple click never toggles
	f.multiple = false
	fbClickSelect(f, 1, kit.Ctrl)
	require.True(t, fbVisEntry(f, 1).Sel)
	requireSelection(t, f, 1, 1)

	t.Run("walk", func(t *testing.T) {
		f.multiple = true
		f.active, f.anchor = -1, -1
		fbSelectNone(f)
		fbWalk(f, 2, kit.Shift)
		require.Equal(t, 2, f.active)
		requireSelection(t, f, 2, 2) // 1..2
		fbWalk(f, 2, 0)
		requireSelection(t, f, 1, f.active)
	})

	t.Run("stale anchor after filtering", func(t *testing.T) {
		f.multiple = true
		f.anchor = 99
		fbFilterSort(f)
		require.LessOrEqual(t, f.anchor, f.nvis-1)
		fbClickSelect(f, 1, kit.Shift) // must not index past the list
		require.Equal(t, 1, f.active)
	})

	t.Run("search shrinks under the anchor, then shift-extend", func(t *testing.T) {
		sdir := t.TempDir()
		for _, name := range []string{"b1", "b2", "b3", "c"} {
			writeFile(t, filepath.Join(sdir, name), 1, time.Now())
		}
		g := newBareBrowser(sdir)
		g.multiple = true
		last := visIndex(g, "c")
		fbClickSelect(g, last, 0) // the anchor points at the last entry
		require.Equal(t, last, g.anchor)

		fbSearchSet(g, "b") // ".." and the three b files remain
		require.Equal(t, []string{"..", "b1", "b2", "b3"}, visibleNames(g))
		require.Equal(t, -1, g.anchor) // its entry is gone; a clamped row would be another entry

		fbClickSelect(g, 1, kit.Shift) // no anchor: a plain select
		require.Equal(t, 1, g.active)
		requireSelection(t, g, 1, 1)
	})
}

func requireSelection(t *testing.T, f *fileBrowser, count, last int) {
	t.Helper()
	gotCount, gotLast := fbCountSelected(f, false)
	require.Equal(t, count, gotCount)
	require.Equal(t, last, gotLast)
}

// -- file operations ---------------------------------------------------

func TestFBOps(t *testing.T) {
	t.Run("new folder and rename", func(t *testing.T) {
		dir := t.TempDir()
		_, f := newTestBrowser(t, dir)
		fbNewFolder(f)
		require.True(t, fbPathIsDir(filepath.Join(dir, "untitled")))
		e := fbVisEntry(f, f.active)
		require.NotNil(t, e)
		require.Equal(t, "untitled", e.Name)
		require.True(t, e.Sel)

		f.list.Edit = nil
		f.list.Widget.(*Filelist).RenameRow = -1
		require.True(t, fbRename(f, f.active, "renamed"))
		require.False(t, fbPathExists(filepath.Join(dir, "untitled")))
		require.True(t, fbPathIsDir(filepath.Join(dir, "renamed")))
		require.Equal(t, "renamed", fbVisEntry(f, f.active).Name)
	})

	t.Run("new folder collision", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(dir, "untitled"), 0o755))
		require.NoError(t, os.Mkdir(filepath.Join(dir, "untitled.001"), 0o755))
		_, f := newTestBrowser(t, dir)
		fbNewFolder(f)
		require.True(t, fbPathIsDir(filepath.Join(dir, "untitled.002")))
	})

	t.Run("rename refusals", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "b"), 1, time.Now())
		_, f := newTestBrowser(t, dir)
		ia := visIndex(f, "a")
		require.True(t, ia >= 0)

		require.False(t, fbRename(f, ia, "b")) // exists
		require.Contains(t, f.err, "Could not rename")
		require.False(t, fbRename(f, ia, "x/y")) // separator
		require.False(t, fbRename(f, ia, "a"))   // unchanged
		require.True(t, fbRename(f, ia, "c"))
		require.True(t, fbPathExists(filepath.Join(dir, "c")))
	})

	t.Run("delete", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "kill.txt"), 1, time.Now())
		_, f := newTestBrowser(t, dir)
		require.False(t, fbDelete(f, 0)) // ".."
		i := visIndex(f, "kill.txt")
		require.True(t, i >= 0)
		require.False(t, fbDelete(f, i)) // arms
		require.True(t, fbPathExists(filepath.Join(dir, "kill.txt")))
		require.True(t, fbDelete(f, i))
		require.False(t, fbPathExists(filepath.Join(dir, "kill.txt")))
		require.Equal(t, -1, visIndex(f, "kill.txt"))
	})

	t.Run("navigation and history", func(t *testing.T) {
		dir := t.TempDir()
		sub := filepath.Join(dir, "sub")
		require.NoError(t, os.Mkdir(sub, 0o755))
		_, f := newTestBrowser(t, dir)
		fbNavigate(f, sub, true)
		require.Equal(t, sub+"/", f.dir)
		require.Len(t, f.back, 1)
		fbGoBack(f)
		require.Equal(t, dir+"/", f.dir)
		require.Len(t, f.fwd, 1)
		fbGoForward(f)
		require.Equal(t, sub+"/", f.dir)
		fbGoParent(f)
		require.Equal(t, dir+"/", f.dir)
	})

	t.Run("execute", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a.txt"), 1, time.Now())
		writeFile(t, filepath.Join(dir, "b.txt"), 1, time.Now())
		n, f := newTestBrowser(t, dir)
		kit.SetPropNum(n, "multiple", 1)
		fbClickSelect(f, 1, 0)
		fbClickSelect(f, 2, kit.Ctrl)
		fbSubmit(f)
		require.Equal(t, FBStateChosen, f.state)
		require.Equal(t, []string{filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")}, f.result)
		require.Equal(t, f.result[0], func() string {
			v, _ := fbGetStr(n, "path")

			return v
		}())
	})

	t.Run("execute missing file", func(t *testing.T) {
		dir := t.TempDir()
		_, f := newTestBrowser(t, dir)
		f.fname.Text = "nope.txt"
		fbSubmit(f)
		require.Equal(t, FBStateBrowsing, f.state)
		require.Contains(t, f.err, "File not found")
	})
}

// -- properties --------------------------------------------------------

func TestFBProperties(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), 1, time.Now())
	n, f := newTestBrowser(t, dir)

	require.Equal(t, float64(kit.FBModeOpen), kit.GetPropNum(n, "mode"))
	kit.SetPropNum(n, "mode", float64(kit.FBModeSave))
	require.Equal(t, kit.FBModeSave, f.mode)
	require.Equal(t, "Save", f.bExec.Text)

	kit.SetPropNum(n, "multiple", 1)
	require.Equal(t, 1.0, kit.GetPropNum(n, "multiple"))
	kit.SetPropNum(n, "hidden", 1)
	require.True(t, fbShowHidden(f))
	require.Equal(t, 1.0, kit.GetPropNum(n, "show_hidden"))
	kit.SetPropNum(n, "sort", float64(FBSortTime))
	require.Equal(t, FBSortTime, f.sort)
	kit.SetPropNum(n, "invert", 1)
	require.True(t, f.invert)

	require.Equal(t, float64(f.nvis), kit.GetPropNum(n, "count"))
	require.Equal(t, float64(fbDialogW*kit.RendererOf(n).Unit()), kit.GetPropNum(n, "dialog_width"))

	t.Run("filters", func(t *testing.T) {
		kit.SetPropStrs(n, "filters", []string{"Text\t.txt", "All\t*"})
		require.Len(t, f.filters, 2)
		require.Equal(t, []string{"Text", "All"}, f.filterDD.Items.V)
		kit.SetPropNum(n, "filter", 0)
		require.Equal(t, 0.0, kit.GetPropNum(n, "filter"))
	})

	t.Run("file path property", func(t *testing.T) {
		kit.SetPropStr(n, "dir", dir)
		p := filepath.Join(dir, "sub", "name.txt")
		require.NoError(t, os.Mkdir(filepath.Join(dir, "sub"), 0o755))
		kit.SetPropStr(n, "file", p)
		require.Equal(t, filepath.Join(dir, "sub")+"/", f.dir)
		require.Equal(t, "name.txt", f.fname.Text)
		got, ok := kit.GetPropStr(n, "file")
		require.True(t, ok)
		require.Equal(t, "name.txt", got)
	})

	t.Run("overwrite label", func(t *testing.T) {
		kit.SetPropStr(n, "dir", dir)
		kit.SetPropStr(n, "file", filepath.Join(dir, "a.txt"))
		kit.SetPropNum(n, "mode", float64(kit.FBModeSave))
		require.Equal(t, "Overwrite", f.bExec.Text) // saving over a file wins
		kit.SetPropStr(n, "file", filepath.Join(dir, "new.txt"))
		kit.SetPropStr(n, "button", "Pick")
		require.Equal(t, "Pick", f.bExec.Text) // the custom label otherwise
	})

	t.Run("getters", func(t *testing.T) {
		got, ok := kit.GetPropStr(n, "dir")
		require.True(t, ok)
		require.Equal(t, f.dir, got)
		_, ok = kit.GetPropStr(n, "nope")
		require.False(t, ok)
		require.Zero(t, kit.GetPropNum(n, "nope"))
	})

	t.Run("state", func(t *testing.T) {
		kit.SetPropNum(n, "state", 1)
		require.Equal(t, FBStateChosen, f.state)
		kit.SetPropNum(n, "state", -1)
		require.Equal(t, FBStateCancelled, f.state)
		kit.SetPropNum(n, "state", 0)
		require.Equal(t, FBStateBrowsing, f.state)
	})
}

func TestFBActiveFollowsEntryAcrossSort(t *testing.T) {
	setup := func(t *testing.T) (string, *fileBrowser) {
		dir := t.TempDir()
		for _, n := range []string{"a", "b", "c"} {
			writeFile(t, filepath.Join(dir, n), 1, time.Now())
		}
		_, f := newTestBrowser(t, dir)
		fbClickSelect(f, visIndex(f, "a"), 0)
		f.invert = true
		fbFilterSort(f)
		require.Equal(t, "a", fbVisEntry(f, f.active).Name)

		return dir, f
	}
	t.Run("delete", func(t *testing.T) {
		dir, f := setup(t)
		fbActDelete(f, 0)
		fbActDelete(f, 0)
		require.NoFileExists(t, filepath.Join(dir, "a"))
		require.FileExists(t, filepath.Join(dir, "b"))
		require.FileExists(t, filepath.Join(dir, "c"))
	})
	t.Run("rename", func(t *testing.T) {
		dir, f := setup(t)
		require.True(t, fbRename(f, f.active, "z"))
		require.FileExists(t, filepath.Join(dir, "z"))
		require.NoFileExists(t, filepath.Join(dir, "a"))
	})
	t.Run("filtered out clears", func(t *testing.T) {
		_, f := setup(t)
		fbSearchSet(f, "b")
		require.Equal(t, -1, f.active)
	})
}
