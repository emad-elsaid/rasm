// SPDX-License-Identifier: GPL-3.0-or-later

// Package text measures and rasterizes text with renderer-independent font caches.
package text

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
	"unsafe"

	"github.com/go-text/typesetting/bidi"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:generate go run ../scripts/asset.go -- inter.go interData=assets/inter-variable.ttf interLicense=assets/Inter-LICENSE.txt
//go:generate go run ../scripts/asset.go -- bundled.go notoSansArabic=assets/NotoSansArabic-Regular.ttf notoSansArabicLicense=assets/NotoSansArabic-LICENSE.txt

// DefaultFont returns a private copy of the embedded variable Inter font.
func DefaultFont() ([]byte, error) {
	return []byte(interData), nil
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
	FontLTR   = 1 << 6
	FontRTL   = 1 << 7
)

// ErrBadFont is returned when AddFont cannot parse the bytes.
const ErrBadFont sentinel = "bad font"

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}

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

// Resources owns a font registry, installed font index and bounded caches safe for concurrent use.
type Resources struct {
	mu          sync.RWMutex
	registered  []*registeredFont
	inter       *registeredFont
	bundled     []*registeredFont
	shapeMu     sync.Mutex
	generation  atomic.Pointer[Generation]
	slots       *textCache[slotKey, *fontSlot]
	faces       *textCache[faceKey, *fontFace]
	parsedFonts *textCache[fontKey, *parsedFont]
	fontData    *textCache[string, []byte]
	runs        *textCache[layoutKey, *Run]
	widths      widthCache
	foundFiles  *textCache[string, string]
	groupStyles *textCache[string, int]
	glyphMu     sync.Mutex
	rasters     sync.Pool
	indexMu     sync.Mutex
	indexGen    uint
	index       *fontIndex
	indexWait   chan struct{}
	dirs        []string
}

// NewResources creates an independent font registry and text caches.
func NewResources() *Resources {
	tr := &Resources{}
	tr.generation.Store(new(Generation))

	tr.slots = newTextCache[slotKey, *fontSlot](tr, 1<<20)
	tr.faces = newTextCache[faceKey, *fontFace](tr, 2<<20)
	tr.parsedFonts = newTextCache[fontKey, *parsedFont](tr, 128<<20)
	tr.fontData = newTextCache[string, []byte](tr, 128<<20)
	tr.foundFiles = newTextCache[string, string](tr, 1<<20)
	tr.groupStyles = newTextCache[string, int](tr, 1<<20)

	tr.widths.budget = tr.slots.budget
	tr.runs = newTextCache[layoutKey, *Run](tr, defaultRunBudget-tr.widths.budget)

	return tr
}

// AddFont registers a copy of a TrueType or OpenType font under a family name and style flags.
func (tr *Resources) AddFont(family string, flags int, data []byte) error {
	r := newRegistered(family, flags, slices.Clone(data))
	if r == nil {
		return fmt.Errorf("%w: %q", ErrBadFont, family)
	}

	tr.mu.Lock()

	tr.registered = append(tr.registered, r)
	tr.mu.Unlock()
	tr.flushFontCaches() // A newly registered face may replace a cached fallback.

	return nil
}

// SetTextCacheBudgets adjusts installed font and shaped run byte budgets; negative keeps the current value.
func (tr *Resources) SetTextCacheBudgets(fontBytes, runBytes int64) {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	if fontBytes >= 0 {
		tr.fontData.setBudgetLocked(fontBytes)
		tr.parsedFonts.setBudgetLocked(fontBytes)
		tr.pruneFontCaches()
	}

	if runBytes >= 0 {
		tr.widths.reset()

		tr.widths.budget = min(tr.slots.budget, runBytes/2)
		tr.runs.setBudgetLocked(runBytes - tr.widths.budget)
	}
}

// TextFontDir returns the directory at search index i, starting with RASM_FONT_DIR when set.
func (tr *Resources) TextFontDir(i int) (dir string, ok bool) {
	dirs := tr.fontDirs()
	if i < 0 || i >= len(dirs) {
		return "", false
	}

	return dirs[i], true
}

// FontIndexReady reports whether the installed families are indexed.
func (tr *Resources) FontIndexReady() bool {
	tr.indexMu.Lock()
	defer tr.indexMu.Unlock()

	return tr.index != nil
}

// RescanFonts clears cached fonts and resolved faces so the next lookup scans the directories again.
func (tr *Resources) RescanFonts() {
	tr.resetFontIndex()
	tr.flushFontCaches()
}

// TextGeneration changes when a font is registered or the installed index is reset.
func (tr *Resources) TextGeneration() *Generation {
	return tr.generation.Load()
}

// PrepareText lays out text for concurrent drawing and returns its width even when whitespace produces a nil run.
func (tr *Resources) PrepareText(
	family string,
	flags int,
	size float32,
	text string,
) (run *Run, width float32) {
	if text == "" {
		return nil, 0
	}

	s := tr.fontGet(family, flags, size)
	if s == nil {
		return nil, 0
	}

	e := runGet(s, text)
	e.prepare()

	if e.mask == nil {
		return nil, e.advance
	}

	return e, e.advance
}

// MeasureText returns the advance width of a string.
func (tr *Resources) MeasureText(family string, flags int, size float32, text string) (width float32, ok bool) {
	if text == "" {
		return 0, true
	}

	s := tr.fontGet(family, flags, size)
	if s == nil {
		return 0, false
	}

	return tr.widths.measure(s, text), true
}

// Layout resolves a single line without allocating its coverage mask.
func (tr *Resources) Layout(family string, flags int, size float32, content string) *Run {
	s := tr.fontGet(family, flags, size)
	if s == nil {
		return nil
	}

	return runGet(s, content)
}

// LayoutFragment shapes a directional style range with the surrounding line as joining context.
func (tr *Resources) LayoutFragment(family string, flags int, size float32, line string, start, end int) *Run {
	if start < 0 || start >= end || end > len(line) {
		return nil
	}

	slot := tr.fontGet(family, flags, size)
	if slot == nil {
		return nil
	}

	left, right := start, end
	for range 5 {
		_, before := utf8.DecodeLastRuneInString(line[:left])
		_, after := utf8.DecodeRuneInString(line[right:])

		left -= before

		right += after
	}

	offset := utf8.RuneCountInString(line[left:start])
	run := bidi.Run{Start: offset, End: offset + utf8.RuneCountInString(line[start:end])}

	if flags&FontRTL != 0 {
		run.Level = 1
	}

	return contextualRun(slot, line[start:end], runRunes(line[left:right]), []bidi.Run{run}, offset)
}

// TextVMetrics returns the resolved face's vertical metrics in em units, preferring OS/2 Windows metrics.
func (tr *Resources) TextVMetrics(family string, flags int) (ascent, descent, gap float32, ok bool) {
	s := tr.fontGet(family, flags, 64)
	if s == nil || s.primary == nil {
		return 0, 0, 0, false
	}

	f := s.primary
	m := f.face.Metrics()

	if a, d, g, units := faceUnits(f); units > 0 {
		upem := float32(units)

		return float32(a) / upem, float32(d) / upem, float32(g) / upem, true
	}

	px := flt26(f.ppem)

	return flt26(m.Ascent) / px, flt26(m.Descent) / px,
		flt26(m.Height-m.Ascent-m.Descent) / px, true
}

func (tr *Resources) interFont() *registeredFont {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	if tr.inter == nil {
		// Keep the license in binaries that bundle the face.
		runtime.KeepAlive(interLicense)

		// The bundled font is parsed by sourceFont; both parsers borrow read-only bytes.
		data := unsafe.Slice(unsafe.StringData(interData), len(interData))

		tr.inter = &registeredFont{src: data}
	}

	return tr.inter
}

func newRegistered(family string, flags int, data []byte) *registeredFont {
	if _, err := opentype.Parse(data); err != nil {
		return nil
	}

	return &registeredFont{src: data, family: family, flags: flags & (FontBold | FontItalic)}
}

// fontFace tracks synthetic styles separately so each fallback uses its own weight and slant.
type fontFace struct {
	vertical  [utf8.RuneSelf][2]fixed.Int26_6
	shape     *shapeFont
	ascii     *asciiMetrics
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
	owner     *Resources
	identity  *uint64
	family    string
	flags     int
	px        int
	primary   *fontFace
	fallbacks []*fontFace // the rest of the CSS list, in order
	ascent    int
	height    int
	synth     int // Styles missing from the primary face.
	embolden  float32
}

type slotKey struct {
	family    string
	px, flags int
}

func (s *fontSlot) backingBytes() int64 {
	return int64(len(s.family)) + 8*int64(cap(s.fallbacks))
}

// resolveFonts prefers registered faces, skips unresolved names and uses later faces as per-glyph fallbacks.
func (tr *Resources) resolveFonts(family string, flags int) []*fontSource {
	style := flags & (FontBold | FontItalic)
	if strings.Trim(family, " \t\"'") == "" { // The empty family selects the default face.
		if r := tr.registeredNamed("", style); r != nil {
			return []*fontSource{{family: r.family, flags: r.flags, reg: r}}
		}

		if src := tr.envFont(); src != nil {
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

	if tr.needsSystemIndex(family) {
		tr.warmFontIndex() // read the folders meanwhile, off this thread
	}

	for name := range strings.SplitSeq(family, ",") {
		name = strings.Trim(name, " \t\"'")
		if name == "" {
			continue
		}

		if src := tr.resolveFamily(name, style); src != nil && !seen(src) {
			out = append(out, src)
		}
	}

	if len(out) == 0 {
		if r := tr.interFont(); r != nil {
			out = append(out, &fontSource{reg: r})
		}
	}

	return out
}

func (tr *Resources) envFont() *fontSource {
	if env := os.Getenv("RASM_FONT"); env != "" {
		src := &fontSource{path: env}
		if tr.sourceFont(src) != nil {
			return src
		}
	}

	return nil
}

func (tr *Resources) resolveFamily(name string, style int) *fontSource {
	// Registered faces take priority even for keywords.
	if r := tr.registeredNamed(name, style); r != nil {
		return &fontSource{family: r.family, flags: r.flags, reg: r}
	}

	// Look up installed families only for non-keywords.
	if !familyKeyword(name) {
		if src := tr.installedFamily(name, style); src != nil {
			return src
		}
	} else if src := tr.genericSource(name, style); src != nil { // mono/serif
		return src
	}

	if isFam0Family(name) {
		if src := tr.envFont(); src != nil {
			return src
		}
	}

	if familyKeyword(name) {
		if r := tr.interFont(); r != nil {
			return &fontSource{family: name, reg: r}
		}
	}

	return nil
}

func (tr *Resources) installedFamily(name string, style int) *fontSource {
	if isFontFilePath(name) {
		src := &fontSource{path: strings.Clone(name)}
		if tr.sourceFont(src) != nil {
			return src
		}
	}

	if path, index, have, ok := tr.fontNamed(name, style); ok {
		return &fontSource{family: name, flags: have, path: path, index: index}
	}

	return tr.familyFileProbe(name)
}

// needsSystemIndex reports whether any entry of the list may come from an
// installed font (neither generic nor registered).
func (tr *Resources) needsSystemIndex(family string) bool {
	for name := range strings.SplitSeq(family, ",") {
		name = strings.Trim(name, " \t\"'")
		if name == "" || isGenericFamily(name) {
			continue
		}

		registered := false

		for _, r := range tr.registeredSnapshot() {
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
func (tr *Resources) registeredSnapshot() []*registeredFont {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	return slices.Clone(tr.registered)
}

// registeredNamed prefers a matching style but accepts another style of the same family.
func (tr *Resources) registeredNamed(name string, style int) *registeredFont {
	regs := tr.registeredSnapshot()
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

// isFam0Family identifies default face substitutes overridden by RASM_FONT.
func isFam0Family(name string) bool {
	if familyListed(familyKeywordsSans, name) {
		return true
	}

	return familyListed("|segoe ui|helvetica|arial|dejavu sans|liberation sans|noto sans|", name)
}

func (tr *Resources) openSlot(family string, flags int, size float32) *fontSlot {
	if !(size >= -math.MaxFloat32 && size < 1<<25) {
		return nil
	}

	px := int(float64(max(size, 1)) + 0.5)

	if family == "TkDefaultFont" {
		family = ""
	}

	key := slotKey{family, px, flags}
	if entry := tr.slots.latest(key); entry != nil {
		return entry.value
	}

	return tr.loadSlot(key)
}

func (tr *Resources) loadSlot(key slotKey) *fontSlot {
	if s, ok := tr.slots.lookup(key); ok {
		return s
	}

	family, px, flags := key.family, key.px, key.flags
	generation := tr.generation.Load()

	key.family = strings.Clone(family)

	list := tr.resolveFonts(key.family, flags)

	if len(list) == 0 {
		return nil
	}

	style := flags & (FontBold | FontItalic)
	primary, chosen := tr.primaryFace(list, px, style)

	if primary == nil {
		return nil
	}

	seed := widthHash(uint64(int64(px)&math.MaxUint32)<<32|uint64(int64(flags)&math.MaxUint32), family)

	s := &fontSlot{
		owner:    tr,
		identity: &seed,
		family:   key.family,
		flags:    flags,
		px:       px,
		primary:  primary,
		synth:    primary.synth,
		embolden: primary.embolden,
	}

	s.addFallbacks(list, chosen, style)

	s.ascent, s.height = faceVmetrics(primary)

	return tr.slots.putCurrent(key, s, 128+s.backingBytes(), generation)
}

func (s *fontSlot) addFallbacks(list []*fontSource, chosen *fontSource, style int) {
	for _, src := range list {
		if src == chosen {
			continue
		}

		if f := s.owner.sourceFace(src, s.px, style); f != nil {
			s.fallbacks = append(s.fallbacks, f)
		}
	}
}

func (tr *Resources) slotCount() int {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	return len(tr.slots.items)
}

// sourceFace caches faces by file, face index, style and pixel size.
func (tr *Resources) sourceFace(src *fontSource, px, style int) *fontFace {
	key := faceKey{fontKey: fontKey{src.reg, src.path, src.index}, px: px, style: style, have: src.flags}
	if have, ok := tr.faces.get(key); ok {
		return have
	}

	generation := tr.generation.Load()
	parsed := tr.parseFont(key.fontKey)

	if parsed == nil {
		return nil
	}

	face, err := opentype.NewFace(parsed.font, &opentype.FaceOptions{Size: float64(key.px), DPI: 72})
	if err != nil {
		return nil
	}

	f := &fontFace{
		shape: &parsed.shape,
		ascii: &parsed.ascii,
		face:  face,
		sfnt:  parsed.font,
		ppem:  fixed.I(key.px),
		data:  parsed.data,
		kern:  parsed.kern,
		path:  key.path,
		index: key.index,
		have:  key.have,
		synth: key.style &^ key.have,
	}

	if f.synth&FontBold != 0 {
		if px < 24 {
			f.embolden = 1
		} else {
			f.embolden = float32(px) / 24
		}
	}

	return tr.faces.putCurrent(key, f, 1024+int64(unsafe.Sizeof(f.vertical))+int64(len(key.path)), generation)
}

type faceKey struct {
	fontKey
	px    int
	style int
	have  int
}

type fontKey struct {
	reg   *registeredFont
	path  string
	index int
}

type parsedFont struct {
	shape shapeFont
	ascii asciiMetrics
	font  *opentype.Font
	data  []byte
	kern  bool
	path  string
}

// sourceFont parses the font file or registered bytes once (face index in
// a collection).
func (tr *Resources) sourceFont(src *fontSource) *parsedFont {
	return tr.parseFont(fontKey{src.reg, src.path, src.index})
}

func (tr *Resources) parseFont(key fontKey) *parsedFont {
	if have, ok := tr.parsedFonts.get(key); ok {
		return have
	}

	var data []byte

	if key.reg != nil {
		data = key.reg.src
	} else {
		data = tr.fontPathData(key.path)
	}

	if data == nil {
		return nil
	}

	col, err := opentype.ParseCollection(data)
	if err != nil {
		return nil
	}

	f, err := col.Font(key.index)
	if err != nil {
		return nil
	}

	parsed := &parsedFont{font: f, data: data, path: key.path}

	parsed.kern, parsed.shape.color = fontTables(data, key.index)
	parsed.ascii.load(f)

	return tr.parsedFonts.put(key, parsed, int64(len(data))+int64(unsafe.Sizeof(parsed.ascii)))
}

func (tr *Resources) pruneFontCaches() {
	tr.widths.reset()
	tr.parsedFonts.prune()
	tr.faces.prune()
	tr.slots.prune()
	tr.runs.prune()
}

// fontPathData reads an installed font file once (installed files are read
// whole: opentype's faces hold the bytes).
func (tr *Resources) fontPathData(path string) []byte {
	if d, ok := tr.fontData.get(path); ok {
		return d
	}

	generation := tr.generation.Load()
	st, err := os.Stat(path)

	if err != nil || !st.Mode().IsRegular() || st.Size() > 256<<20 {
		return nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil
	}

	defer func() { _ = f.Close() }()

	d := make([]byte, int(st.Size()))
	if _, err := io.ReadFull(f, d); err != nil {
		return nil
	}

	tr.mu.Lock()
	defer tr.mu.Unlock()

	if generation != tr.generation.Load() {
		return d
	}

	d, evicted := tr.fontData.putLocked(path, d, int64(len(path))+int64(cap(d)))
	if evicted {
		tr.pruneFontCaches()
	}

	return d
}

// Check backing identity under tr.mu so an old load cannot pin a replaced file.
func (tr *Resources) fontResident(path string, data []byte) bool {
	if path == "" {
		return true
	}

	cached := tr.fontData.peekLocked(path)

	return len(data) != 0 && len(cached) != 0 && &cached[0] == &data[0]
}

func (f *parsedFont) fontsResident(tr *Resources) bool {
	return tr.fontResident(f.path, f.data)
}

func (f *fontFace) fontsResident(tr *Resources) bool {
	return tr.fontResident(f.path, f.data)
}

func (f *fontFace) hinted(r rune) *PixelFont {
	if !f.hintReady {
		f.hintReady = true
		if f.index == 0 && len(f.data) >= 4 && string(f.data[:4]) == "\x00\x01\x00\x00" {
			f.hinter, _ = NewPixelFont(f.data)
		}
	}

	h := f.hinter
	if h == nil || h.glyph.Load(h.face, f.ppem, h.face.Index(r), font.HintingFull) != nil {
		return nil
	}

	return h
}

// Scale in 64 bits because sfnt multiplies font units by ppem before dividing.
func (f *fontFace) scaled(v fixed.Int26_6) fixed.Int26_6 {
	units := int64(f.sfnt.UnitsPerEm())
	n := int64(v) * int64(f.ppem)

	if n < 0 {
		n -= units / 2
	} else {
		n += units / 2
	}

	return fixed.Int26_6(max(math.MinInt32, min(math.MaxInt32, n/units)))
}

func (s *fontSlot) fontsResident(tr *Resources) bool {
	if !s.primary.fontsResident(tr) {
		return false
	}

	for _, f := range s.fallbacks {
		if !f.fontsResident(tr) {
			return false
		}
	}

	return true
}

// faceFor checks the primary face before list fallbacks without run-level script hints.
func (s *fontSlot) faceFor(r rune) *fontFace {
	return s.pick(r, nil, false)
}

// pick prefers emoji for U+FE0F and falls back through the list and system fonts to the primary missing glyph.
func (s *fontSlot) pick(r rune, rs *runScript, emoji bool) *fontFace {
	if s.primary == nil {
		return nil
	}

	// Control codes keep the primary face's missing glyph.
	if r <= ' ' || (!emoji && hasGlyph(s.primary, r)) {
		return s.primary
	}

	style := s.flags & (FontBold | FontItalic)
	if emoji {
		if s.primary.shape.color && hasGlyph(s.primary, r) {
			return s.primary
		}

		for _, f := range s.fallbacks {
			if f.shape.color && hasGlyph(f, r) {
				return f
			}
		}

		if f := s.owner.groupFind(fallbackEmoji, style, r, s.px, rs); f != nil {
			return f
		}
	}

	for _, f := range s.fallbacks {
		if hasGlyph(f, r) {
			return f
		}
	}

	if rs != nil {
		if f := rs.bundledFace(s, r, style); f != nil {
			return f
		}

		if f := s.owner.systemFallback(r, style, rs, s.px); f != nil {
			return f
		}
	}

	return s.primary
}

func (tr *Resources) bundledFonts() []*registeredFont {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	if tr.bundled == nil {
		runtime.KeepAlive(notoSansArabicLicense)

		tr.bundled = []*registeredFont{
			{src: []byte(notoSansArabic), family: "Noto Sans Arabic"},
		}
	}

	return tr.bundled
}

func (s *fontSlot) advanceFor(f *fontFace, r rune) fixed.Int26_6 {
	if r >= 0 && r < utf8.RuneSelf && f.ascii[r].id != 0 {
		return f.scaled(f.ascii[r].advance)
	}

	id, _ := f.sfnt.GlyphIndex(nil, r)
	units := fixed.Int26_6(f.sfnt.UnitsPerEm())

	if a, err := f.sfnt.GlyphAdvance(nil, id, units, font.HintingNone); err == nil {
		return f.scaled(a)
	}

	return fixed.I(s.px / 2)
}

// notdefBox draws the box a degenerate .notdef (no outline at all) shows.
func (s *fontSlot) notdefBox(dst *image.Gray, x, baseline, adv fixed.Int26_6) {
	w := adv.Round() - 2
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

// flushFontCaches clears resolved slots, prepared runs and face lookup caches.
func (tr *Resources) flushFontCaches() {
	tr.mu.Lock()

	tr.slots.reset()
	tr.widths.reset()
	tr.runs.reset()
	tr.generation.Store(new(Generation))
	tr.faces.reset()
	tr.parsedFonts.reset()
	tr.fontData.reset()
	tr.foundFiles.reset()
	tr.groupStyles.reset()

	tr.mu.Unlock()
}

func ceil26(v fixed.Int26_6) int {
	n := int(v)
	if n < 0 {
		return -((-n + 63) / 64)
	}

	return (n + 63) / 64
}

func (tr *Resources) fontGet(family string, flags int, size float32) *fontSlot {
	return tr.openSlot(family, flags, size)
}

func (tr *Resources) primaryFace(list []*fontSource, px, style int) (*fontFace, *fontSource) {
	// Use the first face that loads.
	var (
		primary *fontFace
		chosen  *fontSource
	)

	for _, src := range list {
		if primary = tr.sourceFace(src, px, style); primary != nil {
			chosen = src

			break
		}
	}

	if primary == nil { // Fall back to the default face if none load.
		if r := tr.interFont(); r != nil {
			primary = tr.sourceFace(&fontSource{reg: r}, px, style)
		}
	}

	return primary, chosen
}

// findFontFile returns the first readable path in search order or an empty string.
func (tr *Resources) findFontFile(name string) string {
	path, ok := tr.foundFiles.get(name)
	if ok {
		return path
	}

	generation := tr.generation.Load()

	path = ""

	for _, dir := range tr.fontDirs() {
		p := dir + "/" + name
		st, err := os.Stat(p)

		if err != nil || !st.Mode().IsRegular() {
			continue
		}

		data := tr.fontPathData(p)
		if data == nil {
			continue
		}

		if _, err := opentype.ParseCollection(data); err != nil {
			continue // corrupt here, a later folder may have a good one
		}

		path = p

		break
	}

	if path == "" && name != "" {
		for _, candidate := range tr.indexReady().paths {
			if sameName(filepath.Base(candidate), name) {
				path = candidate

				break
			}
		}
	}

	return tr.foundFiles.putCurrent(name, path, int64(len(name))+int64(len(path)), generation)
}

// genericSource resolves generic monospace and serif families by filename.
func (tr *Resources) genericSource(name string, style int) *fontSource {
	for _, g := range genericFiles() {
		if !familyListed(g.names, name) {
			continue
		}

		want := style & (FontBold | FontItalic)
		if want != 0 {
			if path := tr.firstFile(g.files[want]); path != "" {
				return &fontSource{family: name, flags: want, path: path}
			}
		}

		if path := tr.firstFile(g.files[0]); path != "" {
			return &fontSource{family: name, flags: 0, path: path}
		}

		return nil
	}

	return nil
}

// firstFile returns the first installed filename in list order.
func (tr *Resources) firstFile(list string) string {
	for name := range strings.SplitSeq(list, "|") {
		if name == "" {
			continue
		}

		if path := tr.findFontFile(name); path != "" {
			return path
		}
	}

	return ""
}

// familyFileProbe tries filenames derived from the family name.
func (tr *Resources) familyFileProbe(name string) *fontSource {
	squashed := strings.ReplaceAll(name, " ", "")
	for _, f := range []string{name + ".ttf", squashed + ".ttf", name + ".otf", squashed + "-Regular.ttf"} {
		if path := tr.findFontFile(f); path != "" {
			return &fontSource{family: name, path: path}
		}
	}

	return nil
}

// groupSource uses OS/2 weight for bold and always synthesizes italic.
func (tr *Resources) groupSource(path string) *fontSource {
	flags, ok := tr.groupStyles.get(path)
	if !ok {
		generation := tr.generation.Load()

		flags = fontDataOS2Style(tr.fontPathData(path), 0) & FontBold
		tr.groupStyles.putCurrent(path, flags, int64(len(path)), generation)
	}

	return &fontSource{path: path, flags: flags}
}

// groupFace loads candidate k at the requested size and synthesizes missing styles.
func (tr *Resources) groupFace(g, bold, style, k, px int) *fontFace {
	if k < 0 || g < 0 || g >= fallbackGroups {
		return nil
	}

	names := strings.Split(fallbackFilesFor(g, bold), "|")
	if k >= len(names) {
		return nil
	}

	path := tr.findFontFile(names[k])
	if path == "" {
		return nil
	}

	return tr.sourceFace(tr.groupSource(path), px, style)
}

// groupFind selects the first face covering cp, trying bold before regular for bold text.
func (tr *Resources) groupFind(g, style int, cp rune, px int, rs *runScript) *fontFace {
	bold := 0
	if style&FontBold != 0 {
		bold = 1
	}

	for w := bold; w >= 0; w-- {
		for name := range strings.SplitSeq(fallbackFilesFor(g, w), "|") {
			path := tr.findFontFile(name)
			if path == "" {
				continue
			}

			if f := rs.coveringFace(tr, path, style, cp, px); f != nil {
				return f
			}
		}
	}

	return nil
}

// systemFallback searches the character's script before trying all scripts, preferring real bold when requested.
func (tr *Resources) systemFallback(cp rune, style int, rs *runScript, px int) *fontFace {
	group := fallbackGroup(cp)
	if group == fallbackHan && rs != nil {
		han := runHanGroup(rs)
		if han != fallbackHan {
			if f := tr.groupFind(han, style, cp, px, rs); f != nil {
				return f // Japanese or Korean forms of the character
			}
		}
	}

	f := tr.groupFind(group, style, cp, px, rs)
	if f != nil || group == fallbackAny {
		return f
	}

	return tr.groupFind(fallbackAny, style, cp, px, rs)
}

// fontDirs searches RASM_FONT_DIR before platform font directories.
func (tr *Resources) fontDirs() []string {
	if tr.dirs != nil {
		return tr.dirs
	}

	var dirs []string

	add := func(dir string) {
		if dir != "" {
			dirs = append(dirs, dir)
		}
	}
	add(os.Getenv("RASM_FONT_DIR"))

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

// warmFontIndex starts a background scan once per index generation.
func (tr *Resources) warmFontIndex() {
	tr.indexMu.Lock()

	if tr.index != nil || tr.indexWait != nil {
		tr.indexMu.Unlock()

		return
	}

	wait := make(chan struct{})

	tr.indexWait = wait

	gen := tr.indexGen
	tr.indexMu.Unlock()

	dirs := tr.fontDirs() // read on this thread: the goroutine owns no globals

	go tr.fontIndexBuildAndPublish(gen, wait, dirs)
}

// indexReady starts the scan if needed and waits for the index.
func (tr *Resources) indexReady() *fontIndex {
	for {
		tr.indexMu.Lock()

		if tr.index != nil {
			idx := tr.index
			tr.indexMu.Unlock()

			return idx
		}

		if wait := tr.indexWait; wait != nil {
			tr.indexMu.Unlock()
			<-wait

			continue
		}

		wait := make(chan struct{})

		tr.indexWait = wait

		gen := tr.indexGen
		tr.indexMu.Unlock()
		tr.fontIndexBuildAndPublish(gen, wait, tr.fontDirs())
	}
}

func (tr *Resources) fontIndexBuildAndPublish(gen uint, wait chan struct{}, dirs []string) {
	idx := buildFontIndex(dirs)

	tr.indexMu.Lock()

	if gen == tr.indexGen { // a reset since: don't publish a stale read
		tr.index = idx
	}

	if tr.indexWait == wait {
		tr.indexWait = nil
	}

	tr.indexMu.Unlock()
	close(wait)
}

func (tr *Resources) resetFontIndex() {
	tr.indexMu.Lock()

	tr.indexGen++

	tr.index = nil
	tr.indexWait = nil
	tr.indexMu.Unlock()
}

// fontNamed finds the closest installed style, weighting bold twice as heavily as italic.
func (tr *Resources) fontNamed(family string, style int) (path string, index, have int, ok bool) {
	idx := tr.indexReady()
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

func (tr *Resources) takeRaster() *glyphRaster {
	if z, ok := tr.rasters.Get().(*glyphRaster); ok {
		return z
	}

	return new(glyphRaster)
}
