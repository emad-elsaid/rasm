// SPDX-License-Identifier: GPL-3.0-or-later

package filemodel_test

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

func requireSelection(t *testing.T, f *filemodel.Browser, count, last int) {
	t.Helper()
	gotCount, gotLast := filemodel.CountSelected(f, false)
	require.Equal(t, count, gotCount)
	require.Equal(t, last, gotLast)
}

func TestFileIconName(t *testing.T) {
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

func TestEntryDetails(t *testing.T) {
	now := time.Date(2026, 12, 7, 14, 5, 0, 0, time.Local)
	f := &filemodel.Browser{Today: now, Yesterday: now.Add(-24 * time.Hour)}

	e := &filemodel.FBEntry{Name: "a.txt", Kind: filemodel.FBKindFile, Size: 1536, Mtime: now}
	filemodel.EntryDetails(f, e)
	require.True(t, e.HasDetails)
	require.Equal(t, "Today 14:05", e.Date)
	require.Equal(t, "2 KB", e.SizeStr) // BLI_str_format_byte_unit(base_10)
	require.NotZero(t, e.Icon)

	y := &filemodel.FBEntry{Name: "b.bin", Kind: filemodel.FBKindFile, Mtime: now.Add(-24 * time.Hour)}
	filemodel.EntryDetails(f, y)
	require.Equal(t, "Yesterday 14:05", y.Date)

	old := &filemodel.FBEntry{
		Name: "c.bin", Kind: filemodel.FBKindFile,
		Mtime: time.Date(2020, 1, 2, 3, 4, 0, 0, time.Local),
	}
	filemodel.EntryDetails(f, old)
	require.Equal(t, "02 Jan 2020 03:04", old.Date)

	p := &filemodel.FBEntry{Name: "..", Kind: filemodel.FBKindParent}
	filemodel.EntryDetails(f, p)
	require.Empty(t, p.Date)
	require.Empty(t, p.SizeStr)
	require.NotZero(t, p.Icon)
}

func TestReadDir(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "d"), 0o755))
	require.NoError(t, os.Symlink(filepath.Join(dir, "d"), filepath.Join(dir, "lnk")))
	require.NoError(t, os.Symlink(filepath.Join(dir, "nope"), filepath.Join(dir, "dead")))
	f := newBareBrowser(dir)

	byName := map[string]filemodel.FBEntry{}
	for _, e := range f.All {
		byName[e.Name] = e
	}
	require.Equal(t, filemodel.FBKindDir, byName["lnk"].Kind)
	require.True(t, byName["lnk"].Link)
	require.Equal(t, filemodel.FBKindFile, byName["dead"].Kind)
	require.True(t, byName["dead"].Link)
}

func TestFilterSort(t *testing.T) {
	t.Run("FBListingSort", func(t *testing.T) {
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
			f.Sort = filemodel.FBSortTime
			filemodel.FilterSort(f)
			require.Equal(t, []string{"..", "Zdir", "a10.txt", "a2.txt", "b.txt"}, visibleNames(f))
			f.Sort = filemodel.FBSortAlpha
		})

		t.Run("size", func(t *testing.T) {
			f.Sort = filemodel.FBSortSize
			filemodel.FilterSort(f)
			require.Equal(t, []string{"..", "Zdir", "a10.txt", "a2.txt", "b.txt"}, visibleNames(f))
			f.Sort = filemodel.FBSortAlpha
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
			g.Sort = filemodel.FBSortTime
			filemodel.FilterSort(g)
			// time_t has whole seconds: ties fall through to the name
			require.Equal(t, []string{"..", "alpha", "beta", "gamma"}, visibleNames(g))
		})
	})

	t.Run("FBActiveFollowsEntryAcrossSort", func(t *testing.T) {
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
	})
}

func TestGlobMatch(t *testing.T) {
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

func TestClickSelect(t *testing.T) {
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
