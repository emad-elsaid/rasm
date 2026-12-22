// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	_ "embed"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed assets/inter-variable.ttf
var interData []byte // shared: immutable font bytes for all faces.

//go:embed assets/Inter-LICENSE.txt
var interLicense string // shared: license for the bundled font.

// DefaultFont returns a private copy of the embedded variable Inter font.
func DefaultFont() ([]byte, error) {
	return slices.Clone(interData), nil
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
const ErrBadFont sentinel = "bad font"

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

// TextResources owns a font registry, installed font index and bounded caches safe for concurrent use.
type TextResources struct {
	mu          sync.RWMutex
	registered  []*registeredFont
	inter       *registeredFont
	generation  atomic.Pointer[TextGeneration]
	slots       *textCache[slotKey, *fontSlot]
	faces       *textCache[faceKey, *fontFace]
	parsedFonts *textCache[fontKey, *parsedFont]
	fontData    *textCache[string, []byte]
	runs        *textCache[runKey, *TextRun]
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

// NewTextResources creates an independent font registry and text caches.
func NewTextResources() *TextResources {
	tr := &TextResources{}
	tr.generation.Store(new(TextGeneration))

	tr.slots = newTextCache[slotKey, *fontSlot](tr, 1<<20)
	tr.faces = newTextCache[faceKey, *fontFace](tr, 2<<20)
	tr.parsedFonts = newTextCache[fontKey, *parsedFont](tr, 128<<20)
	tr.fontData = newTextCache[string, []byte](tr, 128<<20)
	tr.foundFiles = newTextCache[string, string](tr, 1<<20)
	tr.groupStyles = newTextCache[string, int](tr, 1<<20)

	tr.widths.budget = tr.slots.budget
	tr.runs = newTextCache[runKey, *TextRun](tr, defaultRunBudget-tr.widths.budget)

	return tr
}

// AddFont registers a copy of a TrueType or OpenType font under a family name and style flags.
func (tr *TextResources) AddFont(family string, flags int, data []byte) error {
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
func (tr *TextResources) SetTextCacheBudgets(fontBytes, runBytes int64) {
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

func (tr *TextResources) interFont() *registeredFont {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	if tr.inter == nil {
		// Keep the license in binaries that bundle the face.
		runtime.KeepAlive(interLicense)

		tr.inter = newRegistered("", 0, interData)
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
	owner     *TextResources
	identity  *uint64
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

type slotKey struct {
	family    string
	px, flags int
}

func (s *fontSlot) backingBytes() int64 {
	return int64(len(s.family)) + 8*int64(cap(s.fallbacks))
}

// resolveFonts prefers registered faces, skips unresolved names and uses later faces as per-glyph fallbacks.
func (tr *TextResources) resolveFonts(family string, flags int) []*fontSource {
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

func (tr *TextResources) envFont() *fontSource {
	if env := os.Getenv("RASM_FONT"); env != "" {
		src := &fontSource{path: env}
		if tr.sourceFont(src) != nil {
			return src
		}
	}

	return nil
}

func (tr *TextResources) resolveFamily(name string, style int) *fontSource {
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

func (tr *TextResources) installedFamily(name string, style int) *fontSource {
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
func (tr *TextResources) needsSystemIndex(family string) bool {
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
func (tr *TextResources) registeredSnapshot() []*registeredFont {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	return slices.Clone(tr.registered)
}

// registeredNamed prefers a matching style but accepts another style of the same family.
func (tr *TextResources) registeredNamed(name string, style int) *registeredFont {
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

func (tr *TextResources) openSlot(family string, flags int, size float32) *fontSlot {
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

func (tr *TextResources) loadSlot(key slotKey) *fontSlot {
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
		face:     primary.face,
		ppem:     fixed.I(px),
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

func (tr *TextResources) slotCount() int {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	return len(tr.slots.items)
}

// sourceFace caches faces by file, face index, style and pixel size.
func (tr *TextResources) sourceFace(src *fontSource, px, style int) *fontFace {
	key := faceKey{reg: src.reg, path: src.path, index: src.index, px: px, style: style, have: src.flags}
	if have, ok := tr.faces.get(key); ok {
		return have
	}

	generation := tr.generation.Load()
	parsed := tr.sourceFont(src)

	if parsed == nil {
		return nil
	}

	face, err := opentype.NewFace(parsed.font, &opentype.FaceOptions{Size: float64(px), DPI: 72})
	if err != nil {
		return nil
	}

	f := &fontFace{
		ascii: &parsed.ascii,
		face:  face,
		sfnt:  parsed.font,
		ppem:  fixed.I(px),
		data:  parsed.data,
		kern:  parsed.kern,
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

	return tr.faces.putCurrent(key, f, 1024+int64(len(key.path)), generation)
}

type faceKey struct {
	reg   *registeredFont
	path  string
	index int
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
	ascii asciiMetrics
	font  *opentype.Font
	data  []byte
	kern  bool
	path  string
}

// sourceFont parses the font file or registered bytes once (face index in
// a collection).
func (tr *TextResources) sourceFont(src *fontSource) *parsedFont {
	key := fontKey{reg: src.reg, path: src.path, index: src.index}
	if have, ok := tr.parsedFonts.get(key); ok {
		return have
	}

	var data []byte

	if src.reg != nil {
		data = src.reg.src
	} else {
		data = tr.fontPathData(src.path)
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

	parsed := &parsedFont{font: f, data: data, kern: hasKernTable(data, src.index), path: src.path}
	parsed.ascii.load(f)

	return tr.parsedFonts.put(key, parsed, int64(len(data))+int64(unsafe.Sizeof(parsed.ascii)))
}

func (tr *TextResources) pruneFontCaches() {
	tr.widths.reset()
	tr.parsedFonts.prune()
	tr.faces.prune()
	tr.slots.prune()
	tr.runs.prune()
}

// fontPathData reads an installed font file once (installed files are read
// whole: opentype's faces hold the bytes).
func (tr *TextResources) fontPathData(path string) []byte {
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
func (tr *TextResources) fontResident(path string, data []byte) bool {
	if path == "" {
		return true
	}

	cached := tr.fontData.peekLocked(path)

	return len(data) != 0 && len(cached) != 0 && &cached[0] == &data[0]
}

func (f *parsedFont) fontsResident(tr *TextResources) bool {
	return tr.fontResident(f.path, f.data)
}

func (f *fontFace) fontsResident(tr *TextResources) bool {
	return tr.fontResident(f.path, f.data)
}

func (s *fontSlot) fontsResident(tr *TextResources) bool {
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

// flushFontCaches clears resolved slots, prepared runs and face lookup caches.
func (tr *TextResources) flushFontCaches() {
	tr.mu.Lock()

	tr.slots.reset()
	tr.widths.reset()
	tr.runs.reset()
	tr.generation.Store(new(TextGeneration))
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

func (tr *TextResources) fontGet(family string, flags int, size float32) *fontSlot {
	return tr.openSlot(family, flags, size)
}

func (tr *TextResources) primaryFace(list []*fontSource, px, style int) (*fontFace, *fontSource) {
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
