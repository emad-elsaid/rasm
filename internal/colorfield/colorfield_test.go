// SPDX-License-Identifier: GPL-3.0-or-later

package colorfield

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHue(t *testing.T) {
	for _, tc := range []struct {
		name      string
		x, y, hue float32
	}{
		{"Bottom", 0, 5, 0},
		{"Left", -5, 0, 0.25},
		{"Top", 0, -5, 0.5},
		{"Right", 5, 0, 0.75},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := Hue(tc.x, -tc.y)
			require.InDelta(t, tc.hue, h, 1e-6)

			x, y := Offset(h, 5)
			require.InDelta(t, tc.x, x, 1e-5)
			require.InDelta(t, tc.y, y, 1e-5)
		})
	}
}

func TestRGB(t *testing.T) {
	t.Run("PartialSaturation", func(t *testing.T) {
		r, g, b := RGB(1.0/3, 0.5, 0.8)
		require.Equal(t, [3]float32{0.4, 0.8, 0.4}, [3]float32{r, g, b})
	})
	t.Run("Unwrapped", func(t *testing.T) {
		r, g, b := RGB(1.5, 1, 1)
		require.Equal(t, [3]float32{1, 0, 0}, [3]float32{r, g, b})
	})
}

func TestHSVRGBA(t *testing.T) {
	cases := []struct {
		h, s, v          float32
		r, g, b          float32
		hOut, sOut, vOut float32
	}{
		{0, 1, 1, 1, 0, 0, 0, 1, 1},
		{1.0 / 3, 1, 1, 0, 1, 0, 1.0 / 3, 1, 1},
		{2.0 / 3, 1, 1, 0, 0, 1, 2.0 / 3, 1, 1},
		{0.5, 1, 1, 0, 1, 1, 0.5, 1, 1},
		{0, 0, 1, 1, 1, 1, 0, 0, 1},
		{0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
	for _, c := range cases {
		r, g, b := RGB(c.h, c.s, c.v)
		require.InDelta(t, c.r, r, 1e-6, "hsv %v rgb", c.h)
		require.InDelta(t, c.g, g, 1e-6)
		require.InDelta(t, c.b, b, 1e-6)

		h, s, v := RGBToHSV(r, g, b)
		require.InDelta(t, c.hOut, h, 1e-5)
		require.InDelta(t, c.sOut, s, 1e-5)
		require.InDelta(t, c.vOut, v, 1e-5)
	}

	// a wrap: hue 1 renders as red
	require.Equal(t, HSVRGBA(0, 1), HSVRGBA(1, 1))
}
