// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"testing"

	"github.com/go-text/typesetting/font/opentype/tables"
	"github.com/stretchr/testify/require"
)

func TestGradient(t *testing.T) {
	colors := []tables.ColorRecord{{Red: 255, Alpha: 255}, {Blue: 255, Alpha: 255}}
	palette := func(index uint16, alpha tables.Fixed214) (uint32, bool) {
		return paletteColor(colors, index, alpha)
	}
	line := tables.ColorLine{ColorStops: []tables.ColorStop{
		{StopOffset: 16384, PaletteIndex: 1, Alpha: 16384},
		{Alpha: 16384},
	}}
	m := tables.Affine2x3{Xx: 2, Yy: -1, Dx: 3, Dy: 10}

	for _, tc := range []struct {
		name   string
		extend tables.Extend
		x      float64
		want   uint32
	}{
		{"pad", tables.ExtendPad, 33, 0xff0000ff},
		{"repeat before start", tables.ExtendRepeat, -2, 0xff8900e1},
		{"reflect", tables.ExtendReflect, 38, 0xffe10089},
		{"midpoint", tables.ExtendPad, 13, 0xffbc00bc},
	} {
		t.Run(tc.name, func(t *testing.T) {
			line.Extend = tc.extend

			sample := gradient(tables.PaintLinearGradient{ColorLine: line, X1: 10, Y2: 10}, palette, m)
			require.Equal(t, tc.want, sample(tc.x, 5))
		})
	}

	t.Run("sweep", func(t *testing.T) {
		sample := gradient(tables.PaintSweepGradient{ColorLine: line, StartAngle: -16384, EndAngle: 16384}, palette, m)
		require.Equal(t, uint32(0xffe10089), sample(3, 9))
		require.Equal(t, uint32(0xff8900e1), sample(3, 11))
	})

	t.Run("radial alpha", func(t *testing.T) {
		line.Extend = tables.ExtendPad
		line.ColorStops[0].Alpha = 0

		sample := gradient(tables.PaintRadialGradient{ColorLine: line, Radius1: 10}, palette, m)
		require.Equal(t, uint32(0xffff0000), sample(3, 10))
		require.Equal(t, uint32(0x80800000), sample(9, 6))
		require.Zero(t, sample(23, 10))
	})
}
