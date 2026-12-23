// SPDX-License-Identifier: GPL-3.0-or-later

package colors

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOver(t *testing.T) {
	over := Over([4]uint8{255, 0, 0, 128}, [4]uint8{0, 0, 255, 255})
	// Round each channel after interpolating in floating point.
	require.Equal(t, uint8(128), over[0])
	require.Equal(t, uint8(0), over[1])
	require.Equal(t, uint8(127), over[2])
	require.Equal(t, uint8(255), over[3])

	sh := Shade([4]uint8{250, 10, 128, 200}, 20)
	require.Equal(t, [4]uint8{255, 30, 148, 200}, sh)
}

func TestARGB(t *testing.T) {
	o := ARGB(0x80FF8000)
	require.InDelta(t, 1.0, float64(o[0]), 1e-6)
	require.InDelta(t, 128.0/255.0, float64(o[1]), 1e-6)
	require.InDelta(t, 0.0, float64(o[2]), 1e-6)
	require.InDelta(t, 128.0/255.0, float64(o[3]), 1e-6)
}
