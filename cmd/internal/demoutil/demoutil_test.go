// SPDX-License-Identifier: GPL-3.0-or-later

package demoutil

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestRGBHelpers(t *testing.T) {
	c := [4]uint8{10, 20, 30, 255}
	px := ARGB(c)
	r, g, b := RGB(px)
	require.Equal(t, []int{10, 20, 30}, []int{r, g, b})
	require.True(t, Near(px, c, 0))
	require.True(t, CloseRGB(px, ARGB([4]uint8{11, 20, 30, 0}), 1))
	require.False(t, Near(px, [4]uint8{10, 21, 30, 255}, 0))
	require.True(t, Near(px, [4]uint8{10, 21, 30, 255}, 1))
}

func TestPxAndInk(t *testing.T) {
	r := gpu.NewRaster(3, 2)
	bg := ARGB([4]uint8{0, 0, 0, 255})
	for i := range r.Pixels() {
		r.Pixels()[i] = bg
	}
	r.Pixels()[0] = ARGB([4]uint8{1, 2, 3, 255})
	r.Pixels()[3] = ARGB([4]uint8{4, 5, 6, 255})

	require.Equal(t, r.Pixels()[0], Px(r, 0, 0))
	require.Zero(t, Px(r, -1, 0))
	require.Zero(t, Px(r, 3, 0))
	require.Equal(t, 2, Ink(r, 0, 0, 3, 2, bg))
	require.Equal(t, 1, Ink(r, 0, 0, 1, 1, bg))
}
