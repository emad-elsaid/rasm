// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"image"
	"image/draw"
	"sync"
	"unsafe"

	"github.com/emad-elsaid/rasm/internal/scalar"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

const maxScratchBytes = 1 << 20

type glyphRaster struct {
	buf          sfnt.Buffer
	path         vector.Rasterizer
	mask         image.Alpha
	scratch      image.Gray
	peak         int
	segmentBytes int64
	resetBuffer  bool
}

func (z *glyphRaster) release(pool *sync.Pool) {
	// Count the alpha mask and both possible vector coverage buffers.
	if int64(cap(z.scratch.Pix))+9*int64(cap(z.mask.Pix))+z.segmentBytes > maxScratchBytes {
		return
	}

	if z.peak < cap(z.mask.Pix)/4 {
		z.mask = image.Alpha{}
		z.path = vector.Rasterizer{}
	}

	z.peak = 0
	if z.resetBuffer {
		z.buf = sfnt.Buffer{}
		z.segmentBytes = 0
		z.resetBuffer = false
	}

	pool.Put(z)
}

func (z *glyphRaster) gray(w, h int) *image.Gray {
	pix := z.scratch.Pix
	if cap(pix) < w*h || w*h < cap(pix)/4 {
		pix = make([]byte, w*h)
	}

	z.scratch = image.Gray{Pix: pix[:w*h], Stride: w, Rect: image.Rect(0, 0, w, h)}

	return &z.scratch
}

func (z *glyphRaster) verticalBounds(g runGlyph) (minY, maxY fixed.Int26_6) {
	var cached *[2]fixed.Int26_6

	if g.shape == nil && g.r >= 0 && g.r < rune(len(g.face.vertical)) {
		cached = &g.face.vertical[g.r]
		if cached[0] != cached[1] {
			return cached[0], cached[1]
		}
	}

	segments, err := z.segments(g)
	if err != nil {
		return 0, 0
	}

	bounds := segments.Bounds()
	if g.shape != nil {
		bounds = bounds.Add(g.shape.offset)
	}

	if cached != nil {
		cached[0], cached[1] = bounds.Min.Y, bounds.Max.Y
	}

	return bounds.Min.Y, bounds.Max.Y
}

func (z *glyphRaster) segments(g runGlyph) (sfnt.Segments, error) {
	f := g.face
	// The CFF interpreter in sfnt.Buffer may retain a reference to the font.
	if len(f.data) < 4 || string(f.data[:4]) != "\x00\x01\x00\x00" {
		z.resetBuffer = true
	}

	var id sfnt.GlyphIndex

	if g.shape != nil {
		id = g.shape.id
	} else {
		var err error

		id, err = f.sfnt.GlyphIndex(&z.buf, g.r)
		if err != nil {
			return nil, err
		}
	}

	ppem := f.ppem
	if ppem > 1<<15 {
		ppem = fixed.Int26_6(f.sfnt.UnitsPerEm())
	}

	segments, err := f.sfnt.LoadGlyph(&z.buf, id, ppem, nil)
	if err != nil {
		z.resetBuffer = true

		return nil, err
	}

	z.segmentBytes = int64(cap(segments)) * int64(unsafe.Sizeof(sfnt.Segment{}))
	if ppem == f.ppem {
		return segments, nil
	}

	for i := range segments {
		for j, p := range segments[i].Args {
			segments[i].Args[j] = fixed.Point26_6{X: f.scaled(p.X), Y: f.scaled(p.Y)}
		}
	}

	return segments, nil
}

func (z *glyphRaster) draw(dst *image.Gray, g runGlyph, dot fixed.Point26_6, mode Mode, scale int) bool {
	h := g.hintedFont(mode)

	var (
		segments sfnt.Segments
		bounds   fixed.Rectangle26_6
	)

	path := &z.path

	if h != nil {
		path = &h.path
		bounds = h.glyph.Bounds
		bounds.Min.Y, bounds.Max.Y = -bounds.Max.Y, -bounds.Min.Y
	} else {
		var err error

		segments, err = z.segments(g)
		if err != nil {
			return false
		}

		bounds = segments.Bounds()
	}

	bounds = bounds.Add(dot)

	dr := image.Rect(bounds.Min.X.Floor(), bounds.Min.Y.Floor(), bounds.Max.X.Ceil(), bounds.Max.Y.Ceil())

	if dr.Empty() {
		return true
	}

	if !textAreaFits(dr.Dx(), dr.Dy()) {
		return false
	}

	x, y := flt26(dot.X-fixed.I(dr.Min.X)), flt26(dot.Y-fixed.I(dr.Min.Y))

	dr.Min.X *= scale
	dr.Max.X *= scale

	z.peak = max(z.peak, dr.Dx()*dr.Dy())
	path.Reset(dr.Dx(), dr.Dy())

	if h != nil {
		h.outline(x, y, float32(scale))
	} else {
		z.outline(segments, x, y, float32(scale))
	}

	z.rasterize(path, dr.Size())

	if mode == 0 {
		blitGlyph(dst, &z.mask, dr, dot.Y.Round(), g.face)
	} else {
		blitScaled(dst, &z.mask, dr, dot.Y.Round(), g.face, scale, false)
	}

	return true
}

func (z *glyphRaster) outline(segments sfnt.Segments, x, y, scale float32) {
	for _, s := range segments {
		a, b, c := s.Args[0], s.Args[1], s.Args[2]
		ax, ay := (x+flt26(a.X))*scale, y+flt26(a.Y)

		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			z.path.MoveTo(ax, ay)
		case sfnt.SegmentOpLineTo:
			z.path.LineTo(ax, ay)
		case sfnt.SegmentOpQuadTo:
			z.path.QuadTo(ax, ay, (x+flt26(b.X))*scale, y+flt26(b.Y))
		case sfnt.SegmentOpCubeTo:
			z.path.CubeTo(ax, ay, (x+flt26(b.X))*scale, y+flt26(b.Y), (x+flt26(c.X))*scale, y+flt26(c.Y))
		}
	}
}

func (z *glyphRaster) rasterize(path *vector.Rasterizer, size image.Point) {
	n := size.X * size.Y
	if cap(z.mask.Pix) < n {
		z.mask.Pix = make([]byte, n)
	}

	z.mask.Pix = z.mask.Pix[:n]
	z.mask.Stride = size.X
	z.mask.Rect = image.Rectangle{Max: size}
	path.DrawOp = draw.Src
	path.Draw(&z.mask, z.mask.Rect, image.Opaque, image.Point{})
}

func lcdCoverage(dst *image.Gray, mode Mode) (grayscale, subpixel []byte) {
	w := dst.Stride / 3
	mask := make([]byte, len(dst.Pix)/3)
	lcd := make([]byte, len(mask)*4)

	for y := range dst.Rect.Dy() {
		row := dst.Pix[y*dst.Stride:][:dst.Stride]
		for x := range w {
			i := y*w + x
			j := 3 * x
			a := scalar.ClampByte((int(row[j]) + int(row[j+1]) + int(row[j+2]) + 1) / 3)

			mask[i] = correctedCoverage(a, mode)
			for k := range 3 {
				lcd[4*i+k] = correctedCoverage(lcdSample(row, j+k), mode)
			}

			lcd[4*i+3] = mask[i]
		}
	}

	return mask, lcd
}
