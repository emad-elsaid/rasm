// Tests for the installed-font index and the family lookup.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

// useFontDirs points the font folders at dirs (BUI_FONT_DIR and the scan
// list both), and restores the real folders afterwards.
func useFontDirs(t *testing.T, dirs ...string) {
	t.Helper()
	old := testFontDirs
	testFontDirs = dirs
	if len(dirs) > 0 {
		t.Setenv("BUI_FONT_DIR", dirs[0])
	}
	resetFontIndex()
	flushFontCaches()
	t.Cleanup(func() {
		testFontDirs = old
		resetFontIndex()
		flushFontCaches()
	})
}

func writeFont(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, data, 0o644))
	return path
}

// fontTableOffset is the file offset of the first face's table `tag`.
func fontTableOffset(t *testing.T, data []byte, tag string) int {
	t.Helper()
	nt := int(be16(data[4:]))
	for k := 0; k < nt; k++ {
		rec := data[12+k*16:]
		if string(rec[:4]) == tag {
			return int(be32(rec[8:]))
		}
	}
	t.Fatalf("no %s table", tag)
	return 0
}

func patchWeight(t *testing.T, data []byte, weight uint16) {
	t.Helper()
	binary.BigEndian.PutUint16(data[fontTableOffset(t, data, "OS/2")+4:], weight)
}

func patchItalic(t *testing.T, data []byte) {
	t.Helper()
	off := fontTableOffset(t, data, "OS/2")
	binary.BigEndian.PutUint16(data[off+62:], binary.BigEndian.Uint16(data[off+62:])|1)
}

// renamedFont is the embedded face with its family names (IDs 1 and 16)
// rewritten in place; `to` must be no longer than `from`.
func renamedFont(t *testing.T, from, to string) []byte {
	t.Helper()
	data := append([]byte(nil), mustFontBytes(t)...)
	off := fontTableOffset(t, data, "name")
	name := data[off:]
	count := int(be16(name[2:]))
	strings := int(be16(name[4:]))
	patched := 0
	for r := 0; r < count; r++ {
		rec := name[6+r*12:]
		plat := be16(rec)
		id := be16(rec[6:])
		length := int(be16(rec[8:]))
		soff := int(be16(rec[10:]))
		if (id != 1 && id != 16) || strings+soff+length > len(name) {
			continue
		}
		s := name[strings+soff : strings+soff+length]
		switch plat {
		case 1: // single-byte
			if string(s) == from && len(to) == len(s) {
				copy(s, to)
				patched++
			}
		case 0, 3: // UTF-16BE
			if len(s) != 2*len(to) {
				continue
			}
			cur := make([]byte, 0, len(to))
			for i := 0; i+1 < len(s); i += 2 {
				cur = append(cur, byte(be16(s[i:])))
			}
			if string(cur) != from {
				continue
			}
			for i := 0; i < len(to); i++ {
				s[2*i] = 0
				s[2*i+1] = to[i]
			}
			patched++
		}
	}
	require.Greater(t, patched, 0, "family %q patched", from)
	return data
}

func TestTextFontDir(t *testing.T) {
	old := testFontDirs
	testFontDirs = nil
	t.Cleanup(func() { testFontDirs = old })
	t.Setenv("BUI_FONT_DIR", "/tmp/bui-fonts")
	t.Setenv("HOME", "/home/someone")

	dirs := fontDirs()
	require.Equal(t, "/tmp/bui-fonts", dirs[0], "BUI_FONT_DIR comes first")
	require.LessOrEqual(t, len(dirs), maxFontDirs)

	dir, ok := TextFontDir(0)
	require.True(t, ok)
	require.Equal(t, "/tmp/bui-fonts", dir)
	_, ok = TextFontDir(-1)
	require.False(t, ok)
	_, ok = TextFontDir(len(dirs))
	require.False(t, ok)

	if runtime.GOOS == "linux" {
		require.Equal(t, "/usr/share/fonts/truetype/dejavu", dirs[1])
		require.Equal(t, "/home/someone/.local/share/fonts", dirs[len(dirs)-2])
		require.Equal(t, "/home/someone/.fonts", dirs[len(dirs)-1])
		// BUI_FONT_DIR, the 14 system folders and the 2 of the user's
		require.Len(t, dirs, 17)
	}
}

func TestFontFileName(t *testing.T) {
	for _, tt := range []struct {
		name string
		want bool
	}{
		{"a.ttf", true}, {"a.TTF", true}, {"a.otf", true}, {"a.Ttc", true},
		{"Noto Sans.ttf", true}, {"a.woff", false}, {"a.woff2", false},
		{"ttf", false}, {"a.ttf.bak", false}, {"a. ", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, fontFileName(tt.name))
		})
	}
}

func TestSameName(t *testing.T) {
	require.True(t, sameName("Inter", "inter"))
	require.True(t, sameName("Noto Sans CJK JP", "noto sans cjk jp"))
	require.False(t, sameName("Inter", "Inter "))
	require.False(t, sameName("Inter", "Intera"))
	// only ASCII folds: these differ by more than case
	require.False(t, sameName("Ünï", "ünï"))
}

func TestNameUTF8(t *testing.T) {
	// UTF-16BE "Hi"
	require.Equal(t, "Hi", nameUTF8([]byte{0, 'H', 0, 'i'}, true, 64))
	// Mac single-byte, non-ASCII dropped
	require.Equal(t, "Hi", nameUTF8([]byte{'H', 0x80, 'i'}, false, 64))
	// a lone surrogate is dropped (name_utf8 skips each surrogate unit)
	require.Equal(t, "A", nameUTF8([]byte{0xD8, 0x3D, 0, 'A'}, true, 64))
	// capped well below 64 bytes
	require.LessOrEqual(t, len(nameUTF8(make([]byte, 200), false, 64)), 64)
}

func TestFontIndexScan(t *testing.T) {
	dir := t.TempDir()
	data := mustFontBytes(t)
	writeFont(t, dir, "inter.ttf", data)
	writeFont(t, dir, "inter-copy.otf", data)
	writeFont(t, dir, "readme.txt", []byte("not a font"))
	useFontDirs(t, dir)

	require.False(t, FontIndexReady())
	path, index, have, ok := fontNamed("Inter", 0)
	require.True(t, ok, "the scan indexes the family name from the name table")
	require.True(t, FontIndexReady())
	// os.ReadDir is sorted: the .otf copy is read first
	require.Equal(t, filepath.Join(dir, "inter-copy.otf"), path)
	require.Equal(t, 0, index)
	require.Equal(t, 0, have)
	require.True(t, fontFileName(filepath.Base(path)), "the .otf extension was scanned")

	// both files are indexed (one family record each)
	idx := indexReady()
	n := 0
	for _, e := range idx.named {
		if sameName(e.family, "Inter") {
			n++
		}
	}
	require.Equal(t, 2, n)

	_, _, _, ok = fontNamed("No Such Family", 0)
	require.False(t, ok)
}

func TestFontNamedStyle(t *testing.T) {
	dir := t.TempDir()
	regular := mustFontBytes(t)
	bold := append([]byte(nil), regular...)
	patchWeight(t, bold, 700)
	italic := append([]byte(nil), regular...)
	patchItalic(t, italic)
	writeFont(t, dir, "inter.ttf", regular)
	writeFont(t, dir, "inter-bold.ttf", bold)
	writeFont(t, dir, "inter-italic.ttf", italic)
	useFontDirs(t, dir)

	path, _, have, ok := fontNamed("Inter", 0)
	require.True(t, ok)
	require.Equal(t, filepath.Join(dir, "inter.ttf"), path)
	require.Zero(t, have)

	path, _, have, ok = fontNamed("Inter", FontBold)
	require.True(t, ok)
	require.Equal(t, filepath.Join(dir, "inter-bold.ttf"), path)
	require.Equal(t, FontBold, have)

	path, _, have, ok = fontNamed("Inter", FontItalic)
	require.True(t, ok)
	require.Equal(t, filepath.Join(dir, "inter-italic.ttf"), path)
	require.Equal(t, FontItalic, have)

	// nearest style: bold weighs 2, italic 1, so bold+italic takes the bold face
	path, _, have, ok = fontNamed("Inter", FontBold|FontItalic)
	require.True(t, ok)
	require.Equal(t, filepath.Join(dir, "inter-bold.ttf"), path)
	require.Equal(t, FontBold, have)
}

func TestResolveFontsSystemFamily(t *testing.T) {
	dir := t.TempDir()
	writeFont(t, dir, "synth.ttf", renamedFont(t, "Inter", "Synth"))
	useFontDirs(t, dir)

	list := resolveFonts("Synth", 0)
	require.Len(t, list, 1)
	require.Nil(t, list[0].reg, "a system face, not a registered one")
	require.Equal(t, filepath.Join(dir, "synth.ttf"), list[0].path)

	s := openSlot("Synth", 0, 16)
	require.NotNil(t, s)
	require.Equal(t, filepath.Join(dir, "synth.ttf"), s.primary.path)
	w, ok := MeasureText("Synth", 0, 16, "Hi")
	require.True(t, ok)
	require.Greater(t, w, float32(0))

	// a CSS list: the system face is the primary, the rest are fallbacks
	list = resolveFonts("Synth, serif", 0)
	require.Len(t, list, 2)
	require.NotNil(t, list[1].reg, "the keyword family is the embedded Inter")
}

func TestAddFontWinsOverSystemIndex(t *testing.T) {
	dir := t.TempDir()
	writeFont(t, dir, "srgnf.ttf", renamedFont(t, "Inter", "SrgnF"))
	useFontDirs(t, dir)
	require.True(t, fontNamedPathIs(t, "SrgnF", filepath.Join(dir, "srgnf.ttf")))

	require.NoError(t, AddFont("SrgnF", 0, mustFontBytes(t)))
	list := resolveFonts("SrgnF", 0)
	require.Len(t, list, 1)
	require.NotNil(t, list[0].reg, "AddFont wins over the installed family")
	require.Equal(t, "SrgnF", list[0].family)
}

func fontNamedPathIs(t *testing.T, family, want string) bool {
	t.Helper()
	path, _, _, ok := fontNamed(family, 0)
	return ok && path == want
}

func TestRescanFonts(t *testing.T) {
	dir := t.TempDir()
	useFontDirs(t, dir)
	_, _, _, ok := fontNamed("Latte", 0)
	require.False(t, ok)

	writeFont(t, dir, "latte.ttf", renamedFont(t, "Inter", "Latte"))
	RescanFonts()
	path, _, _, ok := fontNamed("Latte", 0)
	require.True(t, ok, "RescanFonts reads the folders again")
	require.Equal(t, filepath.Join(dir, "latte.ttf"), path)
}

func TestFaceCacheCachesPerFileAndSize(t *testing.T) {
	dir := t.TempDir()
	path := writeFont(t, dir, "cache.ttf", renamedFont(t, "Inter", "Cache"))
	useFontDirs(t, dir)
	src := &fontSource{path: path}

	f16 := sourceFace(src, 16, 0)
	require.NotNil(t, f16)
	require.Same(t, f16, sourceFace(src, 16, 0), "same (file, index, style, px) reuses the face")
	require.NotSame(t, f16, sourceFace(src, 20, 0), "another size is another face")

	// the parsed font stays cached: a later slot at a new size doesn't reread
	require.NoError(t, os.Remove(path))
	require.NotNil(t, sourceFace(src, 24, 0))
}

func TestOpenSlotSkipsUnloadableSource(t *testing.T) {
	// a stale index entry (the file went away) gives way to the next entry
	src := &fontSource{path: filepath.Join(t.TempDir(), "goney.ttf")}
	require.Nil(t, sourceFace(src, 16, 0))

	// and a list nothing loads draws the default face (list_faces)
	dir := t.TempDir()
	path := writeFont(t, dir, "goney.ttf", renamedFont(t, "Inter", "Goney"))
	useFontDirs(t, dir)
	require.True(t, fontNamedPathIs(t, "Goney", path))
	require.NoError(t, os.Remove(path))
	s := openSlot("Goney", 0, 16)
	require.NotNil(t, s)
	require.Empty(t, s.primary.path, "the embedded Inter draws it")
	w, ok := MeasureText("Goney", 0, 16, "Hi")
	require.True(t, ok)
	require.Greater(t, w, float32(0))
}

func TestBUIFontOverridesDefaultFace(t *testing.T) {
	data, err := DefaultFont()
	require.NoError(t, err)
	dir := t.TempDir()
	path := writeFont(t, dir, "custom.ttf", data)
	useFontDirs(t, dir)
	t.Setenv("BUI_FONT", path)
	flushFontCaches()
	list := resolveFonts("", 0)
	require.Len(t, list, 1, "BUI_FONT is the default face")
	require.Equal(t, path, list[0].path)
	require.Equal(t, path, resolveFonts("sans-serif", 0)[0].path)
	require.Equal(t, path, resolveFonts("Inter", 0)[0].path)
	require.Equal(t, path, resolveFonts("Arial", 0)[0].path, "an uninstalled fam-0 name")
	require.Empty(t, resolveFonts("serif", 0)[0].path, "serif is not fam 0")

	bad := writeFont(t, dir, "bad.ttf", []byte("not a font"))
	t.Setenv("BUI_FONT", bad)
	flushFontCaches()
	list = resolveFonts("", 0)
	require.Empty(t, list[0].path, "an unloadable BUI_FONT falls back to Inter")
}

func TestFallbackFileSkipsCorruptFolder(t *testing.T) {
	data, err := DefaultFont()
	require.NoError(t, err)
	badDir, goodDir := t.TempDir(), t.TempDir()
	writeFont(t, badDir, "NotoSansKR-Regular.otf", []byte("junk"))
	good := writeFont(t, goodDir, "NotoSansKR-Regular.otf", data)
	useFontDirs(t, badDir, goodDir)
	foundFiles = map[string]string{}
	require.Equal(t, good, findFontFile("NotoSansKR-Regular.otf"), "a corrupt file falls through")
}

func TestExplicitFontPathFamily(t *testing.T) {
	data, err := DefaultFont()
	require.NoError(t, err)
	dir := t.TempDir()
	path := writeFont(t, dir, "explicit.ttf", data)
	useFontDirs(t, dir)
	t.Setenv("BUI_FONT", "")
	flushFontCaches()
	list := resolveFonts(path, 0)
	require.NotEmpty(t, list)
	require.Equal(t, path, list[0].path, "face_lookup step 2")
}

func TestTextVMetricsUseOS2Gap(t *testing.T) {
	data, err := DefaultFont()
	require.NoError(t, err)
	dir := t.TempDir()
	path := writeFont(t, dir, "metrics.ttf", data)
	useFontDirs(t, dir)
	t.Setenv("BUI_FONT", "")
	flushFontCaches()

	ta, td, tg, wa, wd, ok := os2Metrics(data, 0)
	require.True(t, ok)
	f := openSlot(path, 0, 16).primary
	upem := float32(f.sfnt.UnitsPerEm())
	ascent, descent, gap, ok2 := TextVMetrics(path, 0)
	require.True(t, ok2)
	a, d := ta, -td
	if wa > 0 || wd > 0 {
		a, d = wa, wd
	}
	require.InDelta(t, float32(a)/upem, ascent, 1e-6)
	require.InDelta(t, float32(d)/upem, descent, 1e-6)
	require.InDelta(t, float32(tg)/upem, gap, 1e-6, "OS/2 typo line gap")
}

func TestGenericAndProbedFamilyFiles(t *testing.T) {
	data, err := DefaultFont()
	require.NoError(t, err)
	dir := t.TempDir()
	serif := writeFont(t, dir, "DejaVuSerif.ttf", data)
	probe := writeFont(t, dir, "MyFont.ttf", data)
	useFontDirs(t, dir)
	t.Setenv("BUI_FONT", "")
	flushFontCaches()

	require.Equal(t, serif, resolveFonts("serif", 0)[0].path, "g_families serif")
	require.Equal(t, probe, resolveFonts("MyFont", 0)[0].path, "<Family>.ttf probe")
}
