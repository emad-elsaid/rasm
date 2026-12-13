// Font discovery for the portable text engine: the platform's font
// folders, and installed families by their own names (each font file is
// read once, only its table directory, `name` table and `OS/2` table,
// never the outlines). A port of upstream gpu_fonts.c; the families index
// is built on a goroutine of its own from the first lookup that needs it,
// and a lookup waits for that goroutine.
//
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

// GPU_FONT_DIRS_MAX: room for every font folder of any platform (Linux:
// BUI_FONT_DIR, 14 system folders and 2 of the user's).
const maxFontDirs = 20

// fontFaceLimit caps the faces read from one collection (gpu_fonts.c: 32).
const fontFaceLimit = 32

// testFontDirs replaces the platform list when set, so tests scan a
// synthetic folder only. Unset in normal use.
var testFontDirs []string

// fontDirs is gpu_font_dirs: BUI_FONT_DIR first, then the platform's.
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

// TextFontDir is BUI_text_font_dir: the i'th font folder, first the most
// specific (BUI_FONT_DIR).
func TextFontDir(i int) (dir string, ok bool) {
	dirs := fontDirs()
	if i < 0 || i >= len(dirs) {
		return "", false
	}
	return dirs[i], true
}

// namedFace is a family name of a face of an installed font file (Named).
type namedFace struct {
	family string
	file   int // in fontIndex.paths
	index  int // face in a collection
	style  int // FontBold | FontItalic the face really has
}

// fontIndex is the installed families, by file in the order the files were
// read (g_paths / g_named).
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

// warmFontIndex is gpu_font_index_warm: read the font folders on a
// goroutine of their own, once.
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

// indexReady is index_ready: the index, waiting for its goroutine when it
// is still reading (built here when nothing started it).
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

// RescanFonts is BUI_text_rescan_fonts: forget the installed fonts read so
// far (and every face resolved from them); the folders are read again on
// the next lookup.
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

// fontIndexDir appends every font file under dir, depth folders deep
// (named_dir).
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

// fontFileName is font_file: a name with the ttf / otf / ttc extension.
func fontFileName(name string) bool {
	n := len(name)
	if n < 5 || name[n-4] != '.' {
		return false
	}
	ext := name[n-3:]
	return sameName(ext, "ttf") || sameName(ext, "otf") || sameName(ext, "ttc")
}

// fontIndexFile is named_file: every face of the font file, with its
// family names and style.
func fontIndexFile(idx *fontIndex, path string) {
	// gpu_fonts.c opens O_NONBLOCK and takes a regular file only; stat first
	// is the pure-Go equivalent (a FIFO named like a font would stall os.Open).
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	// sfnt validates the file and counts its faces; the tables read below are
	// parsed directly, as the C reads them (sfnt.Name is one small read per
	// record, too slow for every installed font).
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
	n := int(be32(hdr[8:]))
	if n > fontFaceLimit {
		n = fontFaceLimit
	}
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

// fontDataOS2Style is face_bold's OS/2 read of a face already in memory.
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

// addNamed is named_add: a record read from the last font file, once
// (family 1 and 16 are often the same name).
func (idx *fontIndex) addNamed(family string, file, index, style int) {
	if len(family) > 63 { // Named.family is char[64] in gpu_fonts.c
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

// fontOS2Style is named_face's OS/2 read: usWeightClass (600 and up is
// bold) and fsSelection's italic bit.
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
	for k := 0; k < nt; k++ {
		t := dir[k*16:]
		if string(t[:4]) != "OS/2" {
			continue
		}
		n := int(be32(t[12:]))
		if n > 64 {
			n = 64
		}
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

// fontIndexNames is named_face: the family (1) and typographic family (16)
// names of the face at off.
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
	for k := 0; k < nt; k++ {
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
		if (id != 1 && id != 16) || (plat != 0 && plat != 1 && plat != 3) ||
			strings+soff+length > len(nm) {
			continue
		}
		family := nameUTF8(nm[strings+soff:strings+soff+length], plat != 1, 64)
		if family != "" {
			add(family)
		}
	}
}

// nameUTF8 is name_utf8: a name record's string as UTF-8, from UTF-16BE or
// a single-byte Mac encoding (its ASCII part).
func nameUTF8(s []byte, utf16be bool, cap int) string {
	out := make([]byte, 0, cap)
	for i := 0; i < len(s) && len(out)+4 < cap; {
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

func be16(b []byte) uint16 { return binary.BigEndian.Uint16(b) }
func be32(b []byte) uint32 { return binary.BigEndian.Uint32(b) }

// sameName is same_name: case-insensitive over ASCII; any other byte must
// match exactly.
func sameName(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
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

// fontNamed is gpu_font_named: the installed face of family nearest style
// (bold weighs 2, italic 1), its file, face index and the style bits it
// really has.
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
