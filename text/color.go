// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"bytes"
	"image"
	"math"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype/tables"
	"golang.org/x/image/math/fixed"
)

type colorLayer struct {
	pixels  []uint32
	ink     uint32
	dynamic bool
}

func premultiply(rgb, a uint32) uint32 {
	out := a << 24
	for shift := 0; shift < 24; shift += 8 {
		out |= ((rgb>>shift&255)*a + 127) / 255 << shift
	}

	return out
}

func bitmapBounds(g runGlyph, dot fixed.Point26_6) image.Rectangle {
	f := g.face.shape.face
	ext, ok := f.GlyphExtents(font.GID(g.shape.id))

	if !ok || ext.Width <= 0 || ext.Height >= 0 {
		return image.Rectangle{}
	}

	scale := flt26(g.face.ppem) / float32(f.Upem())
	x := dot.X.Round() + int(math.Round(float64(ext.XBearing*scale)))
	y := dot.Y.Round() - int(math.Round(float64(ext.YBearing*scale)))
	w := max(1, int(math.Round(float64(ext.Width*scale))))
	h := max(1, int(math.Round(float64(-ext.Height*scale))))

	return image.Rect(x, y, x+w, y+h)
}

func (l *colorLayer) draw(z *glyphRaster, g runGlyph, dot fixed.Point26_6, w, h int) bool {
	f := g.face.shape.face
	id := font.GID(g.shape.id)

	if f.COLR != nil && len(f.CPAL) > 0 {
		if color, ok := f.GlyphDataColor(id); ok && l.paint(z, g, dot, w, h, color.Paint) {
			return true
		}
	}

	if !g.face.shape.bitmap {
		return false
	}

	bm, ok := f.GlyphDataBitmap(id)
	if !ok || !textAreaFits(bm.Width, bm.Height) {
		return false
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(bm.Data))
	if err != nil || cfg.Width != bm.Width || cfg.Height != bm.Height {
		return false
	}

	img, _, err := image.Decode(bytes.NewReader(bm.Data))
	if err != nil {
		return false
	}

	if l.pixels == nil {
		l.pixels = make([]uint32, w*h)
	}

	box := bitmapBounds(g, dot)
	area := box.Intersect(image.Rect(0, 0, w, h))

	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			sx, sy := (x-box.Min.X)*bm.Width/box.Dx(), (y-box.Min.Y)*bm.Height/box.Dy()
			r, g, b, a := img.At(sx, sy).RGBA()

			at := y*w + x

			l.pixels[at] = over(a>>8<<24|r>>8<<16|g>>8<<8|b>>8, l.pixels[at])
		}
	}

	return true
}

func glyphClip(face *font.Face, id uint16) (tables.ClipBoxFormat1, bool) {
	box, ok := face.COLR.ClipList.Search(id)
	switch b := box.(type) {
	case tables.ClipBoxFormat1:
		return b, ok
	case tables.ClipBoxFormat2:
		return tables.ClipBoxFormat1{XMin: b.XMin, YMin: b.YMin, XMax: b.XMax, YMax: b.YMax}, ok
	}

	return tables.ClipBoxFormat1{}, false
}

func colorBounds(g runGlyph, dot fixed.Point26_6, w, h int, scale float32) (image.Rectangle, bool) {
	if clip, ok := glyphClip(g.face.shape.face, uint16(g.shape.id)); ok {
		if clip.XMin >= clip.XMax || clip.YMin >= clip.YMax {
			return image.Rectangle{}, true
		}

		x, y := flt26(dot.X), flt26(dot.Y)
		area := image.Rect(
			int(math.Floor(float64(x+scale*float32(clip.XMin)))),
			int(math.Floor(float64(y-scale*float32(clip.YMax)))),
			int(math.Ceil(float64(x+scale*float32(clip.XMax)))),
			int(math.Ceil(float64(y-scale*float32(clip.YMin)))),
		)

		return area.Intersect(image.Rect(0, 0, w, h)), true
	}

	em := g.face.ppem.Ceil()
	left := max(0, dot.X.Floor()-em)
	right := min(w, dot.X.Ceil()+g.adv.Ceil()+em)

	return image.Rectangle{Min: image.Pt(left, 0), Max: image.Pt(right, h)}, false
}

func (l *colorLayer) paint(z *glyphRaster, g runGlyph, dot fixed.Point26_6, w, h int, root tables.PaintTable) bool {
	scale := flt26(g.face.ppem) / float32(g.face.shape.face.Upem())
	area, clipped := colorBounds(g, dot, w, h, scale)

	if area.Empty() {
		return true
	}

	p := colorGlyph{
		layer:   l,
		face:    g.face.shape.face,
		raster:  z,
		size:    area.Size(),
		clipped: clipped,
		work:    4 * textPixelBudget,
		budget:  4096,
		scratch: textPixelBudget,
	}
	m := tables.Affine2x3{
		Xx: scale,
		Yy: -scale,
		Dx: flt26(dot.X) - float32(area.Min.X),
		Dy: flt26(dot.Y) - float32(area.Min.Y),
	}
	pixels := make([]uint32, p.size.X*p.size.Y)

	if !p.render(pixels, root, m) {
		return false
	}

	if l.pixels == nil {
		l.pixels = make([]uint32, w*h)
	}

	for i, src := range pixels {
		at := (area.Min.Y+i/p.size.X)*w + area.Min.X + i%p.size.X

		l.pixels[at] = over(src, l.pixels[at])
	}

	return true
}

func fade(c, a uint32) uint32 {
	var out uint32

	for shift := 0; shift < 32; shift += 8 {
		out |= ((c>>shift&255)*a + 127) / 255 << shift
	}

	return out
}

func over(src, dst uint32) uint32 {
	if src>>24 == 255 || dst == 0 {
		return src
	}

	if src == 0 {
		return dst
	}

	return mixLight(src, dst, float64(src>>24), float64(dst>>24)*float64(255-src>>24)/255)
}
