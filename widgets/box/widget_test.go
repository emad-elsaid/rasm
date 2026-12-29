// SPDX-License-Identifier: GPL-3.0-or-later

package box

import (
	"image/color"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/stretchr/testify/require"
)

func TestBox_Draw(t *testing.T) {
	t.Run("BoxDraws", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := gpu.NewRaster(100, 60)
		rd.BeginFrame(r, 100, 60)

		box := rasm.Init(&Box{})

		rasm.Layout(box, rd, rasm.Tight(80, 40)).At(rd, 5, 5)
		rasm.DrawTree(box, rd)

		lit := 0

		for _, p := range r.Pixels() {
			if p != 0 {
				lit++
			}
		}

		require.Greater(t, lit, 100) // the box's inner fill
	})

	t.Run("BoxDrawUsesWidgetBox", func(t *testing.T) {
		rd := rasm.NewRenderer()
		palette := *rasm.DefaultTheme()

		palette.Box = theme.WCol{
			Inner:       color.NRGBA{10, 20, 30, 255},
			Outline:     color.NRGBA{200, 0, 0, 255},
			Roundness:   0.5,
			BorderExtra: 1,
			NoEmboss:    1,
		}

		n := rasm.Init(&Box{})

		rasm.Layout(n, rd, rasm.Tight(40, 30)).At(rd, 0, 0)

		// BorderExtra 1 widens the outline to two pixels
		r := gpu.NewRaster(40, 30)
		rd.BeginFrame(r, 40, 30)

		rd.Theme = &palette
		rd.Bounds = n.Box()
		n.Draw(rd)
		require.Equal(t, uint32(0x00C80000), pixel(r, 1, 15)&0x00FFFFFF)

		// BorderExtra <= -1 suppresses the outline entirely
		palette.Box.BorderExtra = -1
		r = gpu.NewRaster(40, 30)
		rd.BeginFrame(r, 40, 30)

		rd.Theme = &palette
		rd.Bounds = n.Box()
		n.Draw(rd)
		require.Equal(t, uint32(0x000A141E), pixel(r, 1, 15)&0x00FFFFFF)
	})
}

func TestBox_Init(t *testing.T) {
	require.Equal(t, "box", rasm.Init(&Box{}).Type())
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
