// The text engine: font slots, the run cache, coverage masks, measure
// and vmetrics. A port of the text API of upstream gpu_raster.c (the
// FontSlot/run design) over x/image/font/opentype, per the substitution
// policy: FreeType/stb_truetype became Go's sfnt, the default face is
// the same embedded Inter font bytes.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"slices"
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
func DefaultFont() ([]byte, error) {
	return textAssets.ReadFile("assets/inter-variable.ttf")
}

// Font flags, BUI_FONT_*.
const (
	FontBold      = 1 << 0
	FontItalic    = 1 << 1
	FontUnderline = 1 << 2
	FontShadow    = 1 << 3 // Blur the coverage mask for Blender text shadows.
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
	r := newRegistered(family, flags, slices.Clone(data)) // the C copies too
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
	hinter    *PixelFont
	hintReady bool
	face      font.Face
	sfnt      *opentype.Font
	ppem      fixed.Int26_6
	data      []byte // the font bytes (OS/2 metrics)
	path      string // the file of an installed face ("" for registered)
	index     int    // face in a collection
	have      int    // BOLD / ITALIC the face really has
	kern      bool   // the face has a legacy kern table (stbtt's only kerning)
	synth     int    // BOLD / ITALIC requested but absent
	embolden  float32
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

var (
	gSlotsMu sync.Mutex
	gSlots   atomic.Pointer[[]*fontSlot] // copy-on-write, lock-free reads
)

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
		if src := envFont(); src != nil {
			return []*fontSource{src}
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

	if needsSystemIndex(family) {
		warmFontIndex() // read the folders meanwhile, off this thread
	}

	for name := range strings.SplitSeq(family, ",") {
		name = strings.Trim(name, " \t\"'")
		if name == "" { // list_entry("") is -1
			continue
		}

		if src := resolveFamily(name, style); src != nil && !seen(src) {
			out = append(out, src)
		}
	}

	if len(out) == 0 {
		if r := interFont(); r != nil {
			out = append(out, &fontSource{reg: r})
		}
	}

	return out
}

func envFont() *fontSource {
	if env := os.Getenv("BUI_FONT"); env != "" {
		src := &fontSource{path: env}
		if sourceFont(src) != nil {
			return src
		}
	}

	return nil
}

func resolveFamily(name string, style int) *fontSource {
	// step 1: a registered face of that family wins, even a keyword
	if r := registeredNamed(name, style); r != nil {
		return &fontSource{family: r.family, flags: r.flags, reg: r}
	}

	// step 3: an installed named family (not a keyword)
	if !familyKeyword(name) {
		if src := installedFamily(name, style); src != nil {
			return src
		}
	} else if src := genericSource(name, style); src != nil { // mono/serif
		return src
	}

	if isFam0Family(name) {
		if src := envFont(); src != nil {
			return src
		}
	}
	if familyKeyword(name) {
		if r := interFont(); r != nil {
			return &fontSource{family: name, reg: r}
		}
	}

	return nil
}

func installedFamily(name string, style int) *fontSource {
	if isFontFilePath(name) { // face_lookup step 2
		src := &fontSource{path: name}
		if sourceFont(src) != nil {
			return src
		}
	}
	if path, index, have, ok := fontNamed(name, style); ok {
		return &fontSource{family: name, flags: have, path: path, index: index}
	}

	return familyFileProbe(name)
}

// needsSystemIndex reports whether any entry of the list may come from an
// installed font (neither generic nor registered).
func needsSystemIndex(family string) bool {
	for name := range strings.SplitSeq(family, ",") {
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

	return slices.Clone(gRegistered)
}

// registeredNamed is face_lookup's registered pass: the exact style, then
// any style of the family.
func registeredNamed(name string, style int) *registeredFont {
	regs := registeredSnapshot()
	for pass := range 2 {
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

const (
	familyKeywordsMono  = "|mono|monospace|ui-monospace|tkfixedfont|"
	familyKeywordsSerif = "|serif|ui-serif|"
)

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
	px := min(max(int(size+0.5), 1), 512)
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
	primary, chosen := primaryFace(list, px, style)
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

func slotCount() int {
	return len(slotsSnapshot())
}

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

func primaryFace(list []*fontSource, px, style int) (*fontFace, *fontSource) {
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

	return primary, chosen
}
