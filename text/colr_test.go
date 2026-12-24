// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"image"
	"math"
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype/tables"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/sfnt"
)

func TestColorGlyph_Render(t *testing.T) {
	primary := fontsIn(t.TempDir()).fontGet("", 0, 32).primary
	face := shapingFace(primary)

	face.CPAL = font.CPAL{{{Red: 255, Alpha: 255}, {Blue: 255, Alpha: 255}}}

	g := colorGlyph{
		layer:   &colorLayer{ink: 0x00ff00},
		face:    face,
		raster:  new(glyphRaster),
		size:    image.Pt(48, 40),
		budget:  256,
		scratch: textPixelBudget,
		work:    textPixelBudget,
		clipped: true,
	}
	scale := 32 / float32(face.Upem())
	m := tables.Affine2x3{Xx: scale, Yy: -scale, Dy: 32}
	red := tables.PaintSolid{Alpha: 16384}
	blue := tables.PaintSolid{PaletteIndex: 1, Alpha: 8192}

	t.Run("foreground", func(t *testing.T) {
		dst := make([]uint32, 1)
		require.True(t, g.render(dst, tables.PaintSolid{Alpha: 8192, PaletteIndex: math.MaxUint16}, m))
		require.Equal(t, uint32(0x80008000), dst[0])
		require.True(t, g.layer.dynamic)
	})

	t.Run("translated outline", func(t *testing.T) {
		id, err := primary.sfnt.GlyphIndex(new(sfnt.Buffer), 'H')
		require.NoError(t, err)

		base := make([]uint32, g.size.X*g.size.Y)
		shifted := make([]uint32, len(base))
		layers := tables.PaintColrLayersResolved{{GlyphID: uint16(id)}}
		require.True(t, g.render(base, layers, m))
		require.Contains(t, base, uint32(0xffff0000))

		move := tables.PaintTranslate{
			Dx:    int16(face.Upem() >> 2 & 0x3fff),
			Paint: tables.PaintGlyph{GlyphID: uint16(id), Paint: red},
		}
		require.True(t, g.render(shifted, move, m))
		require.Equal(t, base[:len(base)-8], shifted[8:])

		nested := tables.PaintGlyph{GlyphID: uint16(id), Paint: tables.PaintComposite{
			SourcePaint: red, BackdropPaint: blue, CompositeMode: tables.CompositeSrcOver,
		}}

		clear(shifted)
		require.True(t, g.render(shifted, nested, m))
		require.Equal(t, base, shifted)

		p := g

		p.clipped = false

		clear(shifted)

		inside := tables.PaintComposite{SourcePaint: layers, BackdropPaint: red, CompositeMode: tables.CompositeSrcIn}
		require.True(t, p.render(shifted, inside, m))
		require.Equal(t, base, shifted)

		inside.SourcePaint, inside.BackdropPaint = red, layers

		clear(shifted)
		require.True(t, p.render(shifted, inside, m))
		require.Equal(t, base, shifted)

		inside.BackdropPaint = red
		require.False(t, p.render(shifted, inside, m))
	})

	t.Run("invalid paints", func(t *testing.T) {
		p := g

		p.clipped = false

		dst := make([]uint32, 1)
		require.False(t, p.render(dst, red, m))
		clear(dst)
		require.False(t, p.render(dst, tables.PaintColrLayers{FirstLayerIndex: math.MaxUint32, NumLayers: 1}, m))

		p.clipped = true
		p.work = 0
		require.False(t, p.render(dst, blue, m))
		require.Zero(t, dst[0])
	})

	for _, tc := range []struct {
		name string
		mode tables.CompositeMode
		want uint32
	}{
		{"source in", tables.CompositeSrcIn, 0x80800000},
		{"source over", tables.CompositeSrcOver, 0xffff0000},
		{"destination atop", tables.CompositeDestAtop, 0xffbb00bc},
		{"xor", tables.CompositeXor, 0x7f7f0000},
		{"plus", tables.CompositePlus, 0xffff00bc},
		{"screen", tables.CompositeScreen, 0xffff00bc},
		{"multiply", tables.CompositeMultiply, 0xffbb0000},
		{"hue", tables.CompositeHslHue, 0xffd70000},
		{"soft light", tables.CompositeSoftLight, 0xffbb00bc},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := make([]uint32, 1)
			paint := tables.PaintComposite{SourcePaint: red, BackdropPaint: blue, CompositeMode: tc.mode}
			require.True(t, g.render(dst, paint, m))
			require.Equal(t, tc.want, dst[0])
		})
	}

	t.Run("depth bound", func(t *testing.T) {
		var paint tables.PaintTable = red

		for range 64 {
			paint = tables.PaintTranslate{Paint: paint}
		}

		require.False(t, g.render(make([]uint32, 1), paint, m))
	})
}
