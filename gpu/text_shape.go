// Text runs, shaping, layout and advances.
// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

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
