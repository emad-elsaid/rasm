// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHSVToRGB(t *testing.T) {
	t.Run("PartialSaturation", func(t *testing.T) {
		r, g, b := HSVToRGB(1.0/3, 0.5, 0.8)
		require.Equal(t, [3]float32{0.4, 0.8, 0.4}, [3]float32{r, g, b})
	})
	t.Run("Unwrapped", func(t *testing.T) {
		r, g, b := HSVToRGB(1.5, 1, 1)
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
		r, g, b := HSVToRGB(c.h, c.s, c.v)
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
