// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOver(t *testing.T) {
	over := Over(color.NRGBA{255, 0, 0, 128}, color.NRGBA{0, 0, 255, 255})
	// Round each channel after interpolating in floating point.
	require.Equal(t, uint8(128), over.R)
	require.Equal(t, uint8(0), over.G)
	require.Equal(t, uint8(127), over.B)
	require.Equal(t, uint8(255), over.A)

	sh := Shade(color.NRGBA{250, 10, 128, 200}, 20)
	require.Equal(t, color.NRGBA{255, 30, 148, 200}, sh)
}

func TestARGB(t *testing.T) {
	require.Equal(t, color.NRGBA{255, 128, 0, 128}, ARGB(0x80FF8000))
}

func TestPackARGB(t *testing.T) {
	const pixel = uint32(0x013579bd)

	require.Equal(t, pixel, PackARGB(ARGB(pixel)))
}

func TestPackRGB(t *testing.T) {
	require.Equal(t, uint32(0xff8000), PackRGB(1.5, 0.5, -0.5))
}

func TestABGR(t *testing.T) {
	c := ABGR(0xff0033cc)
	require.Equal(t, color.NRGBA{204, 51, 0, 255}, Color(c).NRGBA())
}

func TestScaleAlpha(t *testing.T) {
	a, b := color.NRGBA{1, 2, 3, 255}, color.NRGBA{4, 5, 6, 8}
	ScaleAlpha(0.5, &a, &b)
	require.Equal(t, color.NRGBA{1, 2, 3, 127}, a)
	require.Equal(t, color.NRGBA{4, 5, 6, 4}, b)
}
