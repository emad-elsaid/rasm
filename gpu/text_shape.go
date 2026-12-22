// SPDX-License-Identifier: GPL-3.0-or-later

// Text runs, shaping, layout and advances.

package gpu

import (
	"bytes"
	"image"
	"math"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// TextRun caches the text advance and lazy 8-bit coverage mask until TextGeneration changes.
type TextRun struct {
	mu      sync.Mutex // guards the one-time mask and glyph builds
	font    *fontSlot
	text    string
	advance float32
	built   bool
	mask    []byte
	lcd     []byte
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
	pen  int64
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

const defaultRunBudget = 64 << 20

type runKey struct {
	slot *fontSlot
	text string
}

func runGet(s *fontSlot, text string) *TextRun {
	key := runKey{s, text}
	if e, ok := s.owner.runs.get(key); ok {
		return e
	}

	key.text = strings.Clone(text)

	e := &TextRun{font: s, text: key.text}

	e.layout, e.advance = layoutRun(s, key.text, true)

	// A run can outlive its slot in the family cache.
	return s.owner.runs.put(key, e, 192+s.backingBytes()+int64(len(text))+32*int64(cap(e.layout)))
}

// Mask returns a prepared run's coverage mask and layout.
func (e *TextRun) Mask() (mask []byte, w, h, ox, ascent int, ok bool) {
	if e == nil || e.mask == nil {
		return nil, 0, 0, 0, 0, false
	}

	return e.mask, e.mw, e.mh, e.ox, e.oy, true
}

// LCDMask returns read-only RGBA coverage for RGB stripes, or nil for grayscale runs.
func (e *TextRun) LCDMask() []byte {
	if e == nil {
		return nil
	}

	return e.lcd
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
	if e.mask == nil || e.font.flags&(FontUnderline|FontShadow|int(TextModeMask)) != 0 {
		return nil
	}

	return e.rasterizeGlyphs()
}

func (e *TextRun) fontsResident(tr *TextResources) bool {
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

func (e *TextRun) charge(bytes int64) {
	chargeText(e.font.owner.runs, runKey{e.font, e.text}, e, bytes)
}

// metrics sizes the padded mask from actual glyph ink as well as face metrics.
func (e *TextRun) metrics(raster *glyphRaster) (pad, above, mw, mh int) {
	s := e.font

	above = s.ascent

	below := s.height - s.ascent

	for _, g := range e.layout {
		if segments, err := raster.segments(g); err == nil {
			bounds := segments.Bounds()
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

	return pad, above, mw, mh
}

// build renders glyphs with per-face synthetic styles before adding the underline.
func (e *TextRun) build() {
	if e.advance > textPixelBudget {
		return
	}

	e.font.owner.glyphMu.Lock()
	defer e.font.owner.glyphMu.Unlock()

	s := e.font
	raster := e.font.owner.takeRaster()

	defer raster.release(&e.font.owner.rasters)

	pad, above, mw, mh := e.metrics(raster)
	if s.flags&FontShadow != 0 {
		pad++

		above++

		mw += 2
		mh += 2
	}

	if !textAreaFits(mw, mh) {
		return
	}

	mode := TextMode(s.flags) & TextModeMask
	scale := 1

	if mode&TextLCD != 0 {
		scale = 3
	}

	dst := image.NewGray(image.Rect(0, 0, mw*scale, mh))

	for _, g := range e.layout {
		dot := g.dot(pad, above)
		if mode&TextSnap != 0 {
			dot.X = fixed.I(dot.X.Round())
		}

		if !raster.draw(dst, g, dot, mode, scale) {
			s.notdefBox(dst, dot.X*fixed.Int26_6(scale), dot.Y, g.adv*fixed.Int26_6(scale))
		}
	}

	e.finishMask(dst, pad, above, mw, mh, mode)
}

func (e *TextRun) finishMask(dst *image.Gray, pad, above, mw, mh int, mode TextMode) {
	s := e.font
	mask := dst.Pix

	if mode&TextLCD != 0 {
		mask, e.lcd = lcdCoverage(dst, mode)
	} else if mode != 0 {
		for i, v := range mask {
			mask[i] = correctedCoverage(v, mode)
		}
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
		blurTextMask(mask, mw)

		e.lcd = nil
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

func (e *TextRun) rasterizeGlyphs() []TextGlyph {
	e.font.owner.glyphMu.Lock()
	defer e.font.owner.glyphMu.Unlock()

	raster := e.font.owner.takeRaster()

	defer raster.release(&e.font.owner.rasters)

	scratch := raster.gray(e.mw, e.mh)
	pixels := 0

	s := e.font
	for _, g := range e.layout {
		clear(scratch.Pix)

		dot := g.dot(e.ox, e.oy)
		if !raster.draw(scratch, g, dot, 0, 1) {
			s.notdefBox(scratch, dot.X, dot.Y, g.adv)
		}

		x0, y0, x1, y1, ok := inkBounds(scratch)
		if !ok {
			continue
		}

		pixels += (x1 - x0) * (y1 - y0)
		if pixels > textPixelBudget {
			e.glyphs = nil

			return nil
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
	} else {
		e.charge(int64(pixels) + 72*int64(cap(e.glyphs)))
	}

	return e.glyphs
}

// ASCII metrics in font units are shared by all sizes of one parsed face.
type asciiMetrics [utf8.RuneSelf]struct {
	id      sfnt.GlyphIndex
	advance fixed.Int26_6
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
	if nt == 0 {
		return false
	}

	dir := readAt(r, off+12, nt*16)
	if dir == nil {
		return false
	}

	for k := range nt {
		if string(dir[k*16:k*16+4]) == "kern" {
			return true
		}
	}

	return false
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
	_, advance := layoutRun(s, text, false)

	return advance
}

// Measurements walk the same pen as drawing without allocating a glyph layout.
func layoutRun(s *fontSlot, text string, record bool) ([]runGlyph, float32) {
	var runes []rune

	if utf8.ValidString(text) {
		runes = []rune(text)
	} else {
		runes = runRunes(text)
	}

	rs := newRunScript(runes, s.flags)

	var out []runGlyph

	if record {
		out = make([]runGlyph, 0, len(runes))
	}

	var pen int64

	prev := rune(-1)

	var prevFace *fontFace

	for i, r := range runes {
		r, ok := walkRune(r)
		if !ok {
			continue
		}

		face := s.pick(r, rs, asksEmoji(runes, i))
		if prev >= 0 && face == prevFace { // Kern only within a face.
			pen += int64(kernAdvance(face, prev, r))
		}

		adv := s.advanceFor(face, r) + face.emboldenStep()
		if TextMode(s.flags)&TextWholeAdvances != 0 {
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

func (g runGlyph) dot(pad, above int) fixed.Point26_6 {
	x := int64(pad)*64 + g.pen

	return fixed.Point26_6{X: fixed.Int26_6(max(math.MinInt32, min(math.MaxInt32, x))), Y: fixed.I(above)}
}

func (g runGlyph) hintedFont(mode TextMode) *PixelFont {
	if mode&TextHint != 0 && g.face.ppem <= 1<<15 {
		return g.face.hinted(g.r)
	}

	return nil
}
