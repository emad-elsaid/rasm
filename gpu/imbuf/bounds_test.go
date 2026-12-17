// Regression tests for decoder arithmetic bounds.
// SPDX-License-Identifier: GPL-3.0-or-later
package imbuf

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewImBufRejectsOverflowingFrames(t *testing.T) {
	require.Nil(t, NewImBuf(2, 1, math.MaxInt))
	require.Nil(t, NewImBuf(ImBufMaxSide, ImBufMaxSide, 2))
	require.NotNil(t, NewImBuf(2, 2, 3))
}

func TestBoxTapsAreNonNegativeAndTotalOne(t *testing.T) {
	for _, c := range []struct{ src, dst int }{
		{10000, 1}, {10000, 3}, {1000, 7}, {17, 5}, {100, 99}, {5, 4},
	} {
		taps := newBoxTaps(c.src, c.dst)
		wi := 0

		for i := 0; i < c.dst; i++ {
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

func TestLargeDownscaleKeepsAverage(t *testing.T) {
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

func TestTIFFOrientationRejectsHugeOffset(t *testing.T) {
	for _, hdr := range [][]byte{
		{'I', 'I', 42, 0, 255, 255, 255, 255},
		{'M', 'M', 0, 42, 255, 255, 255, 255},
		{'I', 'I', 42, 0, 0, 0, 0, 128},
	} {
		require.NotPanics(t, func() { require.Equal(t, 1, TIFFOrientation(hdr)) })
	}
}

func TestProbeFileNeverReadsPastItsCeiling(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.bin")
	f, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, f.Truncate(ImBufMaxProbeBytes*4)) // a sparse file: no real allocation
	require.NoError(t, f.Close())
	_, ok := ProbeFile(path)
	require.False(t, ok)
	_, err = LoadFileLimit(path, 0, 0, 1024)
	require.ErrorIs(t, err, ErrFileTooLarge)
}
