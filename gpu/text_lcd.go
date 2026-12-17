// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"image"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

type glyphRaster struct {
	buf  sfnt.Buffer
	path vector.Rasterizer
	mask image.Alpha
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

func (z *glyphRaster) draw(dst *image.Gray, g runGlyph, dot fixed.Point26_6, mode TextMode, scale int) bool {
	var h *PixelFont
	if mode&TextHint != 0 {
		h = g.face.hinted(g.r)
	}
	var segments sfnt.Segments
	var bounds fixed.Rectangle26_6
	path := &z.path
	if h != nil {
		path = &h.path
		bounds = h.glyph.Bounds
		bounds.Min.Y, bounds.Max.Y = -bounds.Max.Y, -bounds.Min.Y
	} else {
		id, err := g.face.sfnt.GlyphIndex(&z.buf, g.r)
		if err != nil {
			return false
		}
		segments, err = g.face.sfnt.LoadGlyph(&z.buf, id, g.face.ppem, nil)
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
	x, y := flt26(dot.X)-float32(dr.Min.X), flt26(dot.Y)-float32(dr.Min.Y)
	dr.Min.X *= scale
	dr.Max.X *= scale
	path.Reset(dr.Dx(), dr.Dy())
	if h != nil {
		h.outline(x, y, float32(scale))
	} else {
		z.outline(segments, x, y, float32(scale))
	}
	z.rasterize(path, dr.Size())
	blitScaled(dst, &z.mask, image.Point{}, dr, dot.Y.Round(), g.face, scale, false)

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

func lcdCoverage(dst *image.Gray, mode TextMode) ([]byte, []byte) {
	w := dst.Stride / 3
	mask := make([]byte, len(dst.Pix)/3)
	lcd := make([]byte, len(mask)*4)

	for y := range dst.Rect.Dy() {
		row := dst.Pix[y*dst.Stride:][:dst.Stride]
		for x := range w {
			i := y*w + x
			j := 3 * x
			a := byte((int(row[j]) + int(row[j+1]) + int(row[j+2]) + 1) / 3)

			mask[i] = correctedCoverage(a, mode)
			for k := range 3 {
				lcd[4*i+k] = correctedCoverage(byte(lcdSample(row, j+k)), mode)
			}
			lcd[4*i+3] = mask[i]
		}
	}

	return mask, lcd
}

func blendLCD(dst uint32, p paint, mask []byte) uint32 {
	if mask[0]|mask[1]|mask[2] == 0 {
		return dst
	}
	out := dst & 0xff000000

	for i := range 3 {
		a := uint32(mask[i])
		f := uint32(p.a) * (a + (a >> 7)) >> 8
		out |= blend(dst, p.rgb, f, false) & (0xff0000 >> (8 * i))
	}

	return out
}
