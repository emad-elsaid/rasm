// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseTrack(t *testing.T) {
	t.Run("MotionNumericKeyframesNotColor", func(t *testing.T) {
		tr, _, ok := ParseTrack(PropValue, nil, []float64{0, 1, 0.5})
		require.True(t, ok)
		require.Equal(t, 1, tr.N, "a numeric slice is keyframes, not a color")
		require.Equal(t, 3, tr.NKeys)
		require.Equal(t, []float32{0, 1, 0.5}, tr.Values)
	})

	t.Run("MotionFloat32Keyframes", func(t *testing.T) {
		tr, _, ok := ParseTrack(PropValue, nil, []float32{0, 1, 0.5})
		require.True(t, ok, "[]float32 is keyframes")
		require.Equal(t, 3, tr.NKeys)
		require.Equal(t, 1, tr.N)
	})

	t.Run("MotionTrackKeepsUnitAndRel", func(t *testing.T) {
		tr, _, ok := ParseTrack(PropValue, nil, "+=2em")
		require.True(t, ok)
		require.Equal(t, UnitEm, tr.Unit)
		require.Equal(t, []int8{1}, tr.Rel)

		_, _, ok = ParseTrack(PropValue, "1px", "2%")
		require.False(t, ok)
	})
}

func TestBuildScalarTrack(t *testing.T) {
	tr, _, ok := ParseTrack(PropX, 1, "3%")
	require.True(t, ok)
	require.Equal(t, PropX, tr.Prop)
	require.Equal(t, 1, tr.N)
	require.Equal(t, 2, tr.NKeys)
	require.Equal(t, UnitPercent, tr.Unit)
	require.Equal(t, []float32{1, 3}, tr.Values)
	require.Nil(t, tr.Rel)
}
