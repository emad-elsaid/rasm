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
