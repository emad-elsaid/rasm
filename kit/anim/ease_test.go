//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"math"
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEaseCurves(t *testing.T) {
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
			var e Ease
			require.True(t, EaseParse(c.name, &e))
			require.InDelta(t, c.want, EaseEval(&e, c.t), float64(c.tol))
		})
	}
}

func TestEaseEndpoints(t *testing.T) {
	for _, name := range []string{
		"linear", "power1.out", "power2.inOut", "sine.in", "expo.out", "circ.out",
		"back.in", "back.out", "elastic.in", "elastic.out", "bounce.out", "bounce.in",
	} {
		t.Run(name, func(t *testing.T) {
			var e Ease
			require.True(t, EaseParse(name, &e))
			require.Equal(t, float32(0), EaseEval(&e, 0))
			require.Equal(t, float32(1), EaseEval(&e, 1))
		})
	}
}

func TestEaseCubicBezierEquivalence(t *testing.T) {
	var parsed Ease
	require.True(t, EaseParse("cubic-bezier(0.25, 0.1, 0.35, 1)", &parsed))
	direct := EaseBezier(0.25, 0.1, 0.35, 1)
	require.Equal(t, uint8(EaseKindBezier), parsed.Kind)
	for _, x := range []float32{0.1, 0.25, 0.5, 0.75, 0.9} {
		require.InDelta(t, EaseEval(&direct, x), EaseEval(&parsed, x), 1e-6, "t=%v", x)
	}

	var css Ease
	require.True(t, EaseParse("ease", &css))
	want := EaseBezier(0.25, 0.1, 0.25, 1)
	for _, x := range []float32{0.1, 0.5, 0.9} {
		require.InDelta(t, EaseEval(&want, x), EaseEval(&css, x), 1e-6, "t=%v", x)
	}
}

func TestEaseSteps(t *testing.T) {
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
			var e Ease
			require.True(t, EaseParse(c.name, &e))
			require.InDelta(t, c.want, EaseEval(&e, c.t), 1e-6)
		})
	}
}

func TestEaseAliases(t *testing.T) {
	pairs := [][2]string{
		{"Power2.easeOut", "power2.out"},
		{"quad", "power1.out"},
		{"sineinout", "sine.inOut"},
		{"ease-in-out", "easeInOut"},
	}
	for _, p := range pairs {
		t.Run(p[0], func(t *testing.T) {
			var a, b Ease
			require.True(t, EaseParse(p[0], &a))
			require.True(t, EaseParse(p[1], &b))
			for _, x := range []float32{0.2, 0.5, 0.8} {
				require.InDelta(t, EaseEval(&b, x), EaseEval(&a, x), 1e-5, "t=%v", x)
			}
		})
	}
}

func TestEasePointsTable(t *testing.T) {
	pts := [][2]float32{{0, 0}, {0.5, 0.25}, {1, 1}}
	var e Ease
	require.True(t, EasePoints(pts, &e))
	require.Equal(t, uint8(EaseKindTable), e.Kind)
	require.InDelta(t, 0.125, EaseEval(&e, 0.25), 1e-6)
	require.InDelta(t, 0.625, EaseEval(&e, 0.75), 1e-6)

	// x never goes back: the points are clamped ascending
	rev := [][2]float32{{0, 0}, {0.8, 0.9}, {0.4, 0.2}}
	var e2 Ease
	require.True(t, EasePoints(rev, &e2))
	require.InDelta(t, 0.2, EaseEval(&e2, 0.8), 1e-6)

	var bad Ease
	require.False(t, EasePoints(nil, &bad))
	require.False(t, EasePoints([][2]float32{{0, 0}}, &bad))
	require.False(t, EasePoints([][2]float32{{0, 0}, {float32(math.NaN()), 1}}, &bad))
}

func TestEasePath(t *testing.T) {
	var e Ease
	require.True(t, EasePath("M0,0 C0.2,0.8 0.4,1 1,1", &e))
	require.Equal(t, uint8(EaseKindTable), e.Kind)
	require.Equal(t, float32(0), EaseEval(&e, 0))
	require.Equal(t, float32(1), EaseEval(&e, 1))
	mid := EaseEval(&e, 0.5)
	require.Greater(t, mid, float32(0))
	require.Less(t, mid, float32(1))

	var again Ease
	require.True(t, EasePath("M0,0 C0.2,0.8 0.4,1 1,1", &again))
	require.Equal(t, e.Table, again.Table, "the same points share one table")
}

func TestEaseLinearPoints(t *testing.T) {
	var e Ease
	require.True(t, EaseParse("linear(0, 0.25 75%, 1)", &e))
	require.InDelta(t, 0.25, EaseEval(&e, 0.75), 1e-6)
	require.InDelta(t, 0.125, EaseEval(&e, 0.375), 1e-6)
}

func TestEaseRegister(t *testing.T) {
	custom := EaseBezier(0.1, 0.7, 0.9, 0.3)
	require.True(t, EaseRegister("MyCurve", &custom))
	var got Ease
	require.True(t, EaseParse("mycurve", &got))
	require.Equal(t, custom.P, got.P)

	other := EaseBezier(0.2, 0.2, 0.8, 0.8)
	require.True(t, EaseRegister("mycurve", &other))
	require.True(t, EaseParse("MYCURVE", &got))
	require.Equal(t, other.P, got.P)
}

func TestEaseRegisterUnicodeName(t *testing.T) {
	custom := EaseBezier(0.3, 0.4, 0.6, 0.7)
	require.True(t, EaseRegister("Éase", &custom))
	var got Ease
	require.True(t, EaseParse("éASE", &got))
	require.Equal(t, custom.P, got.P)
}

func TestEaseUnknown(t *testing.T) {
	var e Ease
	require.False(t, EaseParse("not-an-ease", &e))
	require.Equal(t, uint8(EaseKindLinear), e.Kind)
	require.False(t, EaseParse("", &e))
	require.False(t, EaseParse("power2.sideways", &e))
}

func TestEaseExitInvalidatesTables(t *testing.T) {
	var e Ease
	require.True(t, EasePoints([][2]float32{{0, 0}, {1, 1}}, &e))
	require.InDelta(t, 0.5, EaseEval(&e, 0.5), 1e-6)
	AnimExit()
	require.Equal(t, float32(0.5), EaseEval(&e, 0.5), "a table from before AnimExit reads as none")
}

func TestEaseConcurrentRegisterAndEval(t *testing.T) {
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(2)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				e := EaseBezier(float32(i%10)/10, 0.2, 0.7, float32(g))
				var p Ease
				EasePoints([][2]float32{{0, 0}, {float32(i%7+1) / 8, 0.5}, {1, 1}}, &p)
				EaseRegister("race"+strconv.Itoa(g), &e)
				EaseParse("race"+strconv.Itoa(g), &p)
			}
		}(g)
		go func() {
			defer wg.Done()
			e := EaseBezier(0.25, 0.1, 0.25, 1)
			for i := 0; i < 2000; i++ {
				EaseEval(&e, float32(i%100)/100)
			}
		}()
	}
	wg.Wait()
}

func TestPoolAddRejectsShortTables(t *testing.T) {
	id, _ := poolAdd([]float32{0, 0}, nil)
	require.Zero(t, id)
}
