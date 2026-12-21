// SPDX-License-Identifier: GPL-3.0-or-later

package label

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/stretchr/testify/require"
)

func TestLabel_Measure(t *testing.T) {
	rd := rasm.NewRenderer()
	n := New("short", Opt{})
	w1, _ := rasm.Natural(n, rd)
	// Use the setter to invalidate the field.
	n.SetText("a much longer label text here")
	require.Zero(t, n.NatGen)

	w2, _ := rasm.Natural(n, rd)
	require.Greater(t, w2, w1)
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func TestLabel_Draw(t *testing.T) {
	rd := rasm.NewRenderer()
	r := gpu.NewRaster(80, 24)
	rd.BeginFrame(r, 80, 24)

	n := New("", Opt{})

	n.Icon = icons.Checkmark()
	n.X, n.Y, n.W, n.H = 0, 0, 40, 20
	n.Draw(rd)

	ink := 0

	for y := range 20 {
		for x := range 40 {
			if pixel(r, x, y)&0x00FFFFFF != 0 {
				ink++
			}
		}
	}

	require.Greater(t, ink, 0, "an icon-only label draws the icon")
}
