// Font discovery reads family and style tables without loading outlines.

// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"golang.org/x/image/font/sfnt"
)

const maxFontDirs = 20

const fontFaceLimit = 32

// testFontDirs replaces the platform list when set, so tests scan a
// synthetic folder only. Unset in normal use.
var testFontDirs []string

// fontDirs searches BUI_FONT_DIR before platform font directories.
func fontDirs() []string {
	if testFontDirs != nil {
		return testFontDirs
	}
	dirs := make([]string, 0, maxFontDirs)
	add := func(dir string) {
		if dir != "" && len(dirs) < maxFontDirs {
			dirs = append(dirs, dir)
		}
	}
	add(os.Getenv("BUI_FONT_DIR"))

	switch runtime.GOOS {
	case "windows":
		win := os.Getenv("WINDIR")
		if win == "" {
			win = "C:/Windows"
		}
		add(win + "/Fonts")
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			add(local + "/Microsoft/Windows/Fonts")
		}
	case "darwin", "ios":
		add("/System/Library/Fonts")
		add("/System/Library/Fonts/Supplemental")
		add("/Library/Fonts")
		if home := os.Getenv("HOME"); home != "" {
			add(home + "/Library/Fonts")
		}
	case "android":
		// the system's Noto set (CJK, Thai, Indic, symbols ...) and a vendor's extra fonts
		add("/system/fonts")
		add("/product/fonts")
	default:
		for _, dir := range []string{
			"/usr/share/fonts/truetype/dejavu", "/usr/share/fonts/dejavu",
			"/usr/share/fonts/TTF", "/usr/share/fonts/truetype/liberation",
			"/usr/share/fonts/liberation", "/usr/share/fonts/truetype/noto",
			"/usr/share/fonts/noto", "/usr/share/fonts/google-noto",
			"/usr/share/fonts/opentype/noto", "/usr/share/fonts/noto-cjk",
			"/usr/share/fonts/google-noto-cjk", "/usr/share/fonts/truetype",
			"/usr/local/share/fonts", "/usr/share/fonts",
		} {
			add(dir)
		}
		if home := os.Getenv("HOME"); home != "" {
			add(home + "/.local/share/fonts")
			add(home + "/.fonts")
		}
	}

	return dirs
}

// TextFontDir returns the directory at search index i, starting with BUI_FONT_DIR when set.
func TextFontDir(i int) (dir string, ok bool) {
	dirs := fontDirs()
	if i < 0 || i >= len(dirs) {
		return "", false
	}

	return dirs[i], true
}

// namedFace identifies an installed font face by family name.
type namedFace struct {
	family string
	file   int // in fontIndex.paths
	index  int // face in a collection
	style  int // FontBold | FontItalic the face really has
}

type fontIndex struct {
	paths []string
	named []namedFace
}

var (
	fontIndexMu   sync.Mutex
	fontIndexGen  uint
	fontIndexVal  *fontIndex
	fontIndexWait chan struct{} // closed when the build in flight ends
)

// warmFontIndex starts a background scan once per index generation.
func warmFontIndex() {
	fontIndexMu.Lock()
	if fontIndexVal != nil || fontIndexWait != nil {
		fontIndexMu.Unlock()

		return
	}
	wait := make(chan struct{})
	fontIndexWait = wait
	gen := fontIndexGen
	fontIndexMu.Unlock()
	dirs := fontDirs() // read on this thread: the goroutine owns no globals
	go fontIndexBuildAndPublish(gen, wait, dirs)
}

// indexReady starts the scan if needed and waits for the index.
func indexReady() *fontIndex {
	for {
		fontIndexMu.Lock()
		if fontIndexVal != nil {
			idx := fontIndexVal
			fontIndexMu.Unlock()

			return idx
		}
		if wait := fontIndexWait; wait != nil {
			fontIndexMu.Unlock()
			<-wait
			continue
		}
		wait := make(chan struct{})
		fontIndexWait = wait
		gen := fontIndexGen
		fontIndexMu.Unlock()
		fontIndexBuildAndPublish(gen, wait, fontDirs())
	}
}

func fontIndexBuildAndPublish(gen uint, wait chan struct{}, dirs []string) {
	idx := buildFontIndex(dirs)
	fontIndexMu.Lock()
	if gen == fontIndexGen { // a reset since: don't publish a stale read
		fontIndexVal = idx
	}
	if fontIndexWait == wait {
		fontIndexWait = nil
	}
	fontIndexMu.Unlock()
	close(wait)
}

// FontIndexReady reports whether the installed families are indexed.
func FontIndexReady() bool {
	fontIndexMu.Lock()
	defer fontIndexMu.Unlock()

	return fontIndexVal != nil
}

func resetFontIndex() {
	fontIndexMu.Lock()
	fontIndexGen++
	fontIndexVal = nil
	fontIndexWait = nil
	fontIndexMu.Unlock()
}

// RescanFonts clears cached fonts and resolved faces so the next lookup scans the directories again.
func RescanFonts() {
	resetFontIndex()
	flushFontCaches()
}

func buildFontIndex(dirs []string) *fontIndex {
	idx := &fontIndex{}
	for _, dir := range dirs {
		fontIndexDir(idx, dir, 3)
	}

	return idx
}

// fontIndexDir scans at most depth directory levels below dir.
func fontIndexDir(idx *fontIndex, dir string, depth int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, ent := range entries {
		name := ent.Name()
		if name == "" || name[0] == '.' {
			continue
		}
		path := filepath.Join(dir, name)
		st, err := os.Stat(path)
		if err != nil {
			continue
		}
		if st.IsDir() {
			if depth > 0 {
				fontIndexDir(idx, path, depth-1)
			}
			continue
		}
		if st.Mode().IsRegular() && fontFileName(name) {
			fontIndexFile(idx, path)
		}
	}
}

func fontFileName(name string) bool {
	n := len(name)
	if n < 5 || name[n-4] != '.' {
		return false
	}
	ext := name[n-3:]

	return sameName(ext, "ttf") || sameName(ext, "otf") || sameName(ext, "ttc")
}

// fontIndexFile records the family names and styles of each face in a font file.
func fontIndexFile(idx *fontIndex, path string) {
	// Check for regular files before opening to avoid blocking on a named pipe.
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	// Read tables directly after validation to avoid a separate read for each name.
	col, err := sfnt.ParseCollectionReaderAt(f)
	if err != nil {
		return
	}
	offsets := fontFaceOffsets(f)
	file := len(idx.paths)
	idx.paths = append(idx.paths, path)

	for i := 0; i < len(offsets) && i < col.NumFonts() && i < fontFaceLimit; i++ {
		style := fontOS2Style(f, int64(offsets[i]))
		fontIndexNames(f, int64(offsets[i]), func(family string) {
			idx.addNamed(family, file, i, style)
		})
	}
}

// fontFaceOffsets is the offset of each face of the file: the single face
// at 0, or a collection's table offsets.
func fontFaceOffsets(r io.ReaderAt) []uint32 {
	hdr := readAt(r, 0, 12)
	if hdr == nil || string(hdr[:4]) != "ttcf" {
		return []uint32{0}
	}
	n := min(int(be32(hdr[8:])), fontFaceLimit)
	buf := readAt(r, 12, n*4)

	offsets := make([]uint32, 0, n)
	for i := 0; i+4 <= len(buf); i += 4 {
		offsets = append(offsets, be32(buf[i:]))
	}
	if len(offsets) == 0 {
		return []uint32{0}
	}

	return offsets
}

func fontDataOS2Style(data []byte, index int) int {
	r := bytes.NewReader(data)
	offsets := fontFaceOffsets(r)
	if index < 0 || index >= len(offsets) {
		return 0
	}

	return fontOS2Style(r, int64(offsets[index]))
}

func readAt(r io.ReaderAt, off int64, n int) []byte {
	if n <= 0 || off < 0 {
		return nil
	}
	buf := make([]byte, n)
	if _, err := r.ReadAt(buf, off); err != nil {
		return nil
	}

	return buf
}

// Avoid duplicates when family and typographic family names agree.
func (idx *fontIndex) addNamed(family string, file, index, style int) {
	if len(family) > 63 {
		family = family[:63]
	}

	for i := len(idx.named) - 1; i >= 0 && idx.named[i].file == file; i-- {
		e := &idx.named[i]
		if e.index == index && e.style == style && sameName(e.family, family) {
			return
		}
	}
	idx.named = append(idx.named, namedFace{family: family, file: file, index: index, style: style})
}

// fontOS2Style treats weights of 600 and above as bold and reads italic from fsSelection.
func fontOS2Style(f io.ReaderAt, off int64) int {
	hdr := readAt(f, off, 12)
	if hdr == nil {
		return 0
	}
	nt := int(be16(hdr[4:]))
	if nt == 0 || nt > 64 {
		return 0
	}
	dir := readAt(f, off+12, nt*16)
	if dir == nil {
		return 0
	}

	for k := range nt {
		t := dir[k*16:]
		if string(t[:4]) != "OS/2" {
			continue
		}
		n := min(int(be32(t[12:])), 64)
		if n < 6 {
			return 0
		}
		buf := readAt(f, int64(be32(t[8:])), n)
		if buf == nil {
			return 0
		}
		style := 0
		if be16(buf[4:]) >= 600 {
			style |= FontBold
		}
		if n >= 64 && be16(buf[62:])&1 != 0 {
			style |= FontItalic
		}

		return style
	}

	return 0
}

// fontIndexNames reads the family and typographic family records (IDs 1 and 16).
func fontIndexNames(f io.ReaderAt, off int64, add func(string)) {
	hdr := readAt(f, off, 12)
	if hdr == nil {
		return
	}
	nt := int(be16(hdr[4:]))
	if nt == 0 || nt > 64 {
		return
	}
	dir := readAt(f, off+12, nt*16)
	if dir == nil {
		return
	}
	var nameOff, nameLen uint32

	for k := range nt {
		t := dir[k*16:]
		if string(t[:4]) == "name" {
			nameOff, nameLen = be32(t[8:]), be32(t[12:])
		}
	}
	if nameOff == 0 || nameLen < 6 || nameLen > 1<<20 {
		return
	}
	nm := readAt(f, int64(nameOff), int(nameLen))
	if nm == nil {
		return
	}
	count := int(be16(nm[2:]))

	strings := int(be16(nm[4:]))
	for r := 0; r < count && 6+(r+1)*12 <= len(nm); r++ {
		rec := nm[6+r*12:]
		plat := be16(rec)
		id := be16(rec[6:])
		length := int(be16(rec[8:]))
		soff := int(be16(rec[10:]))
		// "Yu Gothic Medium" (1) and "Yu Gothic" (16)
		familyName := id == 1 || id == 16
		supported := plat == 0 || plat == 1 || plat == 3
		if !familyName || !supported || strings+soff+length > len(nm) {
			continue
		}
		family := nameUTF8(nm[strings+soff:strings+soff+length], plat != 1)
		if family != "" {
			add(family)
		}
	}
}

// nameUTF8 decodes UTF-16BE names or the ASCII subset of single-byte Mac names.
func nameUTF8(s []byte, utf16be bool) string {
	out := make([]byte, 0, 64)
	for i := 0; i < len(s) && len(out)+4 < 64; {
		var c uint32
		if utf16be {
			if i+1 >= len(s) {
				break
			}
			c = uint32(be16(s[i:]))
			i += 2
		} else {
			c = uint32(s[i])
			i++
			if c >= 0x80 {
				continue
			}
		}

		switch {
		case c < 0x80:
			out = append(out, byte(c))
		case c < 0x800:
			out = append(out, 0xc0|byte(c>>6), 0x80|byte(c&0x3f))
		case c < 0xd800 || c > 0xdfff:
			out = append(out, 0xe0|byte(c>>12), 0x80|byte(c>>6&0x3f), 0x80|byte(c&0x3f))
		}
	}

	return string(out)
}

func be16(b []byte) uint16 {
	return binary.BigEndian.Uint16(b)
}

func be32(b []byte) uint32 {
	return binary.BigEndian.Uint32(b)
}

// sameName folds ASCII case and compares other bytes exactly.
func sameName(a, b string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range len(a) {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 32
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 32
		}
		if ca != cb {
			return false
		}
	}

	return true
}

// fontNamed finds the closest installed style, weighting bold twice as heavily as italic.
func fontNamed(family string, style int) (path string, index, have int, ok bool) {
	idx := indexReady()
	best, bestCost := -1, 99

	for i := range idx.named {
		e := &idx.named[i]
		if !sameName(e.family, family) {
			continue
		}
		diff := e.style ^ style
		cost := 0
		if diff&FontBold != 0 {
			cost += 2
		}
		if diff&FontItalic != 0 {
			cost++
		}
		if cost < bestCost {
			best, bestCost = i, cost
		}
	}
	if best < 0 {
		return "", 0, 0, false
	}
	e := &idx.named[best]

	return idx.paths[e.file], e.index, e.style, true
}
