// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testFrame(r)
	testRD.ClipReset(w, h)

	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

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
		theme := WCol{
			Inner:      [4]uint8{100, 100, 100, 255},
			Text:       [4]uint8{255, 255, 255, 255},
			Outline:    [4]uint8{0, 0, 0, 255},
			OutlineSel: [4]uint8{200, 200, 200, 255},
		}
		w := WidgetState(&theme, STHover)
		// inner l 100/255 * 1.2 -> 120, achromatic
		require.Equal(t, [3]uint8{120, 120, 120}, [3]uint8{w.Inner[0], w.Inner[1], w.Inner[2]})
		// Outline blends toward OutlineSel in 256ths: 127*200/256 = 99.
		require.Equal(t, uint8(99), w.Outline[0])
		// Selected outline lightness: 200/255 * 1.15 yields 230.
		require.Equal(t, uint8(230), w.OutlineSel[0])
		// text stays white (light theme direction)
		require.Equal(t, [3]uint8{255, 255, 255}, [3]uint8{w.Text[0], w.Text[1], w.Text[2]})
	})

	t.Run("WidgetStateSelectAndDisabled", func(t *testing.T) {
		theme := WCol{
			Inner: [4]uint8{1, 2, 3, 255}, InnerSel: [4]uint8{4, 5, 6, 7},
			Outline: [4]uint8{10, 11, 12, 255}, OutlineSel: [4]uint8{13, 14, 15, 16},
			Text: [4]uint8{20, 21, 22, 255}, TextSel: [4]uint8{23, 24, 25, 26},
			Shadetop: 10, Shadedown: -10,
		}
		w := WidgetState(&theme, STSelect)
		require.Equal(t, theme.InnerSel, w.Inner)
		require.Equal(t, theme.OutlineSel, w.Outline)
		// select copies only the text RGB; its alpha stays the theme's
		require.Equal(t, [4]uint8{23, 24, 25, 255}, w.Text)
		require.Equal(t, int16(-10), w.Shadetop)
		require.Equal(t, int16(10), w.Shadedown)

		// disabled halves the alpha channels (uchar truncation)
		w = WidgetState(&theme, STDisabled)
		require.Equal(t, uint8(127), w.Inner[3])
		require.Equal(t, uint8(8), w.OutlineSel[3]) // 16 * 0.5
		require.Equal(t, uint8(127), w.Text[3])
	})
}

func TestWidgetStateMenuItem(t *testing.T) {
	theme := WCol{
		Inner: [4]uint8{100, 100, 100, 255}, Text: [4]uint8{255, 255, 255, 255},
		Outline: [4]uint8{0, 0, 0, 255}, OutlineSel: [4]uint8{200, 200, 200, 255},
		TextSel: [4]uint8{1, 2, 3, 4},
	}
	w := WidgetStateMenuItem(&theme, STHover)
	// inner * 0.8 + text * 0.2 = 131
	require.Equal(t, uint8(131), w.Inner[0])
	require.Equal(t, uint8(255), w.Inner[3])
	// Equal parts Outline and OutlineSel yield 100.
	require.Equal(t, uint8(100), w.Outline[0])
	require.Equal(t, [3]uint8{1, 2, 3}, [3]uint8{w.Text[0], w.Text[1], w.Text[2]})
	require.Equal(t, uint8(255), w.Text[3])

	w = WidgetStateMenuItem(&theme, STDisabled|STHover)
	require.Equal(t, uint8(128), w.Text[3])
	require.Equal(t, uint8(64), w.Inner[3])
}

func TestWidgetRadius(t *testing.T) {
	w := WCol{Roundness: 0.5}
	require.InDelta(t, 0.5*float64(Unit()), float64(WidgetRadius(&w)), 1e-6)
}

func TestShadeColors4(t *testing.T) {
	top, down := shadeColors4([4]uint8{250, 10, 128, 200}, 20, -20)
	require.Equal(t, [4]uint8{255, 30, 148, 200}, top)
	require.Equal(t, [4]uint8{230, 0, 108, 200}, down)
}

func TestRenderer_WidgetBut(t *testing.T) {
	r := drawRig(60, 40)
	w := WCol{Inner: [4]uint8{10, 20, 30, 255}, Outline: [4]uint8{50, 60, 70, 255}}
	testRD.WidgetBut(&w, Rect{10, 10, 50, 30}, 0, CnrAll)
	// the inner shape fills the middle
	require.Equal(t, uint32(0x000A141E), pixel(r, 30, 20))
	// and nothing paints outside the rect
	require.Zero(t, pixel(r, 5, 5))
}

func TestRenderer_WidgetProgress(t *testing.T) {
	r := drawRig(60, 20)
	w := WCol{
		Inner: [4]uint8{10, 20, 30, 255}, Item: [4]uint8{200, 100, 50, 255},
		Outline: [4]uint8{1, 2, 3, 255},
	}
	testRD.WidgetProgress(&w, Rect{0, 0, 60, 20}, CnrAll, 0.5)
	// the bar covers the left half in the item color
	require.Equal(t, uint32(0x00C86432), pixel(r, 10, 10))
	// the rest stays the inner color
	require.Equal(t, uint32(0x000A141E), pixel(r, 50, 10))
}

func TestARGB(t *testing.T) {
	o := ARGB(0x80FF8000)
	require.InDelta(t, 1.0, float64(o[0]), 1e-6)
	require.InDelta(t, 128.0/255.0, float64(o[1]), 1e-6)
	require.InDelta(t, 0.0, float64(o[2]), 1e-6)
	require.InDelta(t, 128.0/255.0, float64(o[3]), 1e-6)
}
