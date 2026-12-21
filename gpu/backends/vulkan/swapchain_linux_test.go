//go:build linux && !js

// Surface format selection and present-queue choice, with no live driver.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package vulkan

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPickSurfaceFormat(t *testing.T) {
	bgra := surfaceFormat{Format: vkFormatBGRA8UNorm, ColorSpace: vkColorSpaceSRGBNonlinear}
	rgba := surfaceFormat{Format: vkFormatRGBA8UNorm, ColorSpace: vkColorSpaceSRGBNonlinear}
	other := surfaceFormat{Format: 50, ColorSpace: vkColorSpaceSRGBNonlinear}

	f, err := pickSurfaceFormat([]surfaceFormat{other, rgba, bgra})
	require.NoError(t, err)
	require.Equal(t, bgra, f, "BGRA8 wins so the present copy stays a byte copy")

	f, err = pickSurfaceFormat([]surfaceFormat{other, rgba})
	require.NoError(t, err)
	require.Equal(t, rgba, f)

	_, err = pickSurfaceFormat([]surfaceFormat{other})
	require.ErrorIs(t, err, ErrNoPresent)

	_, err = pickSurfaceFormat(nil)
	require.ErrorIs(t, err, ErrNoPresent)
}

func TestBackend_PresentImage(t *testing.T) {
	var got uint64

	b := &Backend{
		api: &api{queuePresent: func(q uint64, _ *presentInfo) int32 {
			got = q

			return 3
		}},
		queue:      7,
		pqueue:     9,
		swap:       1,
		renderSems: []uint64{11},
	}
	require.Equal(t, int32(3), b.presentImage(0))
	require.Equal(t, b.presentQueue(), got)
	require.Equal(t, uint64(9), got)
}
