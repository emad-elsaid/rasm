// Tests for the installed-font index and the family lookup.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// useFontDirs points the font folders at dirs (RASM_FONT_DIR and the scan
// list both), and restores the real folders afterwards.
func useFontDirs(t *testing.T, dirs ...string) {
	t.Helper()

	old := testFontDirs

	testFontDirs = dirs

	if len(dirs) > 0 {
		t.Setenv("RASM_FONT_DIR", dirs[0])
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
	for k := range nt {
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
// rewritten in place; `to` must be no longer than Inter.
func renamedFont(t *testing.T, to string) []byte {
	t.Helper()

	const from = "Inter"

	data := append([]byte(nil), mustFontBytes(t)...)
	off := fontTableOffset(t, data, "name")
	name := data[off:]
	count := int(be16(name[2:]))
	strings := int(be16(name[4:]))
	patched := 0

	for r := range count {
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

			for i := range len(to) {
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
	t.Setenv("RASM_FONT_DIR", "/tmp/rasm-fonts")
	t.Setenv("HOME", "/home/someone")

	dirs := fontDirs()
	require.Equal(t, "/tmp/rasm-fonts", dirs[0], "RASM_FONT_DIR comes first")

	last, ok := TextFontDir(len(dirs) - 1)
	require.True(t, ok)
	require.Equal(t, dirs[len(dirs)-1], last)

	dir, ok := TextFontDir(0)
	require.True(t, ok)
	require.Equal(t, "/tmp/rasm-fonts", dir)

	_, ok = TextFontDir(-1)
	require.False(t, ok)

	_, ok = TextFontDir(len(dirs))
	require.False(t, ok)

	if runtime.GOOS == "linux" {
		require.Equal(t, "/usr/share/fonts/truetype/dejavu", dirs[1])
		require.Equal(t, "/home/someone/.local/share/fonts", dirs[len(dirs)-2])
		require.Equal(t, "/home/someone/.fonts", dirs[len(dirs)-1])
		// RASM_FONT_DIR, the 14 system folders and the 2 of the user's
		require.Len(t, dirs, 17)
	}
}

func TestFontFileName(t *testing.T) {
	for _, tt := range []struct {
		name string
		want bool
	}{
		{"a.ttf", true},
		{"a.TTF", true},
		{"a.otf", true},
		{"a.Ttc", true},
		{"Noto Sans.ttf", true},
		{"a.woff", false},
		{"a.woff2", false},
		{"ttf", false},
		{"a.ttf.bak", false},
		{"a. ", false},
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
	require.Equal(t, "Hi", nameUTF8([]byte{0, 'H', 0, 'i'}, true))
	// Mac single-byte, non-ASCII dropped
	require.Equal(t, "Hi", nameUTF8([]byte{'H', 0x80, 'i'}, false))
	// Drop unpaired surrogates.
	require.Equal(t, "A", nameUTF8([]byte{0xD8, 0x3D, 0, 'A'}, true))
	require.Len(t, nameUTF8(make([]byte, 200), false), 200)
	require.Equal(t, "😀", nameUTF8([]byte{0xd8, 0x3d, 0xde, 0}, true))
}

func TestFontIndexReady(t *testing.T) {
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

func TestFontNamed(t *testing.T) {
	t.Run("DeepCollectionWithLongName", func(t *testing.T) {
		root := t.TempDir()
		deep := filepath.Join(root, "one", "two", "three", "four", "five")
		require.NoError(t, os.MkdirAll(deep, 0o755))
		useFontDirs(t, root)

		name := strings.Repeat("A", 300)

		const (
			face  = 160
			table = face + 12 + 65*16
		)

		data := make([]byte, table+18+2*len(name))
		copy(data, "ttcf")
		binary.BigEndian.PutUint32(data[8:], 33)
		binary.BigEndian.PutUint32(data[12+32*4:], face)
		binary.BigEndian.PutUint16(data[face+4:], 65)
		copy(data[table-16:], "name")
		binary.BigEndian.PutUint32(data[table-8:], table)
		binary.BigEndian.PutUint32(data[table-4:], uint32(len(data)-table))

		record := data[table:]
		binary.BigEndian.PutUint16(record[2:], 1)
		binary.BigEndian.PutUint16(record[4:], 18)
		binary.BigEndian.PutUint16(record[12:], 1)
		binary.BigEndian.PutUint16(record[14:], uint16(len(name)*2))

		for i := range len(name) {
			record[19+i*2] = 'A'
		}

		path := writeFont(t, deep, "deep.ttc", data)
		got, index, _, ok := fontNamed(name, 0)
		require.True(t, ok)
		require.Equal(t, path, got)
		require.Equal(t, 32, index)
	})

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

	writeFont(t, dir, "latte.ttf", renamedFont(t, "Latte"))
	RescanFonts()

	path, _, _, ok := fontNamed("Latte", 0)
	require.True(t, ok, "RescanFonts reads the folders again")
	require.Equal(t, filepath.Join(dir, "latte.ttf"), path)
}
