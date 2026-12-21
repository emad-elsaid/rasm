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
		require.Equal(t, float32(0.5), e.Eval(0.5))
	})

	e, ok := EasePath("M0,0 C0.2,0.8 0.4,1 1,1")
	require.True(t, ok)
	require.Equal(t, uint8(EaseKindTable), e.Kind)
	require.Equal(t, float32(0), e.Eval(0))
	require.Equal(t, float32(1), e.Eval(1))

	mid := e.Eval(0.5)
	require.Greater(t, mid, float32(0))
	require.Less(t, mid, float32(1))

	again, ok := EasePath("M0,0 C0.2,0.8 0.4,1 1,1")
	require.True(t, ok)
	require.Equal(t, e.Table, again.Table, "the same points share one table")
}

func TestEaseRegister(t *testing.T) {
	t.Run("EaseRegister", func(t *testing.T) {
		custom := EaseBezier(0.1, 0.7, 0.9, 0.3)
		require.True(t, EaseRegister("MyCurve", &custom))

		got, ok := ParseEase("mycurve")
		require.True(t, ok)
		require.Equal(t, custom.P, got.P)

		other := EaseBezier(0.2, 0.2, 0.8, 0.8)
		require.True(t, EaseRegister("mycurve", &other))

		got, ok = ParseEase("MYCURVE")
		require.True(t, ok)
		require.Equal(t, other.P, got.P)
	})

	t.Run("EaseRegisterUnicodeName", func(t *testing.T) {
		custom := EaseBezier(0.3, 0.4, 0.6, 0.7)
		require.True(t, EaseRegister("Éase", &custom))

		got, ok := ParseEase("éASE")
		require.True(t, ok)
		require.Equal(t, custom.P, got.P)
	})
}

func TestParseEase(t *testing.T) {
	t.Run("LongLinear", func(t *testing.T) {
		e, ok := ParseEase("linear(" + strings.Repeat("0,", 128) + "1)")
		require.True(t, ok)
		require.Equal(t, float32(0.5), e.Eval(255.0/256))
	})

	t.Run("LargeCounts", func(t *testing.T) {
		e, ok := ParseEase("steps(2000000, start)")
		require.True(t, ok)
		require.Equal(t, float32(5e-7), e.Eval(0))

		a, ok := ParseEase("rough(1, 201)")
		require.True(t, ok)

		b, ok := ParseEase("rough(1, 1e30)")
		require.True(t, ok)
		require.NotEqual(t, a.Eval(0.5), b.Eval(0.5))
	})

	e, ok := ParseEase("not-an-ease")
	require.False(t, ok)
	require.Equal(t, uint8(EaseKindLinear), e.Kind)

	e, ok = ParseEase("")
	require.False(t, ok)

	e, ok = ParseEase("power2.sideways")
	require.False(t, ok)
}
