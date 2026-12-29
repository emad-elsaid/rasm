// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"image/color"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/stretchr/testify/require"
)

func TestRenderer_Checker(t *testing.T) {
	t.Run("FractionalOrigin", func(t *testing.T) {
		rd := NewRenderer()

		rd.ViewScale = 0.05
		rd.R = gpu.NewRaster(8, 8)
		rd.R.BeginFrame(8, 8)
		rd.Checker(0, 0.03, 8, 7)
		require.NoError(t, rd.R.EndFrame())
		require.Greater(t, pixel(rd.R, 0, 4)&255, pixel(rd.R, 0, 3)&255)
	})

	for _, tc := range []struct {
		name  string
		scale float32
		cell  int
	}{
		{"Tiny", 0.05, 1},
		{"Threshold", 0.0625, 1},
		{"Fractional", 0.25, 2},
		{"Double", 2, 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rd := NewRenderer()

			rd.ViewScale = tc.scale
			rd.R = gpu.NewRaster(40, 40)
			rd.R.BeginFrame(40, 40)
			rd.Checker(1, 1, 38, 38)

			require.NoError(t, rd.R.EndFrame())
			require.Equal(t, uint32(0xa0a0a0), pixel(rd.R, 1, 1)&0xffffff)
			require.Equal(t, uint32(0x646464), pixel(rd.R, 1+tc.cell, 1)&0xffffff)
			require.Equal(t, uint32(0xa0a0a0), pixel(rd.R, 1+tc.cell, 1+tc.cell)&0xffffff)
			require.Zero(t, pixel(rd.R, 39, 39))
		})
	}
}

func TestWidgetState(t *testing.T) {
	t.Run("WidgetStateHoverColors", func(t *testing.T) {
		theme := theme.WCol{
			Inner:      color.NRGBA{100, 100, 100, 255},
			Text:       color.NRGBA{255, 255, 255, 255},
			Outline:    color.NRGBA{0, 0, 0, 255},
			OutlineSel: color.NRGBA{200, 200, 200, 255},
		}
		w := WidgetState(&theme, STHover)
		// inner l 100/255 * 1.2 -> 120, achromatic
		require.Equal(t, [3]uint8{120, 120, 120}, [3]uint8{w.Inner.R, w.Inner.G, w.Inner.B})
		// Outline blends toward OutlineSel in 256ths: 127*200/256 = 99.
		require.Equal(t, uint8(99), w.Outline.R)
		// Selected outline lightness: 200/255 * 1.15 yields 230.
		require.Equal(t, uint8(230), w.OutlineSel.R)
		// text stays white (light theme direction)
		require.Equal(t, [3]uint8{255, 255, 255}, [3]uint8{w.Text.R, w.Text.G, w.Text.B})
	})

	t.Run("WidgetStateSelectAndDisabled", func(t *testing.T) {
		theme := theme.WCol{
			Inner: color.NRGBA{1, 2, 3, 255}, InnerSel: color.NRGBA{4, 5, 6, 7},
			Outline: color.NRGBA{10, 11, 12, 255}, OutlineSel: color.NRGBA{13, 14, 15, 16},
			Text: color.NRGBA{20, 21, 22, 255}, TextSel: color.NRGBA{23, 24, 25, 26},
			Shadetop: 10, Shadedown: -10,
		}
		w := WidgetState(&theme, STSelect)
		require.Equal(t, theme.InnerSel, w.Inner)
		require.Equal(t, theme.OutlineSel, w.Outline)
		// select copies only the text RGB; its alpha stays the theme's
		require.Equal(t, color.NRGBA{23, 24, 25, 255}, w.Text)
		require.Equal(t, int16(-10), w.Shadetop)
		require.Equal(t, int16(10), w.Shadedown)

		// disabled halves the alpha channels (uchar truncation)
		w = WidgetState(&theme, STDisabled)
		require.Equal(t, uint8(127), w.Inner.A)
		require.Equal(t, uint8(8), w.OutlineSel.A) // 16 * 0.5
		require.Equal(t, uint8(127), w.Text.A)
	})
}

func TestWidgetRadius(t *testing.T) {
	w := theme.WCol{Roundness: 0.5}
	require.InDelta(t, 0.5*float64(Unit()), float64(WidgetRadius(&w)), 1e-6)
}

func TestShadeColors4(t *testing.T) {
	top, down := shadeColors4(color.NRGBA{250, 10, 128, 200}, 20, -20)
	require.Equal(t, color.NRGBA{255, 30, 148, 200}, top)
	require.Equal(t, color.NRGBA{230, 0, 108, 200}, down)
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
