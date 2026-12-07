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
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"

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
	// Han characters draw as Japanese / Korean by their run's language.
	// The system faces they select await the font-folder index (dev. 24).
	FontHanJA = 1 << 4
	FontHanKO = 1 << 5
)

// registeredFont is one font added with AddFont (or the default).
type registeredFont struct {
	face   font.Face // at 64px, for metrics
	src    []byte    // parsed at each slot's size
	family string
	flags  int
}

var (
	gRegistered []*registeredFont
	gInter      *registeredFont
	gTextGen    uint
)

func interFont() *registeredFont {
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
	pf, err := opentype.Parse(data)
	if err != nil {
		return nil
	}
	face, err := opentype.NewFace(pf, &opentype.FaceOptions{Size: 64, DPI: 72})
	if err != nil {
		return nil
	}
	return &registeredFont{face: face, src: data, family: family, flags: flags}
}

// AddFont registers a TrueType/OpenType font (BUI_text_add_font) under
// family with style flags. Needed where the platform has no font
// folders; elsewhere it adds to them.
func AddFont(family string, flags int, data []byte) bool {
	r := newRegistered(family, flags, append([]byte(nil), data...)) // the C copies too
	if r == nil {
		return false
	}
	gRegistered = append(gRegistered, r)
	// BUI_text_add_font: the new face may replace a fallback
	gSlots = gSlots[:0]
	gRuns = map[runKey]*TextRun{}
	gTextGen++
	return true
}

// fontSlot is a (family list, size, style) resolved to a face.
type fontSlot struct {
	family    string
	flags     int
	px        int
	face      font.Face
	sfnt      *opentype.Font
	ppem      fixed.Int26_6
	primary   *fontFace
	fallbacks []*fontFace // the rest of the CSS list, in order
	ascent    int
	height    int
	synth     int // BOLD / ITALIC the face lacks
	embolden  float32
}

// fontFace is one face of a slot's font list (list_fallback).
type fontFace struct {
	face font.Face
	sfnt *opentype.Font
	ppem fixed.Int26_6
}

const (
	maxFontSlots = 240  // MAX_FONTS
	maxRuns      = 8192 // RUN_CAP
	maxRunFill   = 6000 // RUN_MAX_FILL
)

var gSlots []*fontSlot

// resolveFonts resolves a CSS family list "A, B, C" to registered
// faces in order (list_entry). Generic/keyword families are the
// embedded Inter; unknown names are skipped. The first face is the
// primary, the rest are per-glyph fallbacks.
func resolveFonts(family string, flags int) []*registeredFont {
	style := flags & (FontBold | FontItalic)
	var out []*registeredFont
	seen := func(r *registeredFont) bool {
		for _, x := range out {
			if x == r {
				return true
			}
		}
		return false
	}
	for _, name := range strings.Split(family, ",") {
		name = strings.Trim(name, " \t\"'")
		var found *registeredFont
		if name == "" || isGenericFamily(name) {
			found = interFont()
		} else {
			for pass := 0; pass < 2 && found == nil; pass++ {
				for _, r := range gRegistered {
					if !strings.EqualFold(r.family, name) {
						continue
					}
					if pass == 0 && r.flags&(FontBold|FontItalic) != style {
						continue
					}
					found = r
					break
				}
			}
		}
		if found != nil && !seen(found) {
			out = append(out, found)
		}
	}
	if len(out) == 0 {
		out = append(out, interFont())
	}
	return out
}

// isGenericFamily is list_entry's keyword mapping to the embedded face.
func isGenericFamily(name string) bool {
	switch strings.ToLower(name) {
	case "inter", "sans-serif", "sans", "system-ui", "ui-sans-serif", "serif", "monospace", "tkdefaultfont":
		return true
	}
	return false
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
	for _, s := range gSlots {
		if s.px == px && s.flags == flags && s.family == key {
			return s
		}
	}
	list := resolveFonts(key, flags)
	if len(list) == 0 {
		return nil
	}
	r := list[0]
	if len(gSlots) >= maxFontSlots { // fonts_flush at MAX_FONTS
		gSlots = gSlots[:0]
		gRuns = map[runKey]*TextRun{}
		gTextGen++
	}
	pf := opentypeMustParse(r.src)
	face, err := opentype.NewFace(pf, &opentype.FaceOptions{Size: float64(px), DPI: 72})
	if err != nil {
		return nil
	}
	style := flags & (FontBold | FontItalic)
	have := style & r.flags
	synth := style &^ have
	s := &fontSlot{
		family: key,
		flags:  flags,
		px:     px,
		face:   face,
		sfnt:   pf,
		ppem:   fixed.I(px),
		synth:  synth,
	}
	s.primary = &fontFace{face: face, sfnt: pf, ppem: fixed.I(px)}
	for _, fb := range list[1:] { // list_fallback loads only used faces
		fpf := opentypeMustParse(fb.src)
		if fpf == nil {
			continue
		}
		ff, err := opentype.NewFace(fpf, &opentype.FaceOptions{Size: float64(px), DPI: 72})
		if err != nil {
			continue
		}
		s.fallbacks = append(s.fallbacks, &fontFace{face: ff, sfnt: fpf, ppem: fixed.I(px)})
	}
	if synth&FontBold != 0 {
		if px < 24 {
			s.embolden = 1
		} else {
			s.embolden = float32(px) / 24
		}
	}
	m := face.Metrics()
	s.ascent = ceil26(m.Ascent)
	s.height = s.ascent + ceil26(m.Descent)
	gSlots = append(gSlots, s)
	return s
}

func opentypeMustParse(src []byte) *opentype.Font {
	f, err := opentype.Parse(src)
	if err != nil {
		return nil
	}
	return f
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
	font    *fontSlot
	text    string
	advance float32
	built   bool
	mask    []byte
	mw, mh  int
	ox, oy  int // ox: left padding baked into the mask; oy: baseline row
}

var gRuns = map[runKey]*TextRun{}

type runKey struct {
	slot *fontSlot
	text string
}

func runGet(s *fontSlot, text string) *TextRun {
	if len(gRuns) >= maxRunFill { // runs_flush
		gRuns = map[runKey]*TextRun{}
		gTextGen++
	}
	key := runKey{s, text}
	if e, ok := gRuns[key]; ok {
		return e
	}
	e := &TextRun{font: s, text: text}
	e.advance = measureRun(s, text)
	gRuns[key] = e
	return e
}

// faceFor is glyph_walk's per-glyph choice: the primary when it has the
// code point, else the first list fallback that does.
func (s *fontSlot) faceFor(r rune) *fontFace {
	if s.primary == nil || s.sfnt == nil {
		return s.primary
	}
	if g, err := s.sfnt.GlyphIndex(nil, r); err == nil && g != 0 {
		return s.primary
	}
	for _, f := range s.fallbacks {
		if f.sfnt == nil {
			continue
		}
		if g, err := f.sfnt.GlyphIndex(nil, r); err == nil && g != 0 {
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

// emboldenStep is the synthetic-bold spacing glyph_walk adds per glyph.
func (s *fontSlot) emboldenStep() fixed.Int26_6 {
	if s.embolden <= 0 {
		return 0
	}
	return fixed.Int26_6(s.embolden*64 + 0.5)
}

// measureRun is the glyph_walk model: per-rune advances plus kerning,
// the walk pre-filter, and the synthetic-bold spacing, with the same
// fractional pen the drawing walks.
func measureRun(s *fontSlot, text string) float32 {
	pen := fixed.I(0)
	prev := rune(-1)
	var prevFace *fontFace
	for _, r := range text {
		r, ok := walkRune(r)
		if !ok {
			continue
		}
		face := s.faceFor(r)
		if prev >= 0 && face == prevFace { // glyph_walk kerns within a face only
			pen += face.face.Kern(prev, r)
		}
		pen += s.advanceFor(face, r)
		pen += s.emboldenStep()
		prev, prevFace = r, face
	}
	return float32(math.Floor(float64(flt26(pen)) + 0.5))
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

// notdefBox draws the tofu box the .notdef glyph would show.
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
func TextGeneration() uint { return gTextGen }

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
	if !e.built {
		e.built = true
		if e.advance > 0 {
			e.build()
		}
	}
	if e.mask == nil {
		return nil, e.advance
	}
	return e, e.advance
}

// build is be_build: draw the run into its coverage mask, apply
// synthetic bold smearing and italic shear, and the underline.
func (e *TextRun) build() {
	s := e.font
	// the mask spans every glyph drawn (be_build grows above/below from
	// the actual ink, not only the face metrics)
	above := s.ascent
	below := s.height - s.ascent
	for _, r := range e.text {
		r, ok := walkRune(r)
		if !ok {
			continue
		}
		if bounds, _, ok2 := s.faceFor(r).face.GlyphBounds(r); ok2 {
			if ga := ceil26(-bounds.Min.Y); ga > above {
				above = ga
			}
			if gd := ceil26(bounds.Max.Y); gd > below {
				below = gd
			}
		}
	}
	pad := 2 + s.px/4 // bearings / italic overhang
	mw := int(e.advance) + pad*2
	mh := above + below + 1

	dst := image.NewGray(image.Rect(0, 0, mw, mh))
	// the same fractional-pen walk as measureRun (glyph_walk): Glyph
	// rasterizes at the sub-pixel dot, as the C's quarter-pixel phases
	pen := fixed.I(0)
	prev := rune(-1)
	var prevFace *fontFace
	dot := fixed.Point26_6{X: fixed.I(pad), Y: fixed.I(above)}
	white := image.NewUniform(color.Gray{255})
	for _, r := range e.text {
		r, ok := walkRune(r)
		if !ok {
			continue
		}
		face := s.faceFor(r)
		if prev >= 0 && face == prevFace {
			pen += face.face.Kern(prev, r)
		}
		dot.X = fixed.I(pad) + pen
		_, haveAdv := face.face.GlyphAdvance(r)
		dr, glyphMask, maskp, advance, ok2 := face.face.Glyph(dot, r)
		if haveAdv && ok2 {
			draw.DrawMask(dst, dr, white, image.Point{}, glyphMask, maskp, draw.Over)
		} else {
			// the face lacks the rune: glyph_walk advances by .notdef and
			// be_build draws its box
			s.notdefBox(dst, dot.X, fixed.I(above), s.advanceFor(face, r))
			advance = s.advanceFor(face, r)
		}
		pen += advance
		pen += s.emboldenStep()
		prev, prevFace = r, face
	}

	mask := dst.Pix
	if s.synth&FontBold != 0 {
		// synthetic bold: the row smeared right by the embolden amount
		if smask := int(s.embolden + 0.5); smask > 0 {
			for y := 0; y < mh; y++ {
				row := mask[y*mw : (y+1)*mw]
				out := make([]byte, mw)
				for x := 0; x < mw; x++ {
					c := row[x]
					for j := 1; j <= smask; j++ {
						if x-j >= 0 && row[x-j] > c {
							c = row[x-j]
						}
					}
					out[x] = c
				}
				copy(row, out)
			}
		}
	}
	if s.synth&FontItalic != 0 {
		// shear about the baseline (build_glyph): per pixel above it,
		// splitting coverage between two pixels
		const shear = 0.2
		for y := 0; y < mh; y++ {
			row := mask[y*mw : (y+1)*mw]
			out := make([]byte, mw)
			sh := float32(above-y) * shear
			si := int(math.Floor(float64(sh)))
			fr := int((sh - float32(si)) * 256)
			for x := 0; x < mw; x++ {
				c := int(row[x])
				if c == 0 {
					continue
				}
				hi := (c * fr) >> 8
				lo := c - hi
				if mx := x + si; mx >= 0 && mx < mw {
					if v := int(out[mx]) + lo; v > 255 {
						out[mx] = 255
					} else {
						out[mx] = byte(v)
					}
				}
				if hi != 0 {
					if mx := x + si + 1; mx >= 0 && mx < mw {
						if v := int(out[mx]) + hi; v > 255 {
							out[mx] = 255
						} else {
							out[mx] = byte(v)
						}
					}
				}
			}
			copy(row, out)
		}
	}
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

// Mask returns a prepared run's coverage mask and layout (BUI_text_run_mask).
func (e *TextRun) Mask() (mask []byte, w, h, ox, ascent int, ok bool) {
	if e == nil || e.mask == nil {
		return nil, 0, 0, 0, 0, false
	}
	return e.mask, e.mw, e.mh, e.ox, e.oy, true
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
	if s == nil {
		return 0, 0, 0, false
	}
	m := s.face.Metrics()
	const em = float32(64)
	return flt26(m.Ascent) / em, flt26(m.Descent) / em,
		flt26(m.Height-m.Ascent-m.Descent) / em, true
}
