// The text engine: font slots, the run cache, coverage masks, measure
// and vmetrics. A port of the text API of upstream gpu_raster.c (the
// FontSlot/run design) over x/image/font/opentype, per the substitution
// policy: FreeType/stb_truetype became Go's sfnt, the default face is
// the same embedded Inter font bytes.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"errors"

	"fmt"

	"bytes"
	"embed"
	"image"
	"image/color"
	"math"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed assets/inter-variable.ttf assets/Inter-LICENSE.txt
var textAssets embed.FS

// DefaultFont returns the embedded UI face (Inter, variable), the same
// font bytes upstream embeds as g_font_inter_variable.
func DefaultFont() ([]byte, error) { return textAssets.ReadFile("assets/inter-variable.ttf") }

// Font flags, BUI_FONT_*.
const (
	FontBold      = 1 << 0
	FontItalic    = 1 << 1
	FontUnderline = 1 << 2
	// Han characters draw as Japanese / Korean by their run's language
	// (glyph_walk's run_han_group).
	FontHanJA = 1 << 4
	FontHanKO = 1 << 5
)

// ErrBadFont is returned when AddFont cannot parse the bytes.
var ErrBadFont = errors.New("bad font")

// registeredFont is one font added with AddFont (or the default).
type registeredFont struct {
	src    []byte // parsed at each slot's size
	family string
	flags  int
}

// fontSource is one face of a resolved CSS list (list_entry): registered
// bytes, or a face of an installed font file. flags is the style the face
// really has (FontBold / FontItalic; a script-fallback face counts its bold
// only, as face_bold does).
type fontSource struct {
	family string
	flags  int
	reg    *registeredFont
	path   string
	index  int // face in a collection
}

// cacheMu guards the font and run caches: contexts may measure and draw
// on their own goroutines.
var cacheMu sync.RWMutex

var (
	gRegistered []*registeredFont
	gInter      *registeredFont
	gTextGen    atomic.Uint64
)

func interFont() *registeredFont {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if gInter == nil {
		data, err := DefaultFont()
		if err != nil {
			return nil
		}
		gInter = newRegistered("", 0, data)
	}
	return gInter
}

func newRegistered(family string, flags int, data []byte) *registeredFont {
	if _, err := opentype.Parse(data); err != nil {
		return nil
	}
	return &registeredFont{src: data, family: family, flags: flags & (FontBold | FontItalic)}
}

// AddFont registers a TrueType/OpenType font (BUI_text_add_font) under
// family with style flags. Needed where the platform has no font
// folders; elsewhere it adds to them.
func AddFont(family string, flags int, data []byte) error {
	r := newRegistered(family, flags, append([]byte(nil), data...)) // the C copies too
	if r == nil {
		return fmt.Errorf("%w: %q", ErrBadFont, family)
	}
	cacheMu.Lock()
	gRegistered = append(gRegistered, r)
	cacheMu.Unlock()
	flushFontCaches() // BUI_text_add_font: the new face may replace a fallback
	return nil
}

// fontFace is one face of a slot's font list (list_fallback). Each face
// carries its own slot's synthetic style: a fallback may be really bold
// where the run's isn't, and italic is synthesized on every fallback face.
type fontFace struct {
	face     font.Face
	sfnt     *opentype.Font
	ppem     fixed.Int26_6
	data     []byte // the font bytes (OS/2 metrics)
	path     string // the file of an installed face ("" for registered)
	index    int    // face in a collection
	have     int    // BOLD / ITALIC the face really has
	kern     bool   // the face has a legacy kern table (stbtt's only kerning)
	synth    int    // BOLD / ITALIC requested but absent
	embolden float32
}

// emboldenStep is the extra advance synthetic bold adds per glyph.
func (f *fontFace) emboldenStep() fixed.Int26_6 {
	if f.embolden <= 0 {
		return 0
	}
	return fixed.Int26_6(f.embolden*64 + 0.5)
}

// fontSlot is a (family list, size, style) resolved to a face.
type fontSlot struct {
	family    string
	flags     int
	px        int
	face      font.Face
	ppem      fixed.Int26_6
	primary   *fontFace
	fallbacks []*fontFace // the rest of the CSS list, in order
	ascent    int
	height    int
	synth     int // BOLD / ITALIC the primary face lacks
	embolden  float32
}

const (
	maxFallbacks = 8    // MAX_FALLBACKS
	maxFontSlots = 240  // MAX_FONTS
	maxRuns      = 8192 // RUN_CAP
	maxRunFill   = 6000 // RUN_MAX_FILL

	// caches of parsed font files and of faces at a slot size; a run
	// reuses them instead of reading a file again
	maxParsedFonts = 256
	maxFaceCache   = 1024
	maxFontData    = 32
)

var gSlotsMu sync.Mutex
var gSlots atomic.Pointer[[]*fontSlot] // copy-on-write, lock-free reads

// resolveFonts resolves a CSS family list "A, B, C" to registered faces
// first, then installed families (gpu_font_named), in order (list_entry).
// Generic/keyword families are the embedded Inter; empty entries and names
// nothing has are skipped. The first face is the primary, the rest are
// per-glyph fallbacks.
func resolveFonts(family string, flags int) []*fontSource {
	style := flags & (FontBold | FontItalic)
	if strings.Trim(family, " \t\"'") == "" { // the empty family is fam 0
		if r := registeredNamed("", style); r != nil {
			return []*fontSource{{family: r.family, flags: r.flags, reg: r}}
		}
		if env := os.Getenv("BUI_FONT"); env != "" {
			src := &fontSource{path: env}
			if sourceFont(src) != nil {
				return []*fontSource{src}
			}
		}
	}
	var out []*fontSource
	seen := func(src *fontSource) bool {
		for _, x := range out {
			if x.reg != nil && x.reg == src.reg {
				return true
			}
			if x.reg == nil && src.reg == nil && x.path == src.path && x.index == src.index {
				return true
			}
		}
		return false
	}
	add := func(src *fontSource) {
		if src != nil && !seen(src) {
			out = append(out, src)
		}
	}
	if needsSystemIndex(family) {
		warmFontIndex() // read the folders meanwhile, off this thread
	}
	for _, name := range strings.Split(family, ",") {
		name = strings.Trim(name, " \t\"'")
		if name == "" { // list_entry("") is -1
			continue
		}
		// step 1: a registered face of that family wins, even a keyword
		if r := registeredNamed(name, style); r != nil {
			add(&fontSource{family: r.family, flags: r.flags, reg: r})
			continue
		}
		// step 3: an installed named family (not a keyword)
		if !familyKeyword(name) {
			if isFontFilePath(name) { // face_lookup step 2
				src := &fontSource{path: name}
				if sourceFont(src) != nil {
					add(src)
					continue
				}
			}
			if path, index, have, ok := fontNamed(name, style); ok {
				add(&fontSource{family: name, flags: have, path: path, index: index})
				continue
			}
			if src := familyFileProbe(name, style); src != nil { // step 5 probes
				add(src)
				continue
			}
		} else if src := genericSource(name, style); src != nil { // mono/serif
			add(src)
			continue
		}
		// step 4: BUI_FONT overrides the default (fam == 0) face
		if isFam0Family(name) {
			if env := os.Getenv("BUI_FONT"); env != "" {
				src := &fontSource{path: env}
				if sourceFont(src) != nil {
					add(src)
					continue
				}
			}
		}
		// step 5: a generic family draws with the default Inter
		if familyKeyword(name) {
			if r := interFont(); r != nil {
				add(&fontSource{family: name, reg: r})
			}
		}
	}
	if len(out) == 0 {
		if r := interFont(); r != nil {
			out = append(out, &fontSource{reg: r})
		}
	}
	return out
}

// needsSystemIndex reports whether any entry of the list may come from an
// installed font (neither generic nor registered).
func needsSystemIndex(family string) bool {
	for _, name := range strings.Split(family, ",") {
		name = strings.Trim(name, " \t\"'")
		if name == "" || isGenericFamily(name) {
			continue
		}
		registered := false
		for _, r := range registeredSnapshot() {
			if strings.EqualFold(r.family, name) {
				registered = true
				break
			}
		}
		if !registered {
			return true
		}
	}
	return false
}

// registeredSnapshot copies the registered list for a lock-free scan.
func registeredSnapshot() []*registeredFont {
	cacheMu.RLock()
	defer cacheMu.RUnlock()
	return append([]*registeredFont(nil), gRegistered...)
}

// registeredNamed is face_lookup's registered pass: the exact style, then
// any style of the family.
func registeredNamed(name string, style int) *registeredFont {
	regs := registeredSnapshot()
	for pass := 0; pass < 2; pass++ {
		for _, r := range regs {
			if !strings.EqualFold(r.family, name) {
				continue
			}
			if pass == 0 && r.flags&(FontBold|FontItalic) != style {
				continue
			}
			return r
		}
	}
	return nil
}

// isFontFilePath is face_lookup step 2's suffix test.
func isFontFilePath(name string) bool {
	if len(name) <= 4 {
		return false
	}
	ext := strings.ToLower(name[len(name)-4:])
	return ext == ".ttf" || ext == ".otf" || ext == ".ttc"
}

// familyListed is family_listed: name is in a '|name|' list.
func familyListed(names, name string) bool {
	return strings.Contains(names, "|"+strings.ToLower(name)+"|")
}

const familyKeywordsSans = "|sans|sans-serif|ui-sans-serif|inter|system-ui|tkdefaultfont|tktextfont|tkheadingfont|" +
	"tkcaptionfont|tkmenufont|tksmallcaptionfont|tkiconfont|tktooltipfont|"
const familyKeywordsMono = "|mono|monospace|ui-monospace|tkfixedfont|"
const familyKeywordsSerif = "|serif|ui-serif|"

// isGenericFamily is family_generic: the default face's own names.
func isGenericFamily(name string) bool {
	return name == "" || familyListed(familyKeywordsSans, name)
}

// familyKeyword is family_keyword: generic, mono or serif names have no
// installed family of their own.
func familyKeyword(name string) bool {
	return isGenericFamily(name) || familyListed(familyKeywordsMono+familyKeywordsSerif, name)
}

// isFam0Family is family_index(name) == 0: the default face's substitutes,
// which BUI_FONT overrides.
func isFam0Family(name string) bool {
	if familyListed(familyKeywordsSans, name) {
		return true
	}
	return familyListed("|segoe ui|helvetica|arial|dejavu sans|liberation sans|noto sans|", name)
}

func openSlot(family string, flags int, size float32) *fontSlot {
	px := int(size + 0.5)
	if px < 1 {
		px = 1
	}
	if px > 512 {
		px = 512
	}
	if family == "TkDefaultFont" {
		family = ""
	}
	key := family
	if len(key) > 255 {
		key = key[:255]
	}
	if s := findSlot(key, px, flags); s != nil {
		return s
	}
	list := resolveFonts(key, flags)
	if len(list) == 0 {
		return nil
	}
	if slotCount() >= maxFontSlots { // fonts_flush at MAX_FONTS
		flushFontCaches()
	}
	style := flags & (FontBold | FontItalic)
	// list_faces: the first entry whose face loads draws
	var primary *fontFace
	var chosen *fontSource
	for _, src := range list {
		if primary = sourceFace(src, px, style); primary != nil {
			chosen = src
			break
		}
	}
	if primary == nil { // list_faces' default face when nothing in the list loads
		if r := interFont(); r != nil {
			primary = sourceFace(&fontSource{reg: r}, px, style)
		}
	}
	if primary == nil {
		return nil
	}
	s := &fontSlot{
		family:   key,
		flags:    flags,
		px:       px,
		face:     primary.face,
		ppem:     fixed.I(px),
		primary:  primary,
		synth:    primary.synth,
		embolden: primary.embolden,
	}
	for _, src := range list { // list_fallback keeps at most 8
		if src == chosen || len(s.fallbacks) >= maxFallbacks {
			continue
		}
		if f := sourceFace(src, px, style); f != nil {
			s.fallbacks = append(s.fallbacks, f)
		}
	}
	s.ascent, s.height = faceVmetrics(primary)
	gSlotsMu.Lock()
	cur := slotsSnapshot()
	if old := findSlotSlice(cur, key, px, flags); old != nil {
		gSlotsMu.Unlock()
		return old
	}
	next := make([]*fontSlot, len(cur), len(cur)+1)
	copy(next, cur)
	next = append(next, s)
	gSlots.Store(&next)
	gSlotsMu.Unlock()
	return s
}

func slotsSnapshot() []*fontSlot {
	if p := gSlots.Load(); p != nil {
		return *p
	}
	return nil
}

func findSlotSlice(slots []*fontSlot, key string, px, flags int) *fontSlot {
	for _, s := range slots {
		if s.px == px && s.flags == flags && s.family == key {
			return s
		}
	}
	return nil
}

func findSlot(key string, px, flags int) *fontSlot {
	return findSlotSlice(slotsSnapshot(), key, px, flags)
}

func slotCount() int { return len(slotsSnapshot()) }

// sourceFace is face_load at a slot's size: the face of src, built once per
// (file, face index, style, px).
func sourceFace(src *fontSource, px, style int) *fontFace {
	key := faceKey{reg: src.reg, path: src.path, index: src.index, px: px, style: style}
	cacheMu.RLock()
	have, ok := gFaces[key]
	cacheMu.RUnlock()
	if ok {
		return have
	}
	fnt := sourceFont(src)
	if fnt == nil {
		return nil
	}
	var raw []byte
	if src.reg != nil {
		raw = src.reg.src
	} else {
		raw = fontPathData(src.path)
	}
	face, err := opentype.NewFace(fnt, &opentype.FaceOptions{Size: float64(px), DPI: 72})
	if err != nil {
		return nil
	}
	f := &fontFace{
		face:  face,
		sfnt:  fnt,
		ppem:  fixed.I(px),
		data:  raw,
		kern:  hasKernTable(raw, src.index),
		path:  src.path,
		index: src.index,
		have:  src.flags,
		synth: style &^ src.flags,
	}
	if f.synth&FontBold != 0 {
		if px < 24 {
			f.embolden = 1
		} else {
			f.embolden = float32(px) / 24
		}
	}
	cacheMu.Lock()
	if old, ok := gFaces[key]; ok {
		cacheMu.Unlock()
		return old
	}
	if len(gFaces) >= maxFaceCache {
		gFaces = map[faceKey]*fontFace{}
	}
	gFaces[key] = f
	cacheMu.Unlock()
	return f
}

type faceKey struct {
	reg   *registeredFont
	path  string
	index int
	px    int
	style int
}

type fontKey struct {
	reg   *registeredFont
	path  string
	index int
}

var (
	gFaces       = map[faceKey]*fontFace{}
	gParsedFonts = map[fontKey]*opentype.Font{}
	gFontData    = map[string][]byte{}
)

// sourceFont parses the font file or registered bytes once (face index in
// a collection).
func sourceFont(src *fontSource) *opentype.Font {
	key := fontKey{reg: src.reg, path: src.path, index: src.index}
	cacheMu.RLock()
	have, ok := gParsedFonts[key]
	cacheMu.RUnlock()
	if ok {
		return have
	}
	var data []byte
	if src.reg != nil {
		data = src.reg.src
	} else {
		data = fontPathData(src.path)
	}
	if data == nil {
		return nil
	}
	col, err := opentype.ParseCollection(data)
	if err != nil {
		return nil
	}
	f, err := col.Font(src.index)
	if err != nil {
		return nil
	}
	cacheMu.Lock()
	if old, ok := gParsedFonts[key]; ok {
		cacheMu.Unlock()
		return old
	}
	if len(gParsedFonts) >= maxParsedFonts {
		gParsedFonts = map[fontKey]*opentype.Font{}
	}
	gParsedFonts[key] = f
	cacheMu.Unlock()
	return f
}

// fontPathData reads an installed font file once (installed files are read
// whole: opentype's faces hold the bytes).
func fontPathData(path string) []byte {
	cacheMu.RLock()
	d, ok := gFontData[path]
	cacheMu.RUnlock()
	if ok {
		return d
	}
	d, err := os.ReadFile(path)
	if err != nil {
		d = nil
	}
	cacheMu.Lock()
	gFontData[path] = d
	if len(gFontData) >= maxFontData {
		gFontData = map[string][]byte{}
		gFontData[path] = d
	}
	cacheMu.Unlock()
	return d
}

// flushFontCaches is fonts_flush: every resolved slot and run, and the
// lookup caches that name faces.
func flushFontCaches() {
	cacheMu.Lock()
	gSlotsMu.Lock()
	empty := []*fontSlot{}
	gSlots.Store(&empty)
	gSlotsMu.Unlock()
	gRuns = map[runKey]*TextRun{}
	gTextGen.Add(1)
	gFaces = map[faceKey]*fontFace{}
	gParsedFonts = map[fontKey]*opentype.Font{}
	gFontData = map[string][]byte{}
	foundFiles = map[string]string{}
	groupStyles = map[string]int{}
	cacheMu.Unlock()
}

func ceil26(v fixed.Int26_6) int {
	n := int(v)
	if n < 0 {
		return -((-n + 63) / 64)
	}
	return (n + 63) / 64
}

func fontGet(family string, flags int, size float32) *fontSlot {
	return openSlot(family, flags, size)
}

// TextRun is a prepared string (TextRun): its advance and, once built,
// the 8-bit coverage mask. Runs stay valid while TextGeneration is
// unchanged.
type TextRun struct {
	mu      sync.Mutex // guards the one-time mask and glyph builds
	font    *fontSlot
	text    string
	advance float32
	built   bool
	mask    []byte
	mw, mh  int
	ox, oy  int // ox: left padding baked into the mask; oy: baseline row

	layout     []runGlyph
	glyphReady bool
	glyphs     []TextGlyph
}

// runGlyph is one glyph of a run's pen walk: the rune, the face that draws
// it, the pen where it starts and its advance (synthetic bold included).
type runGlyph struct {
	r    rune
	face *fontFace
	pen  fixed.Int26_6
	adv  fixed.Int26_6
}

// TextGlyph is one glyph of a prepared run, for per-glyph atlases. Mask is
// W*H bytes of 8-bit coverage at the glyph's actual pen phase; X, Y are the
// crop's top-left relative to the run mask origin (Mask's ox, oy). Phase is
// the pen's 1/64 px fraction, part of the glyph's rasterization identity.
type TextGlyph struct {
	R     rune
	X, Y  int
	W, H  int
	Phase int
	Mask  []byte
}

var gRuns = map[runKey]*TextRun{}

type runKey struct {
	slot *fontSlot
	text string
}

func runGet(s *fontSlot, text string) *TextRun {
	key := runKey{s, text}
	cacheMu.RLock()
	if len(gRuns) < maxRunFill {
		if e, ok := gRuns[key]; ok {
			cacheMu.RUnlock()
			return e
		}
	}
	cacheMu.RUnlock()
	e := &TextRun{font: s, text: text}
	e.layout = layoutRun(s, text)
	e.advance = layoutAdvance(e.layout)
	cacheMu.Lock()
	if len(gRuns) >= maxRunFill { // runs_flush
		gRuns = map[runKey]*TextRun{}
		gTextGen.Add(1)
	}
	if old, ok := gRuns[key]; ok {
		cacheMu.Unlock()
		return old
	}
	gRuns[key] = e
	cacheMu.Unlock()
	return e
}

// hasGlyph is face_has: whether the face has a glyph for r.
func hasGlyph(f *fontFace, r rune) bool {
	if f == nil || f.sfnt == nil {
		return false
	}
	g, err := f.sfnt.GlyphIndex(nil, r)
	return err == nil && g != 0
}

// kernAdvance is stbtt_GetGlyphKernAdvance: only the legacy kern table
// kerns; x/image would prefer GPOS, so faces without a kern table kern 0.
func kernAdvance(f *fontFace, a, b rune) fixed.Int26_6 {
	if f == nil || !f.kern || f.sfnt == nil {
		return 0
	}
	k := f.face.Kern(a, b) // font units: x/image passes UnitsPerEm as ppem
	if k == 0 {
		return 0
	}
	upem := float64(f.sfnt.UnitsPerEm())
	if upem <= 0 {
		return 0
	}
	// f.ppem is px*64 (26.6), so k*ppem/upem lands back in 1/64 px
	return fixed.Int26_6(math.Round(float64(k) * float64(f.ppem) / upem))
}

// hasKernTable reports whether the face's table directory has "kern".
func hasKernTable(data []byte, index int) bool {
	if data == nil {
		return false
	}
	r := bytes.NewReader(data)
	offsets := fontFaceOffsets(r)
	if index < 0 || index >= len(offsets) {
		return false
	}
	off := int64(offsets[index])
	hdr := readAt(r, off, 12)
	if hdr == nil {
		return false
	}
	nt := int(be16(hdr[4:]))
	if nt == 0 || nt > 64 {
		return false
	}
	dir := readAt(r, off+12, nt*16)
	if dir == nil {
		return false
	}
	for k := 0; k < nt; k++ {
		if string(dir[k*16:k*16+4]) == "kern" {
			return true
		}
	}
	return false
}

// faceFor is glyph_walk's per-glyph choice without a run's script context:
// the primary when it has the code point, else a list fallback.
func (s *fontSlot) faceFor(r rune) *fontFace {
	return s.pick(r, nil, false)
}

// pick is glyph_walk's per-glyph choice: a U+FE0F asks for the emoji face
// first, then the list fallbacks, then the system's face for the character's
// script; the primary draws .notdef when nothing has the glyph.
func (s *fontSlot) pick(r rune, rs *runScript, emoji bool) *fontFace {
	if s.primary == nil {
		return nil
	}
	// glyph_walk falls back only past ASCII space: control codes keep the
	// primary's .notdef
	if r <= ' ' || (!emoji && hasGlyph(s.primary, r)) {
		return s.primary
	}
	style := s.flags & (FontBold | FontItalic)
	if emoji {
		if f := groupFind(fallbackEmoji, style, int(r), s.px); f != nil {
			return f
		}
	}
	for _, f := range s.fallbacks {
		if hasGlyph(f, r) {
			return f
		}
	}
	if rs != nil {
		if f := systemFallback(int(r), style, rs, s.px); f != nil {
			return f
		}
	}
	return s.primary
}

// walkRune applies glyph_walk's pre-filter: tab draws as a space;
// variation selectors and zero-width joiners draw nothing at all.
func walkRune(r rune) (rune, bool) {
	if r == '\t' {
		return ' ', true
	}
	if (r >= 0xFE00 && r <= 0xFE0F) || (r >= 0x200B && r <= 0x200D) {
		return 0, false
	}
	return r, true
}

// asksEmoji is glyph_walk's U+FE0F lookahead: the rune after the character
// asks for its emoji form.
func asksEmoji(runes []rune, i int) bool {
	return i+1 < len(runes) && runes[i+1] == 0xFE0F
}

// utf8Next is utf8_next: a malformed lead byte or a truncated / broken
// sequence is one U+FFFD per incomplete sequence, and overlong encodings
// decode as their scalar (where Go's decoder rejects them).
func utf8Next(s string, i *int) rune {
	c := s[*i]
	var cp rune
	var n int
	switch {
	case c < 0x80:
		cp, n = rune(c), 1
	case c&0xE0 == 0xC0:
		cp, n = rune(c&0x1F), 2
	case c&0xF0 == 0xE0:
		cp, n = rune(c&0x0F), 3
	case c&0xF8 == 0xF0:
		cp, n = rune(c&0x07), 4
	default:
		*i++
		return 0xFFFD
	}
	if *i+n > len(s) {
		*i = len(s)
		return 0xFFFD
	}
	for k := 1; k < n; k++ {
		cc := s[*i+k]
		if cc&0xC0 != 0x80 {
			*i += k
			return 0xFFFD
		}
		cp = cp<<6 | rune(cc&0x3F)
	}
	*i += n
	return cp
}

// runRunes decodes text with utf8Next.
func runRunes(text string) []rune {
	runes := make([]rune, 0, len(text))
	for i := 0; i < len(text); {
		runes = append(runes, utf8Next(text, &i))
	}
	return runes
}

// measureRun is the glyph_walk model: per-rune advances plus kerning,
// the walk pre-filter, and each face's synthetic-bold spacing, with the
// same fractional pen the drawing walks.
func measureRun(s *fontSlot, text string) float32 {
	return layoutAdvance(layoutRun(s, text))
}

// layoutAdvance is the floor of the pen after the last glyph.
func layoutAdvance(g []runGlyph) float32 {
	if len(g) == 0 {
		return 0
	}
	last := g[len(g)-1]
	return float32(math.Floor(float64(flt26(last.pen+last.adv)) + 0.5))
}

// layoutRun walks the run's glyphs once, recording each glyph's face and
// pen so measure, mask build and per-glyph atlases share one layout.
func layoutRun(s *fontSlot, text string) []runGlyph {
	runes := runRunes(text)
	rs := newRunScript(runes, s.flags)
	out := make([]runGlyph, 0, len(runes))
	pen := fixed.I(0)
	prev := rune(-1)
	var prevFace *fontFace
	for i, r := range runes {
		r, ok := walkRune(r)
		if !ok {
			continue
		}
		face := s.pick(r, rs, asksEmoji(runes, i))
		if prev >= 0 && face == prevFace { // glyph_walk kerns within a face only
			pen += kernAdvance(face, prev, r)
		}
		adv := s.advanceFor(face, r) + face.emboldenStep()
		out = append(out, runGlyph{r: r, face: face, pen: pen, adv: adv})
		pen += adv
		prev, prevFace = r, face
	}
	return out
}

func flt26(v fixed.Int26_6) float32 { return float32(v) / 64 }

// glyphAdvance is glyph_walk's advance: a rune the face lacks uses the
// .notdef glyph's advance (index 0), not zero.
func (s *fontSlot) glyphAdvance(r rune) fixed.Int26_6 {
	return s.advanceFor(s.faceFor(r), r)
}

func (s *fontSlot) advanceFor(f *fontFace, r rune) fixed.Int26_6 {
	if a, ok := f.face.GlyphAdvance(r); ok {
		return a
	}
	if f.sfnt != nil {
		if a, err := f.sfnt.GlyphAdvance(nil, 0, f.ppem, font.HintingNone); err == nil {
			return a
		}
	}
	return fixed.I(s.px / 2)
}

// notdefBox draws the box a degenerate .notdef (no outline at all) shows.
func (s *fontSlot) notdefBox(dst *image.Gray, x, baseline, adv fixed.Int26_6) {
	w := int(adv) - 2*64
	h := s.px * 3 / 4
	if w < 2 || h < 2 {
		return
	}
	bx := int(x)/64 + 1
	by := int(baseline)/64 - h
	rect := image.Rect(bx, by, bx+w, by+h)
	// a hollow rectangle, 1 px strokes
	for px := rect.Min.X; px < rect.Max.X; px++ {
		dst.SetGray(px, rect.Min.Y, color.Gray{255})
		dst.SetGray(px, rect.Max.Y-1, color.Gray{255})
	}
	for py := rect.Min.Y; py < rect.Max.Y; py++ {
		dst.SetGray(rect.Min.X, py, color.Gray{255})
		dst.SetGray(rect.Max.X-1, py, color.Gray{255})
	}
}

// TextNative is BUI_text_native: the software text engine is built in.
func TextNative() bool { return true }

// TextGeneration is BUI_text_generation: prepared runs stay valid
// while it is unchanged.
func TextGeneration() uint { return uint(gTextGen.Load()) }

// PrepareText is BUI_text_prepare: layout a string once so the drawing
// can run on several threads. nil means nothing to draw (whitespace).
// The width is returned even then.
func PrepareText(family string, flags int, size float32, text string) (run *TextRun, width float32) {
	if text == "" {
		return nil, 0
	}
	s := fontGet(family, flags, size)
	if s == nil {
		return nil, 0
	}
	e := runGet(s, text)
	e.mu.Lock()
	if !e.built {
		e.built = true
		if e.advance > 0 {
			e.build()
		}
	}
	e.mu.Unlock()
	if e.mask == nil {
		return nil, e.advance
	}
	return e, e.advance
}

// glyphMu serializes glyph loading: x/image's sfnt.Font caches loaded
// glyphs internally and is not safe for concurrent use.
var glyphMu sync.Mutex

// metrics computes the run mask layout: the ink bounds over every glyph
// (be_build grows above/below from the actual ink, not only face metrics),
// the side padding and the mask size.
func (e *TextRun) metrics() (pad, above, below, mw, mh int) {
	s := e.font
	above = s.ascent
	below = s.height - s.ascent
	for _, g := range e.layout {
		if bounds, _, ok := g.face.face.GlyphBounds(g.r); ok {
			if ga := ceil26(-bounds.Min.Y); ga > above {
				above = ga
			}
			if gd := ceil26(bounds.Max.Y); gd > below {
				below = gd
			}
		}
	}
	pad = 2 + s.px/4 // bearings / italic overhang
	mw = int(e.advance) + pad*2
	mh = above + below + 1
	return pad, above, below, mw, mh
}

// build is be_build: draw the run into its coverage mask in each glyph's
// own face's synthetic style, then the underline.
func (e *TextRun) build() {
	glyphMu.Lock()
	defer glyphMu.Unlock()
	s := e.font
	pad, above, _, mw, mh := e.metrics()

	dst := image.NewGray(image.Rect(0, 0, mw, mh))
	// the same fractional-pen walk as measureRun (glyph_walk): Glyph
	// rasterizes at the sub-pixel dot, as the C's quarter-pixel phases
	for _, g := range e.layout {
		dot := fixed.Point26_6{X: fixed.I(pad) + g.pen, Y: fixed.I(above)}
		dr, glyphMask, maskp, _, _ := g.face.face.Glyph(dot, g.r)
		if glyphMask != nil {
			// Glyph rasterizes the .notdef outline for a rune the face
			// lacks and reports ok=false: glyph_walk draws it, not a box
			blitGlyph(dst, glyphMask, maskp, dr, above, g.face)
		} else {
			s.notdefBox(dst, dot.X, fixed.I(above), s.advanceFor(g.face, g.r))
		}
	}

	mask := dst.Pix
	if s.flags&FontUnderline != 0 {
		t := s.px / 14
		if t < 1 {
			t = 1
		}
		y0 := above + (s.height-s.ascent)/2
		for y := y0; y < y0+t && y < mh; y++ {
			for x := pad; x < pad+int(e.advance) && x < mw; x++ {
				mask[y*mw+x] = 255
			}
		}
	}
	for _, c := range mask {
		if c != 0 {
			e.mask = mask
			e.mw, e.mh = mw, mh
			e.ox, e.oy = pad, above
			return
		}
	}
}

// blitGlyph composites one glyph as build_glyph: the smear of synthetic
// bold and the shear of synthetic italic are the glyph's own face's.
func blitGlyph(dst *image.Gray, mask image.Image, maskp image.Point, dr image.Rectangle, baseline int, face *fontFace) {
	mh := dst.Rect.Dy()
	gw, gh := dr.Dx(), dr.Dy()
	if gw <= 0 || gh <= 0 {
		return
	}
	smear := int(face.embolden + 0.5)
	shear := float32(0)
	if face.synth&FontItalic != 0 {
		shear = 0.2
	}
	for y := 0; y < gh; y++ {
		my := dr.Min.Y + y
		if my < 0 || my >= mh {
			continue
		}
		// shear about the baseline, splitting coverage between two pixels
		sh := float32(baseline-my) * shear
		si := int(math.Floor(float64(sh)))
		fr := int((sh - float32(si)) * 256)
		for x := 0; x < gw+smear; x++ {
			c := 0
			for j := 0; j <= smear; j++ {
				sx := x - j
				if sx >= 0 && sx < gw {
					if v := glyphCoverage(mask, maskp.X+sx, maskp.Y+y); v > c {
						c = v
					}
				}
			}
			if c == 0 {
				continue
			}
			mx := dr.Min.X + x + si
			hi := (c * fr) >> 8
			lo := c - hi
			addCoverage(dst, mx, my, lo)
			if hi != 0 {
				addCoverage(dst, mx+1, my, hi)
			}
		}
	}
}

// textGamma is Blender's blf_glyph_gamma: pow(c/256, 1/1.43)*256, the
// lift the C applies to every glyph bitmap before compositing.
var textGamma = func() [256]byte {
	var t [256]byte
	for i := 1; i < 256; i++ {
		t[i] = byte(255.0*math.Pow(float64(i)/255.0, 1.0/1.43) + 0.5)
	}
	return t
}()

func glyphCoverage(m image.Image, x, y int) int {
	if a, ok := m.(*image.Alpha); ok {
		if !image.Pt(x, y).In(a.Rect) {
			return 0
		}
		return int(textGamma[a.Pix[a.PixOffset(x, y)]])
	}
	if !image.Pt(x, y).In(m.Bounds()) {
		return 0
	}
	_, _, _, al := m.At(x, y).RGBA()
	return int(textGamma[al>>8])
}

func addCoverage(dst *image.Gray, x, y, c int) {
	if c <= 0 || x < 0 || y < 0 || x >= dst.Rect.Dx() || y >= dst.Rect.Dy() {
		return
	}
	i := y*dst.Stride + x
	if v := int(dst.Pix[i]) + c; v < 255 {
		dst.Pix[i] = byte(v)
	} else {
		dst.Pix[i] = 255
	}
}

// Mask returns a prepared run's coverage mask and layout (BUI_text_run_mask).
func (e *TextRun) Mask() (mask []byte, w, h, ox, ascent int, ok bool) {
	if e == nil || e.mask == nil {
		return nil, 0, 0, 0, 0, false
	}
	return e.mask, e.mw, e.mh, e.ox, e.oy, true
}

// Origin returns the mask origin Mask reports as ox, oy.
func (e *TextRun) Origin() (ox, oy int) {
	if e == nil {
		return 0, 0
	}
	return e.ox, e.oy
}

// Glyphs returns the run's per-glyph coverage masks for a glyph atlas.
// Each mask is cropped to the glyph's ink at its actual pen phase, so an
// atlas can cache and draw glyphs individually. nil means the run has no
// ink or cannot be split faithfully (underline is a run-level stroke, and
// overlapping ink composites additively under the run mask but not as
// source-over quads); the caller then falls back to Mask.
func (e *TextRun) Glyphs() []TextGlyph {
	if e == nil || e.font == nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.glyphReady {
		return e.glyphs
	}
	e.glyphReady = true
	if e.mask == nil || e.font.flags&FontUnderline != 0 {
		return nil
	}
	glyphMu.Lock()
	defer glyphMu.Unlock()
	pad, above, _, mw, mh := e.metrics()
	if mw <= 0 || mh <= 0 {
		return nil
	}
	scratch := image.NewGray(image.Rect(0, 0, mw, mh))
	s := e.font
	for _, g := range e.layout {
		clear(scratch.Pix)
		dot := fixed.Point26_6{X: fixed.I(pad) + g.pen, Y: fixed.I(above)}
		dr, glyphMask, maskp, _, _ := g.face.face.Glyph(dot, g.r)
		if glyphMask != nil {
			blitGlyph(scratch, glyphMask, maskp, dr, above, g.face)
		} else {
			s.notdefBox(scratch, dot.X, fixed.I(above), s.advanceFor(g.face, g.r))
		}
		x0, y0, x1, y1, ok := inkBounds(scratch)
		if !ok {
			continue
		}
		mask := make([]byte, (x1-x0)*(y1-y0))
		for y := y0; y < y1; y++ {
			copy(mask[(y-y0)*(x1-x0):], scratch.Pix[y*scratch.Stride+x0:y*scratch.Stride+x1])
		}
		e.glyphs = append(e.glyphs, TextGlyph{
			R: g.r, X: x0, Y: y0, W: x1 - x0, H: y1 - y0,
			Phase: int(g.pen) & 63, Mask: mask,
		})
	}
	if glyphsOverlap(e.glyphs) {
		e.glyphs = nil // additive run coverage, not source-over quads
	}
	return e.glyphs
}

// glyphsOverlap reports whether two glyph ink boxes intersect and both
// masks have ink in the shared region, so the run must keep its whole mask.
// Boxes that only touch or whose ink is disjoint stay splittable.
func glyphsOverlap(g []TextGlyph) bool {
	for i := 1; i < len(g); i++ {
		a := g[i]
		for j := 0; j < i; j++ {
			b := g[j]
			x0 := max(a.X, b.X)
			y0 := max(a.Y, b.Y)
			x1 := min(a.X+a.W, b.X+b.W)
			y1 := min(a.Y+a.H, b.Y+b.H)
			if x0 >= x1 || y0 >= y1 {
				continue
			}
			if masksShareInk(a, b, x0, y0, x1, y1) {
				return true
			}
		}
	}
	return false
}

// masksShareInk reports one pixel with nonzero coverage in both glyph masks.
func masksShareInk(a, b TextGlyph, x0, y0, x1, y1 int) bool {
	for y := y0; y < y1; y++ {
		ar := a.Mask[(y-a.Y)*a.W+(x0-a.X) : (y-a.Y)*a.W+(x1-a.X)]
		br := b.Mask[(y-b.Y)*b.W+(x0-b.X) : (y-b.Y)*b.W+(x1-b.X)]
		for k, av := range ar {
			if av != 0 && br[k] != 0 {
				return true
			}
		}
	}
	return false
}

// inkBounds returns the tight bounds of non-zero coverage, if any.
func inkBounds(img *image.Gray) (x0, y0, x1, y1 int, ok bool) {
	x0, y0 = img.Rect.Max.X, img.Rect.Max.Y
	x1, y1 = img.Rect.Min.X, img.Rect.Min.Y
	for y := 0; y < img.Rect.Dy(); y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+img.Rect.Dx()]
		for x, v := range row {
			if v == 0 {
				continue
			}
			x0, y0 = min(x0, x), min(y0, y)
			x1, y1 = max(x1, x+1), max(y1, y+1)
		}
	}
	return x0, y0, x1, y1, x1 > x0 && y1 > y0
}

// SetFont sets the family (a CSS list "A, B, C") and flags DrawText
// uses (BUI_raster_set_font).
func (r *Raster) SetFont(family string, flags int) {
	r.fontFamily = family
	r.fontFlags = flags
	if r.sink != nil && r.sink.Font != nil {
		r.sink.Font(family, flags)
	}
}

// DrawText draws a string at the baseline x, y (BUI_raster_text).
func (r *Raster) DrawText(x, y float32, text string, size float32, rgba [4]float32) bool {
	if text == "" {
		return true
	}
	if r.sink != nil {
		r.streamText(x, y, text, size, rgba)
		return true
	}
	if fontGet(r.fontFamily, r.fontFlags, size) == nil {
		return false
	}
	run, _ := PrepareText(r.fontFamily, r.fontFlags, size, text)
	if run != nil {
		r.DrawTextRun(x, y, run, rgba)
	}
	return true
}

// DrawTextRun draws a prepared run at the baseline x, y
// (BUI_raster_text_run).
func (r *Raster) DrawTextRun(x, y float32, run *TextRun, rgba [4]float32) {
	if r.sink != nil {
		if run != nil && run.font != nil {
			r.streamText(x, y, run.text, float32(run.font.px), rgba)
		}
		return
	}
	r.drawTextRunKeep(x, y, run, rgba, r.alpha != 0)
}

func (r *Raster) drawTextRunKeep(x, y float32, run *TextRun, rgba [4]float32, keep bool) {
	p := paintFrom(keepAlpha(keep), rgba)
	if run == nil || run.mask == nil || p.a <= 0 {
		return
	}
	dx := int(floorf(x+0.5)) - run.ox
	dy := int(floorf(y+0.5)) - run.oy
	x0, x1 := clampi(dx, r.cx0, r.cx1), clampi(dx+run.mw, r.cx0, r.cx1)
	y0, y1 := clampi(dy, r.cy0, r.cy1), clampi(dy+run.mh, r.cy0, r.cy1)
	for py := y0; py < y1; py++ {
		row := r.pix[py*r.w : py*r.w+r.w]
		midx := (py-dy)*run.mw - dx
		for px := x0; px < x1; px++ {
			cov := uint32(run.mask[midx+px])
			if cov == 0 {
				continue
			}
			fac := (uint32(p.a) * (cov + (cov >> 7))) >> 8
			if fac >= 256 {
				row[px] = p.rgb
			} else if fac > 0 {
				row[px] = blend(row[px], p.rgb, fac, keep)
			}
		}
	}
}

// MeasureText is BUI_text_measure: the advance width of a string.
func MeasureText(family string, flags int, size float32, text string) (width float32, ok bool) {
	if text == "" {
		return 0, true
	}
	s := fontGet(family, flags, size)
	if s == nil {
		return 0, false
	}
	return runGet(s, text).advance, true
}

// TextVMetrics is BUI_text_vmetrics: the vertical metrics, in em, of
// the face a family draws with (the OS/2 windows metrics where present).
func TextVMetrics(family string, flags int) (ascent, descent, gap float32, ok bool) {
	s := fontGet(family, flags, 64)
	if s == nil || s.primary == nil {
		return 0, 0, 0, false
	}
	f := s.primary
	m := f.face.Metrics()
	if f.data != nil && f.sfnt != nil {
		if ta, td, tg, wa, wd, ok2 := os2Metrics(f.data, f.index); ok2 {
			upem := float32(f.sfnt.UnitsPerEm())
			if upem > 0 {
				a, d := ta, -td
				if wa > 0 || wd > 0 {
					a, d = wa, wd
				}
				return float32(a) / upem, float32(d) / upem, float32(tg) / upem, true
			}
		}
	}
	px := flt26(f.ppem)
	return flt26(m.Ascent) / px, flt26(m.Descent) / px,
		flt26(m.Height-m.Ascent-m.Descent) / px, true
}

// faceVmetrics is face_init's GDI metrics: OS/2's Windows ascent/descent,
// or its typo metrics when those are zero, else the face's own.
func faceVmetrics(f *fontFace) (ascent, height int) {
	if f == nil {
		return 0, 0
	}
	px := float64(f.ppem) / 64
	if f.data != nil && f.sfnt != nil {
		if ta, td, _, wa, wd, ok := os2Metrics(f.data, f.index); ok {
			upem := float64(f.sfnt.UnitsPerEm())
			if upem > 0 {
				a, d := ta, td
				if wa > 0 || wd > 0 {
					a, d = wa, -wd
				}
				asc := int(math.Ceil(float64(a)*px/upem - 0.01))
				des := int(math.Ceil(float64(-d)*px/upem - 0.01))
				return asc, asc + des
			}
		}
	}
	m := f.face.Metrics()
	a := ceil26(m.Ascent)
	return a, a + ceil26(m.Descent)
}

// os2Metrics reads OS/2's typo metrics (+68/+70/+72) and Windows
// ascent/descent (+74/+76), as stbtt_GetFontVMetricsOS2 and face_init do.
func os2Metrics(data []byte, index int) (typoAsc, typoDesc, typoGap, winAsc, winDesc int, ok bool) {
	r := bytes.NewReader(data)
	offsets := fontFaceOffsets(r)
	if index < 0 || index >= len(offsets) {
		return 0, 0, 0, 0, 0, false
	}
	off := int64(offsets[index])
	hdr := readAt(r, off, 12)
	if hdr == nil {
		return 0, 0, 0, 0, 0, false
	}
	nt := int(be16(hdr[4:]))
	if nt == 0 || nt > 64 {
		return 0, 0, 0, 0, 0, false
	}
	dir := readAt(r, off+12, nt*16)
	if dir == nil {
		return 0, 0, 0, 0, 0, false
	}
	for k := 0; k < nt; k++ {
		t := dir[k*16:]
		if string(t[:4]) != "OS/2" {
			continue
		}
		n := int(be32(t[12:]))
		if n > 78 {
			n = 78
		}
		if n < 74 {
			return 0, 0, 0, 0, 0, false
		}
		buf := readAt(r, int64(be32(t[8:])), n)
		if buf == nil {
			return 0, 0, 0, 0, 0, false
		}
		ta := int(int16(be16(buf[68:])))
		td := int(int16(be16(buf[70:])))
		tg := int(int16(be16(buf[72:])))
		if n >= 78 {
			return ta, td, tg, int(be16(buf[74:])), int(be16(buf[76:])), true
		}
		return ta, td, tg, 0, 0, true
	}
	return 0, 0, 0, 0, 0, false
}
