// Glyph masks, coverage, metrics and Raster text drawing.
// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"bytes"
	"image"
	"math"
	"sync"

	"golang.org/x/image/math/fixed"
)

// TextNative is BUI_text_native: the software text engine is built in.
func TextNative() bool {
	return true
}

// TextGeneration is BUI_text_generation: prepared runs stay valid
// while it is unchanged.
func TextGeneration() uint {
	return uint(gTextGen.Load())
}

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
func (e *TextRun) metrics() (pad, above, mw, mh int) {
	s := e.font
	above = s.ascent
	below := s.height - s.ascent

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

	return pad, above, mw, mh
}

// build is be_build: draw the run into its coverage mask in each glyph's
// own face's synthetic style, then the underline.
func (e *TextRun) build() {
	glyphMu.Lock()
	defer glyphMu.Unlock()
	s := e.font
	pad, above, mw, mh := e.metrics()
	if s.flags&FontShadow != 0 {
		pad++
		above++
		mw += 2
		mh += 2
	}
	mode := TextMode(s.flags) & TextModeMask
	scale := 1
	if mode&TextLCD != 0 {
		scale = 3
	}
	dst := image.NewGray(image.Rect(0, 0, mw*scale, mh))
	var raster glyphRaster

	for _, g := range e.layout {
		dot := fixed.Point26_6{X: fixed.I(pad) + g.pen, Y: fixed.I(above)}
		if mode&TextSnap != 0 {
			dot.X = fixed.I(dot.X.Round())
		}
		if mode != 0 {
			if !raster.draw(dst, g, dot, mode, scale) {
				s.notdefBox(dst, dot.X*fixed.Int26_6(scale), dot.Y, g.adv*fixed.Int26_6(scale))
			}
			continue
		}
		dr, glyphMask, maskp, _, _ := g.face.face.Glyph(dot, g.r)
		if glyphMask != nil {
			// Glyph rasterizes the .notdef outline for a rune the face
			// lacks and reports ok=false: glyph_walk draws it, not a box
			blitGlyph(dst, glyphMask, maskp, dr, above, g.face)
		} else {
			s.notdefBox(dst, dot.X, fixed.I(above), s.advanceFor(g.face, g.r))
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

		y0 := above + (s.height-s.ascent)/2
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

// Blender's gpu_shader_text applies the separable 1:2:1 kernel before blending.
func blurTextMask(mask []byte, width int) {
	for y := 0; y < len(mask); y += width {
		prev := 0

		for x := y; x < y+width-1; x++ {
			v := int(mask[x])
			mask[x] = byte((prev + 2*v + int(mask[x+1]) + 2) / 4)
			prev = v
		}
		mask[y+width-1] = byte((prev + 2) / 4)
	}

	for x := range width {
		prev := 0

		for i := x; i < len(mask)-width; i += width {
			v := int(mask[i])
			mask[i] = byte((prev + 2*v + int(mask[i+width]) + 2) / 4)
			prev = v
		}
		mask[len(mask)-width+x] = byte((prev + 2) / 4)
	}
}

// blitGlyph composites one glyph as build_glyph: the smear of synthetic
// bold and the shear of synthetic italic are the glyph's own face's.
func blitGlyph(dst *image.Gray, mask image.Image, maskp image.Point, dr image.Rectangle, baseline int, face *fontFace) {
	blitScaled(dst, mask, maskp, dr, baseline, face, 1, true)
}

func blitScaled(
	dst *image.Gray,
	mask image.Image,
	maskp image.Point,
	dr image.Rectangle,
	baseline int,
	face *fontFace,
	scale int,
	gamma bool,
) {
	mh := dst.Rect.Dy()
	gw, gh := dr.Dx(), dr.Dy()
	if gw <= 0 || gh <= 0 {
		return
	}
	smear := int(face.embolden+0.5) * scale
	shear := float32(0)
	if face.synth&FontItalic != 0 {
		shear = 0.2 * float32(scale)
	}

	for y := range gh {
		my := dr.Min.Y + y
		if my < 0 || my >= mh {
			continue
		}
		// shear about the baseline, splitting coverage between two pixels
		sh := float32(baseline-my) * shear
		si := int(math.Floor(float64(sh)))
		fr := int((sh - float32(si)) * 256)

		for x := range gw + smear {
			c := smearedCoverage(mask, maskp, x, y, gw, smear)
			if gamma {
				c = int(textGamma[c])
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

func smearedCoverage(mask image.Image, maskp image.Point, x, y, gw, smear int) int {
	c := 0

	for j := 0; j <= smear; j++ {
		sx := x - j
		if sx >= 0 && sx < gw {
			if v := glyphCoverage(mask, maskp.X+sx, maskp.Y+y); v > c {
				c = v
			}
		}
	}

	return c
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

		return int(a.Pix[a.PixOffset(x, y)])
	}
	if !image.Pt(x, y).In(m.Bounds()) {
		return 0
	}
	_, _, _, al := m.At(x, y).RGBA()

	return int(al >> 8)
}

func addCoverage(dst *image.Gray, x, y, c int) {
	if c <= 0 || x < 0 || y < 0 {
		return
	}
	if x >= dst.Rect.Dx() || y >= dst.Rect.Dy() {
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
	glyphMu.Lock()
	defer glyphMu.Unlock()
	pad, above, mw, mh := e.metrics()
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
		for j := range i {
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
	for y := range img.Rect.Dy() {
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
	if r.sink != nil {
		r.sink.Font(family, r.textFlags(flags))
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
	flags := r.textFlags(r.fontFlags)
	if fontGet(r.fontFamily, flags, size) == nil {
		return false
	}
	run, _ := PrepareText(r.fontFamily, flags, size, text)
	if run != nil {
		r.DrawTextRun(x, y, run, rgba)
	}

	return true
}

// DrawTextRun draws a prepared run at the baseline x, y
// (BUI_raster_text_run).
func (r *Raster) DrawTextRun(x, y float32, run *TextRun, rgba [4]float32) {
	if run == nil || run.font == nil {
		return
	}
	f := run.font
	flags := r.textFlags(f.flags)
	if r.sink != nil {
		if f.family != r.fontFamily || flags != r.textFlags(r.fontFlags) {
			r.sink.Font(f.family, flags)
			defer r.sink.Font(r.fontFamily, r.textFlags(r.fontFlags))
		}
		r.streamText(x, y, run.text, float32(f.px), rgba)

		return
	}
	if flags != f.flags {
		run, _ = PrepareText(f.family, flags, float32(f.px), run.text)
	}
	r.drawTextRunKeep(x, y, run, rgba, r.alpha != 0)
}

func (r *Raster) textFlags(flags int) int {
	if r.alpha != 0 {
		return flags &^ int(TextLCD)
	}

	return flags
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
			if run.lcd != nil {
				i := 4 * (midx + px)
				row[px] = blendLCD(row[px], p, run.lcd[i:i+4])
				continue
			}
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

// MeasureText uses the attached backend's metrics when it provides them.
func (r *Raster) MeasureText(family string, flags int, size float32, text string) (float32, bool) {
	if measure := r.MeasureTextFunc(); measure != nil {
		return measure(family, flags, size, text)
	}

	return MeasureText(family, flags, size, text)
}

// MeasureTextFunc returns the backend metric callback, if one is attached.
func (r *Raster) MeasureTextFunc() func(string, int, float32, string) (float32, bool) {
	if r == nil || r.sink == nil {
		return nil
	}
	if s := sinkFunc(r.sink); s != nil && s.MeasureTextFunc == nil {
		return nil
	}

	return r.sink.MeasureText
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
	if a, d, g, units := faceUnits(f); units > 0 {
		upem := float32(units)

		return float32(a) / upem, float32(d) / upem, float32(g) / upem, true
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
	if a, d, _, units := faceUnits(f); units > 0 {
		upem := float64(units)
		asc := int(math.Ceil(float64(a)*px/upem - 0.01))
		des := int(math.Ceil(float64(d)*px/upem - 0.01))

		return asc, asc + des
	}
	m := f.face.Metrics()
	a := ceil26(m.Ascent)

	return a, a + ceil26(m.Descent)
}

func faceUnits(f *fontFace) (int, int, int, int) {
	if f.data == nil || f.sfnt == nil {
		return 0, 0, 0, 0
	}
	ta, td, g, wa, wd, ok := os2Metrics(f.data, f.index)
	if !ok {
		return 0, 0, 0, 0
	}
	units := int(f.sfnt.UnitsPerEm())
	if wa > 0 || wd > 0 {
		return wa, wd, g, units
	}

	return ta, -td, g, units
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

	for k := range nt {
		t := dir[k*16:]
		if string(t[:4]) != "OS/2" {
			continue
		}
		n := min(int(be32(t[12:])), 78)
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
