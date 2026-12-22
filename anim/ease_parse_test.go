//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEasePath(t *testing.T) {
	t.Run("LongPath", func(t *testing.T) {
		e, ok := EasePath("M0,0" + strings.Repeat(" L0,0", 4096) + " L1,1")
		require.True(t, ok)
		require.InDelta(t, float32(0.5), e.Eval(0.5), 0)
	})

	e, ok := EasePath("M0,0 C0.2,0.8 0.4,1 1,1")
	require.True(t, ok)
	require.Equal(t, uint8(EaseKindTable), e.Kind)
	require.InDelta(t, float32(0), e.Eval(0), 0)
	require.InDelta(t, float32(1), e.Eval(1), 0)

	mid := e.Eval(0.5)
	require.Greater(t, mid, float32(0))
	require.Less(t, mid, float32(1))
}

func TestEaseParser_Register(t *testing.T) {
	var parser EaseParser

	custom := EaseBezier(0.1, 0.7, 0.9, 0.3)
	require.False(t, parser.Register("", custom))
	require.True(t, parser.Register("Éase", custom))

	got, ok := parser.Parse("éASE")
	require.True(t, ok)
	require.Equal(t, custom, got)

	require.True(t, parser.Register("éase", Ease{}))

	got, ok = parser.Parse("ÉASE")
	require.True(t, ok)
	require.Equal(t, Ease{}, got)
}

func TestEaseParser_Parse(t *testing.T) {
	var parser, other EaseParser

	curve, ok := parser.Parse("linear(0, 0.25 50%, 1)")
	require.True(t, ok)
	require.True(t, parser.Register("linear", curve))

	independent, ok := other.Parse("linear")
	require.True(t, ok)
	require.InDelta(t, float32(0.5), independent.Eval(0.5), 0)

	scaled, ok := parser.Parse("expoScale(1, 16, LINEAR)")
	require.True(t, ok)
	require.True(t, parser.Register("linear", Ease{}))
	require.InDelta(t, 1.0/15, scaled.Eval(0.5), 1e-6)
}

func TestParseEase(t *testing.T) {
	t.Run("LongLinear", func(t *testing.T) {
		e, ok := ParseEase("linear(" + strings.Repeat("0,", 128) + "1)")
		require.True(t, ok)
		require.InDelta(t, float32(0.5), e.Eval(255.0/256), 0)
	})

	t.Run("LargeCounts", func(t *testing.T) {
		e, ok := ParseEase("steps(2000000, start)")
		require.True(t, ok)
		require.InDelta(t, float32(5e-7), e.Eval(0), 0)

		a, ok := ParseEase("rough(1, 201)")
		require.True(t, ok)

		b, ok := ParseEase("rough(1, 1e30)")
		require.True(t, ok)
		require.NotEqual(t, a.Eval(0.5), b.Eval(0.5))
	})

	e, ok := ParseEase("not-an-ease")
	require.False(t, ok)
	require.Equal(t, uint8(EaseKindLinear), e.Kind)

	_, ok = ParseEase("")
	require.False(t, ok)

	_, ok = ParseEase("power2.sideways")
	require.False(t, ok)
}
