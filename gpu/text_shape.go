// Text runs, shaping, layout and advances.
// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"bytes"
	"image"
	"image/color"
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

// shared: measurement and drawing reuse shaped runs for the same font slot and text.
var gRuns = newTextCache[runKey, *TextRun](defaultRunBudget - gSlots.budget)

type runKey struct {
	slot *fontSlot
	text string
}

func runGet(s *fontSlot, text string) *TextRun {
	key := runKey{s, text}
	if e, ok := gRuns.get(key); ok {
		return e
	}

	key.text = strings.Clone(text)

	e := &TextRun{font: s, text: key.text}

	e.layout, e.advance = layoutRun(s, key.text, true)

	// A run can outlive its slot in the family cache.
	return gRuns.put(key, e, 192+s.backingBytes()+int64(len(text))+32*int64(cap(e.layout)))
}

func (e *TextRun) fontsResident() bool {
	s := e.font
	if gSlots.peekLocked(slotKey{s.family, s.px, s.flags}) != s || !s.fontsResident() {
		return false
	}

	var prev *fontFace

	for _, g := range e.layout {
		if g.face != prev && g.face != e.font.primary && !g.face.fontsResident() {
			return false
		}

		prev = g.face
	}

	return true
}

func (e *TextRun) charge(bytes int64) {
	chargeText(gRuns, runKey{e.font, e.text}, e, bytes)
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

	if uint32(r) < utf8.RuneSelf && f.ascii[r].id != 0 {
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
		if f := groupFind(fallbackEmoji, style, int(r), s.px, rs); f != nil {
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

func (s *fontSlot) advanceFor(f *fontFace, r rune) fixed.Int26_6 {
	if uint32(r) < utf8.RuneSelf && f.ascii[r].id != 0 {
		return f.scaled(f.ascii[r].advance)
	}

	id, _ := f.sfnt.GlyphIndex(nil, r)
	units := fixed.Int26_6(f.sfnt.UnitsPerEm())

	if a, err := f.sfnt.GlyphAdvance(nil, id, units, font.HintingNone); err == nil {
		return f.scaled(a)
	}

	return fixed.I(s.px / 2)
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
