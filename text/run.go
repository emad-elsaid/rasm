// SPDX-License-Identifier: GPL-3.0-or-later

// Text runs, shaping, layout and advances.

package text

import (
	"bytes"
	"cmp"
	"image"
	"iter"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"github.com/go-text/typesetting/bidi"
	"github.com/go-text/typesetting/segmenter"
	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Run caches the text advance and lazy 8-bit coverage mask until TextGeneration changes.
type Run struct {
	mu         sync.Mutex
	font       *fontSlot
	text       string
	advance    float32
	built      sync.Once
	mask       []byte
	lcd        []byte
	color      []uint32
	pixels     []uint32
	pixelID    *byte
	tint       bool
	dynamic    bool
	contextual bool
	ink        uint32
	mw, mh     int
	ox, oy     int // ox: left padding baked into the mask; oy: baseline row

	layout     []runGlyph
	glyphReady bool
	glyphs     []Glyph
	geometry   sync.Once
	cells      []cell
	visual     []int
	rtl        bool
	extent     float32
}

// runGlyph is one glyph of a run's pen walk: the rune, the face that draws
// it, the pen where it starts and its advance (synthetic bold included).
type runGlyph struct {
	face  *fontFace
	pen   int64
	r     rune
	adv   fixed.Int26_6
	shape *position
}

type layoutKey struct {
	runKey

	context *Run
}

type runKey struct {
	slot *fontSlot
	text string
}

type cell struct {
	start, end   int
	startX, endX float32
	breakAfter   bool
	level        bidi.Level
}

// ASCII metrics in font units are shared by all sizes of one parsed face.
type asciiMetrics [utf8.RuneSelf]struct {
	id      sfnt.GlyphIndex
	advance fixed.Int26_6
}

const defaultRunBudget = 64 << 20

func runGet(s *fontSlot, text string) *Run {
	if e, ok := s.owner.runs.get(layoutKey{runKey: runKey{s, text}}); ok {
		return e
	}

	key := layoutKey{runKey: runKey{s, strings.Clone(text)}}

	e := &Run{font: s, text: key.text}

	e.layout, e.advance = layoutRun(s, key.text, true)

	return s.owner.runs.put(key, e, key.cost(e))
}

func (key layoutKey) cost(e *Run) int64 {
	cost := int64(cap(e.layout)) * int64(unsafe.Sizeof(runGlyph{}))
	if len(e.layout) != 0 && e.layout[0].shape != nil {
		cost += int64(cap(e.layout)) * int64(unsafe.Sizeof(position{}))
	}

	if key.context != nil {
		cost += int64(unsafe.Sizeof(Run{})) + e.maskBytes()
	}

	return int64(unsafe.Sizeof(Run{})) + e.font.backingBytes() + int64(len(e.text)) + cost
}

// Width returns the rounded advance in pixels.
func (e *Run) Width() float32 {
	return e.advance
}

// Direction returns the base font flag for soft-wrapped lines of this paragraph.
func (e *Run) Direction() int {
	if flags := e.font.flags & (FontLTR | FontRTL); flags != 0 {
		return flags
	}

	e.geometry.Do(e.buildCells)

	if e.rtl {
		return FontRTL
	}

	return FontLTR
}

// Caret returns the visual x coordinate of a logical UTF-8 byte boundary.
func (e *Run) Caret(index int) float32 {
	e.geometry.Do(e.buildCells)

	return e.boundary(e.cellIndex(index))
}

// HitTest returns the closest UTF-8 grapheme boundary to x.
func (e *Run) HitTest(x float32) int {
	e.geometry.Do(e.buildCells)

	i := e.searchX(x, true)
	if i > len(e.cells) {
		return e.byteIndex(e.visualIndex(i - 1))
	}

	right := e.visualIndex(i)
	rx := e.boundary(right)

	if e.visual != nil {
		right = e.visualIndex(e.searchX(rx, true) - 1)
	}

	if i > 0 {
		left := e.visualIndex(i - 1)
		dl, dr := x-e.boundary(left), rx-x

		if dl < dr || dl == dr && left > right {
			return e.byteIndex(left)
		}
	}

	return e.byteIndex(right)
}

// Fit returns the longest grapheme-safe prefix fitting the available width.
func (e *Run) Fit(width float32) int {
	if e.advance <= width {
		return len(e.text)
	}

	e.geometry.Do(e.buildCells)

	end := 0

	var used float32

	for _, c := range e.cells {
		used += max(c.startX, c.endX) - min(c.startX, c.endX)
		if used > width {
			break
		}

		end++
	}

	return e.byteIndex(e.fitCells(e.font, 0, end, float32(math.Round(float64(width))), 0))
}

// MiddleEllipsis keeps whole graphemes at both ends within the width left after the ellipsis.
func (e *Run) MiddleEllipsis(width float32) string {
	e.geometry.Do(e.buildCells)

	left, right := 0, len(e.cells)
	for i := 0; left < right; i++ {
		at := left
		if i%2 == 0 {
			at = right - 1
		}

		c := e.cells[at]

		width -= max(c.startX, c.endX) - min(c.startX, c.endX)

		if width < 0 {
			break
		}

		if i%2 == 0 {
			right--
		} else {
			left++
		}
	}

	return e.text[:e.byteIndex(left)] + "…" + e.text[e.byteIndex(right):]
}

// Wrap yields the UTF-8 start of each continuation line, preferring Unicode break opportunities.
func (e *Run) Wrap(width float32) iter.Seq[int] {
	return func(yield func(int) bool) {
		if e == nil || e.advance <= width {
			return
		}

		e.geometry.Do(e.buildCells)

		for start := 0; start < len(e.cells); {
			end := e.lineEnd(start, width)

			if end == len(e.cells) || !yield(e.cells[end].start) {
				return
			}

			start = end
		}
	}
}

// WrapEnd returns the UTF-8 end of one line starting at a grapheme boundary.
func (e *Run) WrapEnd(start int, width float32) int {
	if start >= len(e.text) || e.advance <= width {
		return len(e.text)
	}

	e.geometry.Do(e.buildCells)

	return e.byteIndex(e.lineEnd(e.cellIndex(start), width))
}

// Move returns the next logical byte index in the requested visual direction.
func (e *Run) Move(index int, right bool) int {
	x := e.Caret(index)
	i := e.searchX(x, right)

	if !right {
		i--
		if i >= 0 && e.visual != nil {
			i = e.searchX(e.boundary(e.visualIndex(i)), false)
		}
	}

	if i < 0 || i > len(e.cells) {
		return index
	}

	return e.byteIndex(e.visualIndex(i))
}

// Contextual reports whether replay requires the original glyph positions.
func (e *Run) Contextual() bool {
	return e != nil && e.contextual
}

// Line resolves a soft-wrapped byte range using the paragraph embedding levels.
func (e *Run) Line(start, end int) *Run {
	if start < 0 || start > end || end > len(e.text) {
		return nil
	}

	if start == 0 && end == len(e.text) {
		return e
	}

	f := e.font
	s := e.text[start:end]
	flags := f.flags | e.Direction()
	slot := f.owner.fontGet(f.family, flags, float32(f.px))

	if slot == nil {
		return nil
	}

	e.geometry.Do(e.buildCells)

	first, last := e.cellIndex(start), e.cellIndex(end)
	if e.byteIndex(first) != start || e.byteIndex(last) != end {
		return nil
	}

	line := runGet(slot, s)
	if len(e.layout) == 0 || e.layout[0].shape == nil {
		return line
	}

	line.geometry.Do(line.buildCells)

	if len(line.cells) == last-first {
		for i, c := range line.cells {
			if e.cells[first+i].level != c.level {
				return contextualRun(slot, s, runRunes(s), e.lineOrder(start, end), 0)
			}
		}
	}

	return line
}

// VisualRanges yields a line's logical byte ranges in visual order, descending for RTL.
func (e *Run) VisualRanges(start, end int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		if e == nil || start >= end {
			return
		}

		runs := e.logicalRuns(start, end)
		reorder(runs)

		for _, run := range runs {
			if !run.IsLeftToRight() {
				run.Start, run.End = run.End, run.Start
			}

			if !yield(run.Start, run.End) {
				return
			}
		}
	}
}

// Selection yields disjoint visual intervals for a logical byte range.
func (e *Run) Selection(a, b int) iter.Seq2[float32, float32] {
	return func(yield func(float32, float32) bool) {
		if e == nil || a >= b {
			return
		}

		e.geometry.Do(e.buildCells)

		lo, hi := float32(0), float32(0)

		for _, c := range e.cells[e.cellIndex(a):] {
			if c.start >= b {
				break
			}

			x, y := min(c.startX, c.endX), max(c.startX, c.endX)
			if hi > lo && x <= hi && y >= lo {
				lo, hi = min(lo, x), max(hi, y)

				continue
			}

			if hi > lo && !yield(lo, hi) {
				return
			}

			lo, hi = x, y
		}

		if hi > lo {
			yield(lo, hi)
		}
	}
}

// Source identifies the inputs needed to replay a run on another target.
func (e *Run) Source() (*Resources, string, int, float32, string) {
	if e == nil || e.font == nil {
		return nil, "", 0, 0, ""
	}

	f := e.font

	return f.owner, f.family, f.flags, float32(f.px), e.text
}

// Mask returns the read-only coverage mask and layout.
func (e *Run) Mask() (mask []byte, w, h, ox, ascent int, ok bool) {
	if e == nil {
		return nil, 0, 0, 0, 0, false
	}

	e.prepare()

	if e.mask == nil {
		return nil, 0, 0, 0, 0, false
	}

	return e.mask, e.mw, e.mh, e.ox, e.oy, true
}

// ColorPixels returns premultiplied ARGB pixels for runs with intrinsic glyph colors.
func (e *Run) ColorPixels(ink uint32) []uint32 {
	if e == nil || len(e.layout) == 0 || e.layout[0].shape == nil {
		return nil
	}

	e.prepare()

	if !e.dynamic && e.color == nil {
		return nil
	}

	pixels, _ := e.ImagePixels(ink)

	return pixels
}

// ImagePixels returns immutable ARGB pixels and their identity for color or contextual draws.
func (e *Run) ImagePixels(ink uint32) ([]uint32, *byte) {
	if e == nil || !e.contextual && (len(e.layout) == 0 || e.layout[0].shape == nil) {
		return nil, nil
	}

	e.prepare()

	if e.mask == nil || !e.contextual && !e.dynamic && e.color == nil {
		return nil, nil
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.pixelID != nil && (e.ink == ink || !e.dynamic && !e.tint) {
		return e.pixels, e.pixelID
	}

	if e.dynamic && e.ink != ink {
		next := Run{font: e.font, layout: e.layout, advance: e.advance, ink: ink}
		next.build()

		e.color = next.color
	}

	pixels := e.color
	if e.tint {
		pixels = make([]uint32, len(e.mask))
		copy(pixels, e.color)

		for i, v := range e.mask {
			if v != 0 {
				pixels[i] = over(premultiply(ink, uint32(v)), pixels[i])
			}
		}
	}

	e.ink, e.pixels, e.pixelID = ink, pixels, new(byte)

	return pixels, e.pixelID
}

// Shadow applies the font's shadow filter without reshaping embedded text.
func (e *Run) Shadow() *Run {
	f := e.font
	slot := f.owner.fontGet(f.family, f.flags|FontShadow, float32(f.px))

	if slot == nil {
		return nil
	}

	if !e.contextual {
		return runGet(slot, e.text)
	}

	return &Run{font: slot, text: e.text, layout: e.layout, advance: e.advance, contextual: true}
}

// Drawable keeps contextual masks in the resource budget rather than the document.
func (e *Run) Drawable() *Run {
	if !e.Contextual() {
		return e
	}

	cache := e.font.owner.runs
	key := layoutKey{context: e}

	if run, ok := cache.get(key); ok {
		return run
	}

	run := &Run{font: e.font, text: e.text, layout: e.layout, advance: e.advance, contextual: true}
	run.prepare()

	return cache.put(key, run, key.cost(run))
}

// LCDMask returns read-only RGBA coverage for RGB stripes, or nil for grayscale runs.
func (e *Run) LCDMask() []byte {
	if e == nil {
		return nil
	}

	e.prepare()

	return e.lcd
}

// Origin returns the mask origin Mask reports as ox, oy.
func (e *Run) Origin() (ox, oy int) {
	if e == nil {
		return 0, 0
	}

	e.prepare()

	return e.ox, e.oy
}

// Glyphs returns independently drawable masks, or nil when the caller must use Mask.
func (e *Run) Glyphs() []Glyph {
	if e == nil || e.font == nil {
		return nil
	}

	e.prepare()
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.glyphReady {
		return e.glyphs
	}

	e.glyphReady = true
	if e.contextual || e.color != nil || e.dynamic {
		return nil
	}

	if e.mask == nil || e.font.flags&(FontUnderline|FontShadow|int(ModeMask&^TextSnap)) != 0 {
		return nil
	}

	// Splitting scans a run-sized scratch mask per glyph.
	shaped := len(e.layout) > 0 && e.layout[0].shape != nil
	if (shaped || e.font.flags&int(TextSnap) != 0) && !textAreaFits(len(e.layout), len(e.mask)) {
		return nil
	}

	glyphs := e.rasterizeGlyphs()
	if glyphsOverlap(glyphs) {
		if !shaped {
			return nil
		}

		glyphs = e.joinInk(glyphs)
	}

	size := int64(unsafe.Sizeof(Glyph{})) * int64(cap(glyphs))
	for _, g := range glyphs {
		size += int64(len(g.Mask) + len(g.Joined))
	}

	e.charge(size)

	e.glyphs = glyphs

	return glyphs
}

func (e *Run) prepare() {
	e.built.Do(func() {
		if e.advance > 0 {
			e.build()
			e.charge(e.maskBytes())
		}
	})
}

func (e *Run) maskBytes() int64 {
	n := len(e.mask) + len(e.lcd) + 4*len(e.color)
	if e.tint {
		n += 4 * len(e.mask)
	}

	return int64(n)
}

func (e *Run) lineEnd(start int, width float32) int {
	end, last := start, start

	var used float32

	for end < len(e.cells) {
		c := e.cells[end]

		used += max(c.startX, c.endX) - min(c.startX, c.endX)

		if end > start && used > width {
			if last > start {
				end = last
			}

			break
		}

		end++
		if c.breakAfter {
			last = end
		}
	}

	face := e.font
	if len(e.layout) > 0 && e.layout[0].shape != nil && face.flags&(FontLTR|FontRTL) == 0 {
		face = face.owner.fontGet(face.family, face.flags|e.Direction(), float32(face.px))
	}

	return e.fitCells(face, start, end, width, start+1)
}

// Joining forms and ligatures can widen when a line is shaped in isolation.
func (e *Run) fitCells(slot *fontSlot, start, end int, width float32, minimum int) int {
	if slot != nil && len(e.layout) > 0 && e.layout[0].shape != nil {
		for end > minimum && runGet(slot, e.text[e.byteIndex(start):e.byteIndex(end)]).Width() > width {
			end--
		}
	}

	return end
}

func (e *Run) visualIndex(i int) int {
	if e.visual != nil {
		return e.visual[i]
	}

	if e.rtl {
		return len(e.cells) - i
	}

	return i
}

func (e *Run) searchX(x float32, strict bool) int {
	return sort.Search(len(e.cells)+1, func(i int) bool {
		at := e.boundary(e.visualIndex(i))

		return at > x || !strict && at == x
	})
}

func (e *Run) cellIndex(offset int) int {
	return sort.Search(len(e.cells), func(i int) bool { return e.cells[i].end > offset })
}

func (e *Run) byteIndex(i int) int {
	if i == len(e.cells) {
		return len(e.text)
	}

	return e.cells[i].start
}

func (e *Run) boundary(i int) float32 {
	if len(e.cells) == 0 {
		return 0
	}

	if i == 0 || i == len(e.cells) {
		if (i == 0) == e.rtl {
			return e.extent
		}

		return 0
	}

	// At a directional transition the less deeply embedded run owns the caret.
	prev, c := e.cells[i-1], e.cells[i]
	if prev.level < c.level {
		return prev.endX
	}

	return c.startX
}

func (e *Run) buildCells() {
	var seg segmenter.Segmenter

	rs := []rune(e.text)
	if !utf8.ValidString(e.text) {
		rs = runRunes(e.text)
	}

	seg.Init(rs)

	indices := make([]int, 0, len(e.text))

	for it := seg.GraphemeIterator(); it.Next(); {
		g := it.Grapheme()
		for range g.Text {
			indices = append(indices, len(e.cells))
		}

		e.cells = append(e.cells, cell{start: g.OffsetInBytes, end: g.OffsetInBytes + g.LengthInBytes, startX: -1})
	}

	e.positionCells(rs, indices)
	splitLigatures(e.cells)

	markBreaks(&seg, e.cells)

	if !utf8.ValidString(e.text) {
		offset := 0
		for i := range e.cells {
			e.cells[i].start = offset
			for len(indices) > 0 && indices[0] == i {
				_, size := utf8Next(e.text[offset:])

				offset += size

				indices = indices[1:]
			}

			e.cells[i].end = offset
		}
	}

	e.indexVisual()
	e.charge(int64(cap(e.cells))*int64(unsafe.Sizeof(cell{})) + int64(len(e.visual))*int64(unsafe.Sizeof(int(0))))
}

func (e *Run) indexVisual() {
	for i := range e.cells {
		if e.boundary(e.visualIndex(i)) < e.boundary(e.visualIndex(i+1)) {
			continue
		}

		e.visual = make([]int, len(e.cells)+1)
		for j := range e.visual {
			e.visual[j] = j
		}

		slices.SortFunc(e.visual, func(a, b int) int {
			return cmp.Or(cmp.Compare(e.boundary(a), e.boundary(b)), cmp.Compare(a, b))
		})

		return
	}
}

func (e *Run) positionCells(rs []rune, indices []int) {
	source := 0

	var level bidi.Level

	if len(e.layout) > 0 && e.layout[0].shape != nil {
		level = e.layout[0].shape.level
	}

	for _, g := range e.layout {
		var cluster int

		if g.shape != nil {
			cluster = g.shape.cluster
		} else {
			for source < len(rs) {
				_, ok := walkRune(rs[source])
				source++

				if ok {
					break
				}
			}

			cluster = source - 1
		}

		if cluster < 0 || cluster >= len(indices) {
			continue
		}

		c := &e.cells[indices[cluster]]
		left, right := float32(g.pen)/64, float32(g.pen+int64(g.adv))/64

		if c.startX >= 0 {
			left = min(left, c.startX, c.endX)
			right = max(right, c.startX, c.endX)
		}

		if g.shape != nil {
			c.level = g.shape.level
			level = min(level, c.level)
		}

		if c.level%2 != 0 {
			left, right = right, left
		}

		c.startX, c.endX = left, right
	}

	e.rtl = level%2 != 0

	e.measureCells()
}

func (e *Run) measureCells() {
	for i := range e.cells {
		c := &e.cells[i]
		if c.startX < 0 && (len(e.layout) == 0 || e.layout[0].shape == nil) {
			c.startX = e.extent
			c.endX = e.extent
		}

		e.extent = max(e.extent, c.startX, c.endX)
	}
}

func markBreaks(seg *segmenter.Segmenter, cells []cell) {
	i := 0

	for it := seg.LineIterator(); it.Next(); {
		line := it.Line()
		end := line.OffsetInBytes + line.LengthInBytes

		for i < len(cells) && cells[i].end < end {
			i++
		}

		if i < len(cells) && cells[i].end == end {
			cells[i].breakAfter = true
		}
	}
}

func splitLigatures(cells []cell) {
	for i := 0; i < len(cells); {
		j := i + 1
		for j < len(cells) && cells[j].startX < 0 {
			j++
		}

		start := max(0, cells[i].startX)
		step := (cells[i].endX - start) / float32(j-i)

		for k := i; k < j; k++ {
			cells[k].level = cells[i].level
			cells[k].startX = start + step*float32(k-i)
			cells[k].endX = start + step*float32(k-i+1)
		}

		i = j
	}
}

func (e *Run) fontsResident(tr *Resources) bool {
	s := e.font
	if tr.slots.peekLocked(slotKey{s.family, s.px, s.flags}) != s || !s.fontsResident(tr) {
		return false
	}

	var prev *fontFace

	for _, g := range e.layout {
		if g.face != prev && g.face != e.font.primary && !g.face.fontsResident(tr) {
			return false
		}

		prev = g.face
	}

	return true
}

func (e *Run) charge(size int64) {
	if e.contextual {
		return
	}

	chargeText(e.font.owner.runs, layoutKey{runKey: runKey{e.font, e.text}}, e, size)
}

// metrics sizes the padded mask from actual glyph ink as well as face metrics.
func (e *Run) metrics(raster *glyphRaster) (pad, above, mw, mh int) {
	s := e.font

	above = s.ascent

	below := s.height - s.ascent

	pad = 2 + s.px/4

	right := int(e.advance) + pad

	for _, g := range e.layout {
		if g.shape != nil && g.face.shape.bitmap {
			box := bitmapBounds(g, g.dot(0, 0, 0))

			pad = max(pad, -box.Min.X)
			right = max(right, box.Max.X)
			above = max(above, -box.Min.Y)
			below = max(below, box.Max.Y)
		}

		top, bottom := raster.verticalBounds(g)

		above = max(above, ceil26(-top))
		below = max(below, ceil26(bottom))
	}

	mw = right + pad
	mh = above + below + 1

	return pad, above, mw, mh
}

// build renders glyphs with per-face synthetic styles before adding the underline.
func (e *Run) build() {
	if e.advance > textPixelBudget {
		return
	}

	e.font.owner.glyphMu.Lock()
	defer e.font.owner.glyphMu.Unlock()

	s := e.font
	raster := e.font.owner.takeRaster()

	defer raster.release(&e.font.owner.rasters)

	var colors *colorLayer

	if len(e.layout) > 0 && e.layout[0].shape != nil {
		colors = &colorLayer{ink: e.ink}

		s.owner.shapeMu.Lock()
		defer s.owner.shapeMu.Unlock()
	}

	pad, above, mw, mh := e.metrics(raster)
	if s.flags&FontShadow != 0 {
		pad, above = pad+1, above+1
		mw, mh = mw+2, mh+2
	}

	if !textAreaFits(mw, mh) {
		return
	}

	mode := Mode(s.flags) & ModeMask
	scale := 1

	if mode&TextLCD != 0 {
		scale = 3
	}

	dst := image.NewGray(image.Rect(0, 0, mw*scale, mh))

	for _, g := range e.layout {
		dot := g.dot(pad, above, mode)

		if g.shape != nil && colors.draw(raster, g, dot, mw, mh) {
			continue
		}

		if !raster.draw(dst, g, dot, mode, scale) {
			s.notdefBox(dst, dot.X*fixed.Int26_6(scale), dot.Y, g.adv*fixed.Int26_6(scale))
		}
	}

	if colors != nil {
		e.color, e.dynamic = colors.pixels, colors.dynamic && colors.pixels != nil
	}

	e.finishMask(dst, pad, above, mw, mh, mode)
}

func (e *Run) finishMask(dst *image.Gray, pad, above, mw, mh int, mode Mode) {
	s := e.font
	mask := dst.Pix

	if mode&TextLCD != 0 {
		mask, e.lcd = lcdCoverage(dst, mode)
	} else {
		correctMask(mask, mode)
	}

	if s.flags&FontUnderline != 0 {
		t := max(s.px/14, 1)

		y0 := max(0, above+(s.height-s.ascent)/2)
		for y := y0; y < y0+t && y < mh; y++ {
			for x := pad; x < pad+int(e.advance) && x < mw; x++ {
				mask[y*mw+x] = 255
				if e.lcd != nil {
					i := 4 * (y*mw + x)

					e.lcd[i], e.lcd[i+1], e.lcd[i+2], e.lcd[i+3] = 255, 255, 255, 255
				}
			}
		}
	}

	if s.flags&FontShadow != 0 {
		for i, c := range e.color {
			mask[i] = max(mask[i], byte(c>>24))
		}

		e.color = nil

		blurTextMask(mask, mw)

		e.lcd = nil
	}

	for _, c := range mask {
		if c != 0 {
			e.tint = e.contextual || e.color != nil
			e.mask = mask

			break
		}
	}

	if e.color != nil || e.mask != nil {
		e.mask = mask
		e.mw, e.mh = mw, mh
		e.ox, e.oy = pad, above
	}
}

func correctMask(mask []byte, mode Mode) {
	if mode == 0 {
		return
	}

	for i, v := range mask {
		mask[i] = correctedCoverage(v, mode)
	}
}

func (e *Run) rasterizeGlyphs() []Glyph {
	e.font.owner.glyphMu.Lock()
	defer e.font.owner.glyphMu.Unlock()

	raster := e.font.owner.takeRaster()

	defer raster.release(&e.font.owner.rasters)

	scratch := raster.gray(e.mw, e.mh)
	pixels := 0

	var glyphs []Glyph

	s := e.font
	mode := Mode(s.flags) & ModeMask

	for _, g := range e.layout {
		clear(scratch.Pix)

		dot := g.dot(e.ox, e.oy, mode)
		if !raster.draw(scratch, g, dot, mode, 1) {
			if g.shape != nil {
				return nil
			}

			s.notdefBox(scratch, dot.X, dot.Y, g.adv)
		}

		x0, y0, x1, y1, ok := inkBounds(scratch)
		if !ok {
			continue
		}

		pixels += (x1 - x0) * (y1 - y0)
		if pixels > textPixelBudget {
			return nil
		}

		glyph := cropGlyph(scratch.Pix, scratch.Stride, x0, y0, x1, y1)
		correctMask(glyph.Mask, mode)

		glyph.R = g.r
		glyph.Phase = int(dot.X) & 63

		if g.shape != nil {
			if x0 == 0 || y0 == 0 || x1 == e.mw || y1 == e.mh {
				return nil
			}

			glyph.Face = g.face.identity
			glyph.ID = uint16(g.shape.id)
			glyph.PhaseY = uint8(dot.Y & 63)
		}

		glyphs = append(glyphs, glyph)
	}

	return glyphs
}

// Keep connected ink together: source-over quads cannot reproduce additive joins.
func (e *Run) joinInk(glyphs []Glyph) []Glyph {
	slices.SortFunc(glyphs, func(a, b Glyph) int { return cmp.Compare(a.X, b.X) })

	out := glyphs[:0]
	for len(glyphs) > 0 {
		g := glyphs[0]
		right, bottom := g.X+g.W, g.Y+g.H
		n := 1

		for n < len(glyphs) && glyphs[n].X < right {
			next := glyphs[n]

			right = max(right, next.X+next.W)
			g.Y = min(g.Y, next.Y)
			bottom = max(bottom, next.Y+next.H)
			n++
		}

		group := glyphs[:n]

		glyphs = glyphs[n:]

		if !glyphsOverlap(group) {
			out = append(out, group...)

			continue
		}

		g = cropGlyph(e.mask, e.mw, g.X, g.Y, right, bottom)
		g.Joined = string(g.Mask)
		out = append(out, g)
	}

	clear(out[len(out):cap(out)])

	return out
}

func (m *asciiMetrics) load(f *sfnt.Font) {
	units := fixed.Int26_6(f.UnitsPerEm())
	for i := range m {
		id, err := f.GlyphIndex(nil, rune(i))
		if err != nil {
			continue
		}

		advance, err := f.GlyphAdvance(nil, id, units, font.HintingNone)
		if err == nil {
			m[i].id, m[i].advance = id, advance
		}
	}
}

// hasGlyph reports whether the face contains a glyph for r.
func hasGlyph(f *fontFace, r rune) bool {
	if f == nil || f.sfnt == nil {
		return false
	}

	if r >= 0 && r < utf8.RuneSelf && f.ascii[r].id != 0 {
		return true
	}

	g, err := f.sfnt.GlyphIndex(nil, r)

	return err == nil && g != 0
}

// kernAdvance skips faces without a legacy kern table even when GPOS positioning is available.
func kernAdvance(f *fontFace, a, b rune) fixed.Int26_6 {
	if f == nil || !f.kern || f.sfnt == nil {
		return 0
	}

	left, _ := f.sfnt.GlyphIndex(nil, a)
	right, _ := f.sfnt.GlyphIndex(nil, b)
	k, _ := f.sfnt.Kern(nil, left, right, fixed.Int26_6(f.sfnt.UnitsPerEm()), font.HintingNone)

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

func fontTables(data []byte, index int) (kern, color bool) {
	if data == nil {
		return false, false
	}

	r := bytes.NewReader(data)
	offsets := fontFaceOffsets(r)

	if index < 0 || index >= len(offsets) {
		return false, false
	}

	off := int64(offsets[index])
	hdr := readAt(r, off, 12)

	if hdr == nil {
		return false, false
	}

	nt := int(be16(hdr[4:]))
	if nt == 0 {
		return false, false
	}

	dir := readAt(r, off+12, nt*16)
	if dir == nil {
		return false, false
	}

	for k := range nt {
		switch string(dir[k*16 : k*16+4]) {
		case "kern":
			kern = true
		case "COLR", "CBDT", "sbix":
			color = true
		}
	}

	return kern, color
}

// walkRune maps tabs to spaces and skips variation selectors and zero-width joiners.
func walkRune(r rune) (rune, bool) {
	if r == '\t' {
		return ' ', true
	}

	if (r >= 0xFE00 && r <= 0xFE0F) || (r >= 0x200B && r <= 0x200D) {
		return 0, false
	}

	return r, true
}

// asksEmoji checks for an emoji presentation selector after the current rune.
func asksEmoji(runes []rune, i int) bool {
	return i+1 < len(runes) && runes[i+1] == 0xFE0F
}

// utf8Next is utf8_next: a malformed lead byte or a truncated / broken
// sequence is one U+FFFD per incomplete sequence, and overlong encodings
// decode as their scalar (where Go's decoder rejects them).
func utf8Next(s string) (rune, int) {
	c := s[0]

	var (
		cp rune
		n  int
	)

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
		return 0xFFFD, 1
	}

	if n > len(s) {
		return 0xFFFD, len(s)
	}

	for k := 1; k < n; k++ {
		cc := s[k]
		if cc&0xC0 != 0x80 {
			return 0xFFFD, k
		}

		cp = cp<<6 | rune(cc&0x3F)
	}

	return cp, n
}

// runRunes decodes text with utf8Next.
func runRunes(text string) []rune {
	runes := make([]rune, 0, len(text))
	for len(text) > 0 {
		r, n := utf8Next(text)

		runes = append(runes, r)
		text = text[n:]
	}

	return runes
}

// measureRun uses the drawing pen's fractional advances, kerning and per-face synthetic bold spacing.
func measureRun(s *fontSlot, text string) float32 {
	if !s.primary.kern && !s.primary.shape.color && s.flags&(FontRTL|int(TextWholeAdvances)) == 0 {
		if width, ok := asciiWidth(s.primary, text); ok {
			return width
		}
	}

	_, advance := layoutRun(s, text, false)

	return advance
}

func asciiWidth(f *fontFace, text string) (float32, bool) {
	var pen int64

	bold := f.emboldenStep()

	for i := range len(text) {
		b := text[i]
		if b < ' ' || b >= utf8.RuneSelf || f.ascii[b].id == 0 {
			return 0, false
		}

		pen += int64(f.scaled(f.ascii[b].advance) + bold)
	}

	return float32((pen + 32) >> 6), true
}

// Measurements walk the same pen as drawing without allocating a glyph layout.
func layoutRun(s *fontSlot, text string, record bool) ([]runGlyph, float32) {
	if !s.primary.shape.color && s.flags&FontRTL == 0 && utf8.RuneCountInString(text) == len(text) &&
		utf8.ValidString(text) {
		return simpleLayout(s, []rune(text), record)
	}

	var runes []rune

	if utf8.ValidString(text) {
		runes = []rune(text)
	} else {
		runes = runRunes(text)
	}

	if s.primary.shape.color || needsShape(runes, s.flags) {
		for i, r := range runes {
			if r == '\t' {
				runes[i] = ' '
			}
		}

		if glyphs, width, ok := shapeRun(s, runes, record); ok {
			return glyphs, width
		}
	}

	return simpleLayout(s, runes, record)
}

func simpleLayout(s *fontSlot, runes []rune, record bool) ([]runGlyph, float32) {
	rs := newRunScript(runes, s.flags)

	var out []runGlyph

	if record {
		out = make([]runGlyph, 0, len(runes))
	}

	var pen int64

	prev := rune(-1)

	var prevFace *fontFace

	for i, raw := range runes {
		r, ok := walkRune(raw)
		if !ok {
			continue
		}

		face := s.pick(r, rs, asksEmoji(runes, i))
		if prev >= 0 && face == prevFace { // Kern only within a face.
			pen += int64(kernAdvance(face, prev, r))
		}

		adv := s.advanceFor(face, r) + face.emboldenStep()
		if Mode(s.flags)&TextWholeAdvances != 0 {
			pen = (pen + 32) &^ 63
			adv = fixed.I(adv.Round())
		}

		if record {
			out = append(out, runGlyph{r: r, face: face, pen: pen, adv: adv})
		}

		pen += int64(adv)

		prev, prevFace = r, face
	}

	return out, float32((pen + 32) >> 6)
}

func flt26(v fixed.Int26_6) float32 {
	return float32(v) / 64
}

func (g runGlyph) dot(pad, above int, mode Mode) fixed.Point26_6 {
	x := int64(pad)*64 + g.pen
	y := fixed.I(above)

	if g.shape != nil {
		x += int64(g.shape.offset.X)
		y += g.shape.offset.Y
	}

	dot := fixed.Point26_6{X: fixed.Int26_6(max(math.MinInt32, min(math.MaxInt32, x))), Y: y}
	if mode&TextSnap != 0 {
		dot.X = fixed.I(dot.X.Round())
	}

	return dot
}

func (g runGlyph) hintedFont(mode Mode) *PixelFont {
	if g.shape == nil && mode&TextHint != 0 && g.face.ppem <= 1<<15 {
		return g.face.hinted(g.r)
	}

	return nil
}

func contextualRun(slot *fontSlot, s string, rs []rune, order []bidi.Run, offset int) *Run {
	for i, r := range rs {
		if r == '\t' {
			rs[i] = ' '
		}
	}

	glyphs, width, ok := shapeRange(slot, rs, order, offset, true)
	if !ok {
		return runGet(slot, s)
	}

	return &Run{font: slot, text: strings.Clone(s), layout: glyphs, advance: width, contextual: true}
}

func (e *Run) lineOrder(start, end int) []bidi.Run {
	runs := e.logicalRuns(start, end)
	offset := 0

	for i, r := range runs {
		runs[i].Start = offset

		offset += utf8.RuneCountInString(e.text[r.Start:r.End])

		runs[i].End = offset
	}

	reorder(runs)

	return runs
}

func (e *Run) logicalRuns(start, end int) []bidi.Run {
	e.geometry.Do(e.buildCells)

	first, last := e.cellIndex(start), e.cellIndex(end)
	from, to := e.byteIndex(first), e.byteIndex(last)
	trailing := from + len(strings.TrimRightFunc(e.text[from:to], unicode.IsSpace))

	var runs []bidi.Run

	for _, c := range e.cells[first:last] {
		if c.start >= trailing {
			c.level = 0
			if e.Direction() == FontRTL {
				c.level = 1
			}
		}

		if len(runs) > 0 && runs[len(runs)-1].Level == c.level {
			runs[len(runs)-1].End = c.end

			continue
		}

		runs = append(runs, bidi.Run{Start: c.start, End: c.end, Level: c.level})
	}

	return runs
}
