// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the ImBuf decode, fit, texture and animation paths.

package imbuf

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImageFitApply(t *testing.T) {
	fit := ImageFit{Fit: FitContain, BoxW: 40, BoxH: 40, PosX: 0.25, PosY: 0.5}
	dst, src := ImageFitApply(fit, 100, 50)
	require.Equal(t, [4]float32{0, 10, 40, 20}, dst)
	require.Equal(t, [4]float32{0, 0, 100, 50}, src)

	fit.Fit = FitCover
	dst, src = ImageFitApply(fit, 100, 50)
	require.Equal(t, [4]float32{0, 0, 40, 40}, dst)
	require.Equal(t, [4]float32{12.5, 0, 50, 50}, src)

	plan, ok := ImagePlanFor(fit, 100, 50, 1, false)
	require.True(t, ok)
	require.Equal(t, src, plan.Src)
}

func TestNewBoxTaps(t *testing.T) {
	for _, c := range []struct{ src, dst int }{
		{10000, 1}, {10000, 3}, {1000, 7}, {17, 5}, {100, 99}, {5, 4},
	} {
		taps := newBoxTaps(c.src, c.dst)
		wi := 0

		for i := range c.dst {
			total := uint64(0)

			for _, w := range taps.w[wi : wi+taps.count[i]] {
				require.LessOrEqual(t, w, uint32(65536), "%v tap %d", c, i)

				total += uint64(w)
			}

			wi += taps.count[i]
			require.Equal(t, uint64(65536), total, "%v tap %d", c, i)
		}
	}
}

func TestImbScale(t *testing.T) {
	ib := NewImBuf(10000, 1, 1)
	require.NotNil(t, ib)

	for i := range ib.Rect {
		ib.Rect[i] = 0xFF000000
	}

	ib.Rect[len(ib.Rect)-1] = 0xFFFFFFFF

	out := imbScale(ib, 1, 1)
	require.NotNil(t, out)

	px := out.Rect[0]
	require.Equal(t, uint32(0xFF), px>>24)
	require.LessOrEqual(t, px&0xFF, uint32(1), "one white pixel in 10000 stays near black")
}
