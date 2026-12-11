//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSpringDefaultPins(t *testing.T) {
	s := SpringDefault()
	require.Equal(t, float32(100), s.Stiffness)
	require.Equal(t, float32(10), s.Damping)
	require.Equal(t, float32(1), s.Mass)
	require.Zero(t, s.Velocity)
}

func TestSpringBouncePins(t *testing.T) {
	// root = 2 pi / (0.5 * 1.2); stiffness = root^2; damping at ratio 1 and 0.05
	noBounce := SpringBounce(0, 0.5)
	require.InDelta(t, 109.66227, noBounce.Stiffness, 1e-3)
	require.InDelta(t, 20.943951, noBounce.Damping, 1e-3)

	fullBounce := SpringBounce(1, 0.5)
	require.InDelta(t, 109.66227, fullBounce.Stiffness, 1e-3)
	require.InDelta(t, 1.047198, fullBounce.Damping, 1e-3)
	require.Less(t, fullBounce.Damping, noBounce.Damping)
}

func TestSpringDurationPins(t *testing.T) {
	s := SpringDuration(1, 0, 0, 1)
	require.InDelta(t, 85.25593, s.Stiffness, 1e-3)
	require.InDelta(t, 18.466827, s.Damping, 1e-3)
	require.Equal(t, float32(1), s.Mass)
	require.InDelta(t, 0.892886, SpringSettle(&s, 0, 100), 1e-4,
		"a spring made to settle in a second settles near it")
}

func TestSpringEvalEndpoints(t *testing.T) {
	s := Spring{Stiffness: 100, Damping: 10, Mass: 1, Velocity: 7}
	var pos, vel float32
	SpringEval(&s, 2, 9, 0, &pos, &vel)
	require.Equal(t, float32(2), pos)
	require.Equal(t, float32(7), vel)

	SpringEval(&s, 2, 9, 20, &pos, &vel)
	require.InDelta(t, 9, pos, 1e-3)
	require.InDelta(t, 0, vel, 1e-3)
}

func TestSpringEvalCritical(t *testing.T) {
	s := Spring{Stiffness: 100, Damping: 20, Mass: 1}
	var pos, vel float32
	SpringEval(&s, 0, 1, 1, &pos, &vel)
	// e^-10 * (1 + 10)
	require.InDelta(t, 1-math.Exp(-10)*11, pos, 1e-5)
}

func TestSpringSettlePins(t *testing.T) {
	cases := []struct {
		name      string
		s         Spring
		from, to  float32
		want, tol float64
	}{
		{"default 0->100", SpringDefault(), 0, 100, 1.2716598, 1e-5},
		{"default 0->1", SpringDefault(), 0, 1, 1.3529827, 1e-5},
		{"critical", Spring{Stiffness: 100, Damping: 20, Mass: 1}, 0, 10, 0.5642318, 1e-5},
		{"overdamped", Spring{Stiffness: 100, Damping: 40, Mass: 1}, 0, 10, 1.1458280, 1e-5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := SpringSettle(&c.s, c.from, c.to)
			require.InDelta(t, c.want, got, c.tol)
			require.LessOrEqual(t, got, 20.0)
		})
	}
}

func TestSpringSettleRestThresholds(t *testing.T) {
	// at the settle time both the displacement and the velocity are within the rest thresholds
	s := SpringDefault()
	from, to := float32(0), float32(100)
	at := SpringSettle(&s, from, to)
	var pos, vel float32
	SpringEval(&s, from, to, at, &pos, &vel)
	require.InDelta(t, to, pos, 0.5)
	require.InDelta(t, 0, vel, 2.0)

	// a custom threshold settles no later than the default
	loose := s
	loose.RestDelta = 5
	loose.RestSpeed = 20
	require.LessOrEqual(t, SpringSettle(&loose, from, to), at)
}

func TestSpringSettleInvalid(t *testing.T) {
	s := SpringDefault()
	require.Zero(t, SpringSettle(&s, float32(math.NaN()), 1))
	require.Zero(t, SpringSettle(&s, 0, float32(math.Inf(1))))
}

func TestInertiaDefault(t *testing.T) {
	in := InertiaDefault(3)
	require.Equal(t, float32(3), in.Velocity)
	require.Equal(t, float32(0.8), in.Power)
	require.Equal(t, float32(0.325), in.TimeConstant)
	require.Greater(t, in.Min, in.Max, "default bounds are none")
	require.Equal(t, float32(500), in.BounceStiffness)
	require.Equal(t, float32(10), in.BounceDamping)
}
