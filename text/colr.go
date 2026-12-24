// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"image"
	"math"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/font/opentype/tables"
)

type colorGlyph struct {
	layer                 *colorLayer
	face                  *font.Face
	raster                *glyphRaster
	size                  image.Point
	budget, scratch, work int
	clipped, unbounded    bool
}

func transform(m tables.Affine2x3, x, y float32) (float32, float32) {
	return m.Xx*x + m.Xy*y + m.Dx, m.Yx*x + m.Yy*y + m.Dy
}

func compose(m, n tables.Affine2x3) tables.Affine2x3 {
	dx, dy := transform(m, n.Dx, n.Dy)

	return tables.Affine2x3{
		Xx: m.Xx*n.Xx + m.Xy*n.Yx, Xy: m.Xx*n.Xy + m.Xy*n.Yy,
		Yx: m.Yx*n.Xx + m.Yy*n.Yx, Yy: m.Yx*n.Xy + m.Yy*n.Yy, Dx: dx, Dy: dy,
	}
}

func transformed(paint tables.PaintTable, m tables.Affine2x3) (tables.PaintTable, tables.Affine2x3, bool) {
	switch p := paint.(type) {
	case tables.PaintTransform:
		return p.Paint, compose(m, p.Transform), true
	case tables.PaintTranslate:
		m.Dx, m.Dy = transform(m, float32(p.Dx), float32(p.Dy))

		return p.Paint, m, true
	case tables.PaintScale:
		return p.Paint, compose(m, tables.Affine2x3{Xx: float32(p.ScaleX) / 16384, Yy: float32(p.ScaleY) / 16384}), true
	case tables.PaintScaleAroundCenter:
		x, y := float32(p.ScaleX)/16384, float32(p.ScaleY)/16384

		return p.Paint, compose(
			m,
			tables.Affine2x3{Xx: x, Yy: y, Dx: float32(p.CenterX) * (1 - x), Dy: float32(p.CenterY) * (1 - y)},
		), true
	case tables.PaintScaleUniform:
		x := float32(p.Scale) / 16384

		return p.Paint, compose(m, tables.Affine2x3{Xx: x, Yy: x}), true
	case tables.PaintScaleUniformAroundCenter:
		x := float32(p.Scale) / 16384

		return p.Paint, compose(m, centered(tables.Affine2x3{Xx: x, Yy: x}, p.CenterX, p.CenterY)), true
	case tables.PaintRotate:
		return p.Paint, compose(m, rotation(p.Angle)), true
	case tables.PaintRotateAroundCenter:
		return p.Paint, compose(m, centered(rotation(p.Angle), p.CenterX, p.CenterY)), true
	case tables.PaintSkew:
		return p.Paint, compose(m, skew(p.XSkewAngle, p.YSkewAngle)), true
	case tables.PaintSkewAroundCenter:
		return p.Paint, compose(m, centered(skew(p.XSkewAngle, p.YSkewAngle), p.CenterX, p.CenterY)), true
	}

	return nil, m, false
}

func centered(m tables.Affine2x3, x, y int16) tables.Affine2x3 {
	dx, dy := transform(m, float32(x), float32(y))

	m.Dx, m.Dy = float32(x)-dx, float32(y)-dy

	return m
}

func rotation(angle tables.Fixed214) tables.Affine2x3 {
	s, c := math.Sincos(float64(angle) * math.Pi / 16384)

	return tables.Affine2x3{Xx: float32(c), Xy: -float32(s), Yx: float32(s), Yy: float32(c)}
}

func skew(x, y tables.Fixed214) tables.Affine2x3 {
	return tables.Affine2x3{
		Xx: 1,
		Yy: 1,
		Xy: -float32(math.Tan(float64(x) * math.Pi / 16384)),
		Yx: float32(math.Tan(float64(y) * math.Pi / 16384)),
	}
}

func (g *colorGlyph) render(dst []uint32, paint tables.PaintTable, m tables.Affine2x3) bool {
	g.unbounded = false

	return g.paint(dst, paint, m, 0) && (g.clipped || !g.unbounded)
}

func (g *colorGlyph) paint(dst []uint32, paint tables.PaintTable, m tables.Affine2x3, depth int) bool {
	if depth >= 64 || g.budget <= 0 {
		return false
	}

	g.budget--

	switch p := defaultPaint(paint).(type) {
	case tables.PaintColrLayersResolved:
		for _, l := range p {
			fill := tables.PaintSolid{PaletteIndex: l.PaletteIndex, Alpha: 16384}
			if !g.paint(dst, tables.PaintGlyph{GlyphID: l.GlyphID, Paint: fill}, m, depth+1) {
				return false
			}
		}
	case tables.PaintColrLayers:
		if uint64(p.FirstLayerIndex)+uint64(p.NumLayers) > math.MaxInt32 {
			return false
		}

		layers, err := g.face.COLR.LayerList.Resolve(p)
		if err != nil {
			return false
		}

		for _, layer := range layers {
			if !g.paint(dst, layer, m, depth+1) {
				return false
			}
		}
	case tables.PaintColrGlyph:
		return g.nested(dst, p.GlyphID, m, depth+1)
	case tables.PaintComposite:
		return g.composite(dst, p, m, depth+1)
	case tables.PaintGlyph:
		return g.glyph(dst, p, m, depth)
	default:
		if child, next, ok := transformed(p, m); ok {
			return g.paint(dst, child, next, depth+1)
		}

		g.unbounded = true

		return g.fill(dst, p, m, nil)
	}

	return true
}

func (g *colorGlyph) nested(dst []uint32, id uint16, m tables.Affine2x3, depth int) bool {
	c, ok := g.face.GlyphDataColor(font.GID(id))
	if _, legacy := c.Paint.(tables.PaintColrLayersResolved); !ok || legacy {
		return false
	}

	clip, ok := glyphClip(g.face, id)
	if !ok {
		return g.paint(dst, c.Paint, m, depth)
	}

	det := m.Xx*m.Yy - m.Xy*m.Yx
	if det == 0 || clip.XMin >= clip.XMax || clip.YMin >= clip.YMax {
		return true
	}

	g.work -= len(dst)
	if g.scratch < len(dst) || g.work < 0 {
		return false
	}

	g.scratch -= len(dst)

	pixels := make([]uint32, len(dst))
	outer := g.unbounded

	if !g.paint(pixels, c.Paint, m, depth) {
		return false
	}

	g.unbounded = outer
	for i, v := range pixels {
		x, y := float32(i%g.size.X)+0.5-m.Dx, float32(i/g.size.X)+0.5-m.Dy
		u, vv := (x*m.Yy-y*m.Xy)/det, (y*m.Xx-x*m.Yx)/det

		if u >= float32(clip.XMin) && u < float32(clip.XMax) && vv >= float32(clip.YMin) && vv < float32(clip.YMax) {
			dst[i] = over(v, dst[i])
		}
	}

	return true
}

func (g *colorGlyph) glyph(dst []uint32, p tables.PaintGlyph, m tables.Affine2x3, depth int) bool {
	paint, brush := defaultPaint(p.Paint), m
	for {
		child, next, ok := transformed(paint, brush)
		if !ok {
			break
		}

		if depth >= 64 || g.budget <= 0 {
			return false
		}

		g.budget--

		depth++

		paint, brush = defaultPaint(child), next
	}

	switch paint.(type) {
	case tables.PaintSolid, tables.PaintLinearGradient, tables.PaintRadialGradient, tables.PaintSweepGradient:
		if !g.outline(font.GID(p.GlyphID), m) {
			return false
		}

		return g.fill(dst, paint, brush, g.raster.mask.Pix)
	}

	if g.scratch < len(dst) {
		return false
	}

	g.scratch -= len(dst)

	layer := make([]uint32, len(dst))
	unbounded := g.unbounded

	ok := g.paint(layer, paint, brush, depth+1)

	g.unbounded = unbounded

	if !ok || !g.outline(font.GID(p.GlyphID), m) {
		return false
	}

	for i, v := range g.raster.mask.Pix {
		dst[i] = over(fade(layer[i], uint32(v)), dst[i])
	}

	return true
}

func (g *colorGlyph) outline(id font.GID, m tables.Affine2x3) bool {
	g.work -= g.size.X * g.size.Y
	if g.work < 0 {
		return false
	}

	outline, ok := g.face.GlyphDataOutline(id)
	if !ok {
		return false
	}

	z := g.raster
	z.path.Reset(g.size.X, g.size.Y)

	for _, s := range outline.Segments {
		for i, v := range s.Args {
			x, y := transform(m, v.X, v.Y)
			if !(x >= -65536 && x <= 65536 && y >= -65536 && y <= 65536) {
				return false
			}

			s.Args[i] = font.SegmentPoint{X: x, Y: y}
		}

		a, b, c := s.Args[0], s.Args[1], s.Args[2]
		switch s.Op {
		case opentype.SegmentOpMoveTo:
			z.path.MoveTo(a.X, a.Y)
		case opentype.SegmentOpLineTo:
			z.path.LineTo(a.X, a.Y)
		case opentype.SegmentOpQuadTo:
			z.path.QuadTo(a.X, a.Y, b.X, b.Y)
		case opentype.SegmentOpCubeTo:
			z.path.CubeTo(a.X, a.Y, b.X, b.Y, c.X, c.Y)
		}
	}

	z.rasterize(&z.path, g.size)

	return true
}

func (g *colorGlyph) composite(dst []uint32, p tables.PaintComposite, m tables.Affine2x3, depth int) bool {
	g.work -= len(dst)
	if g.scratch < 2*len(dst) || g.work < 0 {
		return false
	}

	g.scratch -= 2 * len(dst)

	back, src := make([]uint32, len(dst)), make([]uint32, len(dst))

	outer := g.unbounded

	g.unbounded = false

	if !g.paint(back, p.BackdropPaint, m, depth) {
		return false
	}

	backdrop := g.unbounded

	g.unbounded = false

	if !g.paint(src, p.SourcePaint, m, depth) {
		return false
	}

	op, unbounded := compositeOp(p.CompositeMode, g.unbounded, backdrop)
	if op == nil {
		return false
	}

	g.unbounded = outer || unbounded

	for i, s := range src {
		dst[i] = over(op(s, back[i]), dst[i])
	}

	return true
}

func (g *colorGlyph) fill(dst []uint32, paint tables.PaintTable, m tables.Affine2x3, mask []byte) bool {
	g.work -= len(dst)

	switch p := paint.(type) {
	case tables.PaintLinearGradient:
		g.work -= 64 * len(p.ColorLine.ColorStops)
	case tables.PaintRadialGradient:
		g.work -= 64 * len(p.ColorLine.ColorStops)
	case tables.PaintSweepGradient:
		g.work -= 64 * len(p.ColorLine.ColorStops)
	}

	if g.work < 0 {
		return false
	}

	var (
		color  uint32
		sample func(float64, float64) uint32
	)

	if solid, ok := paint.(tables.PaintSolid); ok {
		color, ok = g.paletteColor(solid.PaletteIndex, solid.Alpha)
		if !ok {
			return false
		}
	} else {
		sample = gradient(paint, g.paletteColor, m)
		if sample == nil {
			return false
		}
	}

	for i := range dst {
		if mask != nil && mask[i] == 0 {
			continue
		}

		if sample != nil {
			color = sample(float64(i%g.size.X)+0.5, float64(i/g.size.X)+0.5)
		}

		src := color
		if mask != nil {
			src = fade(src, uint32(mask[i]))
		}

		dst[i] = over(src, dst[i])
	}

	return true
}

func (g *colorGlyph) paletteColor(index uint16, alpha tables.Fixed214) (uint32, bool) {
	if index == math.MaxUint16 {
		g.layer.dynamic = true

		a := (255*uint32(max(0, min(alpha, 16384))) + 8192) / 16384

		return premultiply(g.layer.ink, a), true
	}

	return paletteColor(g.face.CPAL[0], index, alpha)
}
