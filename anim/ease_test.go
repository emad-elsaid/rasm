// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEase_Eval(t *testing.T) {
	t.Run("EaseCurves", func(t *testing.T) {
		cases := []struct {
			name string
			t    float32
			want float32
			tol  float32
		}{
			{"linear", 0, 0, 0},
			{"linear", 0.5, 0.5, 0},
			{"linear", 1, 1, 0},
			{"power1.in", 0.5, 0.25, 1e-6},
			{"power2.out", 0.5, 0.875, 1e-6},
			{"power3.inOut", 0.5, 0.5, 1e-6},
			{"sine.in", 0.5, 0.29289323, 1e-5},
			{"circ.in", 0.5, 1 - float32(math.Sqrt(0.75)), 1e-6},
			{"back.out", 0.5, 1.0876975, 1e-4},
			{"bounce.out", 0.5, 0.765625, 1e-6},
			{"elastic.out", 0.5, 1.015625, 1e-3},
			{"expo.in", 0.5, 0.03125, 1e-5},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e, ok := ParseEase(c.name)
				require.True(t, ok)
				require.InDelta(t, c.want, e.Eval(c.t), float64(c.tol))
			})
		}
	})

	t.Run("EaseEndpoints", func(t *testing.T) {
		for _, name := range []string{
			"linear", "power1.out", "power2.inOut", "sine.in", "expo.out", "circ.out",
			"back.in", "back.out", "elastic.in", "elastic.out", "bounce.out", "bounce.in",
			"slow(0.7,0.7)", "anticipate", "expoScale(3,10)",
			"custombounce(0.7)", "backinout", "rough", "ease-in-out", "step-end",
		} {
			t.Run(name, func(t *testing.T) {
				e, ok := ParseEase(name)
				require.True(t, ok)
				require.InDelta(t, float32(0), e.Eval(0), 0)
				require.InDelta(t, float32(1), e.Eval(1), 0)
			})
		}
	})

	t.Run("ReturningCurves", func(t *testing.T) {
		for _, name := range []string{
			"slow(0.7,0.7,1)", "wiggle(4)", "wiggle(4,easeinout)", "wiggle(4,anticipate)",
			"wiggle(4,uniform)", "wiggle(4,random)",
		} {
			e, ok := ParseEase(name)
			require.True(t, ok, name)
			require.Zero(t, e.Eval(1), name)
		}
	})

	t.Run("EaseSteps", func(t *testing.T) {
		cases := []struct {
			name string
			t    float32
			want float32
		}{
			{"steps(4)", 0, 0},
			{"steps(4)", 0.24, 0},
			{"steps(4)", 0.25, 0.25},
			{"steps(4)", 0.5, 0.5},
			{"steps(4)", 1, 1},
			{"steps(4, start)", 0, 0.25},
			{"steps(4, start)", 0.5, 0.75},
			{"steps(4, jump-none)", 0.5, 2.0 / 3.0},
			{"steps(4, jump-both)", 0, 0.2},
			{"steps(4, jump-both)", 0.5, 0.6},
			{"step-start", 0.5, 1},
			{"step-end", 0.5, 0},
			{"constant", 0.5, 0},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				e, ok := ParseEase(c.name)
				require.True(t, ok)
				require.InDelta(t, c.want, e.Eval(c.t), 1e-6)
			})
		}
	})

	t.Run("EaseAliases", func(t *testing.T) {
		pairs := [][2]string{
			{"Power2.easeOut", "power2.out"},
			{"quad", "power1.out"},
			{"sineinout", "sine.inOut"},
			{"ease-in-out", "easeInOut"},
		}
		for _, p := range pairs {
			t.Run(p[0], func(t *testing.T) {
				a, ok := ParseEase(p[0])
				require.True(t, ok)

				b, ok := ParseEase(p[1])
				require.True(t, ok)

				for _, x := range []float32{0.2, 0.5, 0.8} {
					require.InDelta(t, b.Eval(x), a.Eval(x), 1e-5, "t=%v", x)
				}
			})
		}
	})

	t.Run("EaseLinearPoints", func(t *testing.T) {
		e, ok := ParseEase("linear(0, 0.25 75%, 1)")
		require.True(t, ok)
		require.InDelta(t, 0.25, e.Eval(0.75), 1e-6)
		require.InDelta(t, 0.125, e.Eval(0.375), 1e-6)
	})

	t.Run("ChangedBezierParameters", func(t *testing.T) {
		original := EaseBezier(0.25, 0.1, 0.25, 1)
		changed := original

		changed.P = [4]float32{0, 0, 1, 1}
		require.InDelta(t, 0.5, changed.Eval(0.5), 1e-6)
		require.Greater(t, original.Eval(0.5), float32(0.8))
	})
}

func TestBezier(t *testing.T) {
	t.Run("built-in samples match the solver", func(t *testing.T) {
		require.Len(t, builtinSamples, 7*(easeLutN+1)*4)

		for id := uint8(1); id <= 7; id++ {
			p := builtinControl(id)
			e := EaseBezier(p[0], p[1], p[2], p[3])
			require.Equal(t, id, e.builtin)

			for i := 1; i < easeLutN; i++ {
				x := float32(i) / easeLutN
				require.InDelta(t, bezier(p, x), e.Eval(x), 1e-6)
			}
		}
	})

	parsed, ok := ParseEase("cubic-bezier(0.25, 0.1, 0.35, 1)")
	require.True(t, ok)

	direct := EaseBezier(0.25, 0.1, 0.35, 1)

	require.Equal(t, uint8(EaseKindBezier), parsed.Kind)

	for _, x := range []float32{0.1, 0.25, 0.5, 0.75, 0.9} {
		require.InDelta(t, direct.Eval(x), parsed.Eval(x), 1e-6, "t=%v", x)
	}

	css, ok := ParseEase("ease")
	require.True(t, ok)

	want := EaseBezier(0.25, 0.1, 0.25, 1)
	for _, x := range []float32{0.1, 0.5, 0.9} {
		require.InDelta(t, want.Eval(x), css.Eval(x), 1e-6, "t=%v", x)
	}
}

func TestEasePoints(t *testing.T) {
	pts := [][2]float32{{0, 0}, {0.5, 0.25}, {1, 1}}
	e, ok := EasePoints(pts)
	require.True(t, ok)
	require.Equal(t, uint8(EaseKindTable), e.Kind)

	pts[1][1] = 1

	require.InDelta(t, 0.125, e.Eval(0.25), 1e-6)
	require.InDelta(t, 0.625, e.Eval(0.75), 1e-6)

	// x never goes back: the points are clamped ascending
	rev := [][2]float32{{0, 0}, {0.8, 0.9}, {0.4, 0.2}}
	e2, ok := EasePoints(rev)
	require.True(t, ok)
	require.InDelta(t, 0.2, e2.Eval(0.8), 1e-6)

	_, ok = EasePoints(nil)
	require.False(t, ok)

	_, ok = EasePoints([][2]float32{{0, 0}})
	require.False(t, ok)

	_, ok = EasePoints([][2]float32{{0, 0}, {float32(math.NaN()), 1}})
	require.False(t, ok)
}
