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

// DefaultFont returns the embedded variable Inter font.
func DefaultFont() ([]byte, error) {
	return textAssets.ReadFile("assets/inter-variable.ttf")
}

// Font flags select text styles and language preferences.
const (
	FontBold      = 1 << 0
	FontItalic    = 1 << 1
	FontUnderline = 1 << 2
	FontShadow    = 1 << 3 // Blur the coverage mask for text shadows.
	// Select Japanese or Korean forms for Han characters.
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

// fontSource holds a registered or installed face and its intrinsic style flags.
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

// AddFont registers a copy of a TrueType or OpenType font under a family name and style flags.
func AddFont(family string, flags int, data []byte) error {
	r := newRegistered(family, flags, slices.Clone(data))
	if r == nil {
		return fmt.Errorf("%w: %q", ErrBadFont, family)
	}
	cacheMu.Lock()
	gRegistered = append(gRegistered, r)
	cacheMu.Unlock()
	flushFontCaches() // A newly registered face may replace a cached fallback.

	return nil
}

// fontFace tracks synthetic styles separately so each fallback uses its own weight and slant.
type fontFace struct {
	hinter    *PixelFont
	hintReady bool
	face      font.Face
	sfnt      *opentype.Font
	ppem      fixed.Int26_6
	data      []byte // the font bytes (OS/2 metrics)
	path      string // the file of an installed face ("" for registered)
	index     int    // face in a collection
	have      int    // Intrinsic bold and italic styles.
	kern      bool   // Whether the face has a legacy kern table.
	synth     int    // Requested styles missing from the face.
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
	synth     int // Styles missing from the primary face.
	embolden  float32
}

const (
	maxFallbacks = 8
	maxFontSlots = 240
	maxRuns      = 8192
	maxRunFill   = 6000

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

// resolveFonts prefers registered faces, skips unresolved names and uses later faces as per-glyph fallbacks.
func resolveFonts(family string, flags int) []*fontSource {
	style := flags & (FontBold | FontItalic)
	if strings.Trim(family, " \t\"'") == "" { // The empty family selects the default face.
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
		if name == "" {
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
	// Registered faces take priority even for keywords.
	if r := registeredNamed(name, style); r != nil {
		return &fontSource{family: r.family, flags: r.flags, reg: r}
	}

	// Look up installed families only for non-keywords.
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
	if isFontFilePath(name) {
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

// registeredNamed prefers a matching style but accepts another style of the same family.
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

// isFontFilePath recognizes font paths by suffix.
func isFontFilePath(name string) bool {
	if len(name) <= 4 {
		return false
	}
	ext := strings.ToLower(name[len(name)-4:])

	return ext == ".ttf" || ext == ".otf" || ext == ".ttc"
}

// familyListed checks for a complete name in a pipe-delimited list.
func familyListed(names, name string) bool {
	return strings.Contains(names, "|"+strings.ToLower(name)+"|")
}

const familyKeywordsSans = "|sans|sans-serif|ui-sans-serif|inter|system-ui|tkdefaultfont|tktextfont|tkheadingfont|" +
	"tkcaptionfont|tkmenufont|tksmallcaptionfont|tkiconfont|tktooltipfont|"

const (
	familyKeywordsMono  = "|mono|monospace|ui-monospace|tkfixedfont|"
	familyKeywordsSerif = "|serif|ui-serif|"
)

// isGenericFamily recognizes names for the default face.
func isGenericFamily(name string) bool {
	return name == "" || familyListed(familyKeywordsSans, name)
}

// familyKeyword recognizes generic, monospace and serif substitutes.
func familyKeyword(name string) bool {
	return isGenericFamily(name) || familyListed(familyKeywordsMono+familyKeywordsSerif, name)
}

// isFam0Family identifies default face substitutes overridden by BUI_FONT.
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
	if slotCount() >= maxFontSlots {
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
	for _, src := range list {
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

// sourceFace caches faces by file, face index, style and pixel size.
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

// flushFontCaches clears resolved slots, prepared runs and face lookup caches.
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
	// Use the first face that loads.
	var primary *fontFace
	var chosen *fontSource

	for _, src := range list {
		if primary = sourceFace(src, px, style); primary != nil {
			chosen = src
			break
		}
	}
	if primary == nil { // Fall back to the default face if none load.
		if r := interFont(); r != nil {
			primary = sourceFace(&fontSource{reg: r}, px, style)
		}
	}

	return primary, chosen
}
