//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDefaultSpring(t *testing.T) {
	s := DefaultSpring()
	require.InDelta(t, float32(100), s.Stiffness, 0)
	require.InDelta(t, float32(10), s.Damping, 0)
	require.InDelta(t, float32(1), s.Mass, 0)
	require.Zero(t, s.Velocity)
}

func TestSpringBounce(t *testing.T) {
	// root = 2 pi / (0.5 * 1.2); stiffness = root^2; damping at ratio 1 and 0.05
	noBounce := SpringBounce(0, 500*time.Millisecond)
	require.InDelta(t, 109.66227, noBounce.Stiffness, 1e-3)
	require.InDelta(t, 20.943951, noBounce.Damping, 1e-3)

	fullBounce := SpringBounce(1, 500*time.Millisecond)
	require.InDelta(t, 109.66227, fullBounce.Stiffness, 1e-3)
	require.InDelta(t, 1.047198, fullBounce.Damping, 1e-3)
	require.Less(t, fullBounce.Damping, noBounce.Damping)
}

func TestSpringDuration(t *testing.T) {
	s := SpringDuration(time.Second, 0, 0, 1)
	require.InDelta(t, 85.25593, s.Stiffness, 1e-3)
	require.InDelta(t, 18.466827, s.Damping, 1e-3)
	require.InDelta(t, float32(1), s.Mass, 0)
	require.LessOrEqual(t, (s.Settle(0, 100) - 892886*time.Microsecond).Abs(), 100*time.Microsecond,
		"a spring made to settle in a second settles near it")
}

func TestSpring_Eval(t *testing.T) {
	t.Run("SpringEvalEndpoints", func(t *testing.T) {
		s := Spring{Stiffness: 100, Damping: 10, Mass: 1, Velocity: 7}
		pos, vel := s.Eval(2, 9, 0)
		require.InDelta(t, float32(2), pos, 0)
		require.InDelta(t, float32(7), vel, 0)

		pos, vel = s.Eval(2, 9, 20*time.Second)
		require.InDelta(t, 9, pos, 1e-3)
		require.InDelta(t, 0, vel, 1e-3)
	})

	t.Run("SpringEvalCritical", func(t *testing.T) {
		s := Spring{Stiffness: 100, Damping: 20, Mass: 1}
		pos, _ := s.Eval(0, 1, time.Second)
		// e^-10 * (1 + 10)
		require.InDelta(t, 1-math.Exp(-10)*11, pos, 1e-5)
	})
}

func TestSpring_Settle(t *testing.T) {
	t.Run("SpringSettlePins", func(t *testing.T) {
		cases := []struct {
			name     string
			s        Spring
			from, to float32
			want     time.Duration
		}{
			{"default 0->100", DefaultSpring(), 0, 100, 1_271_659_800 * time.Nanosecond},
			{"default 0->1", DefaultSpring(), 0, 1, 1_352_982_700 * time.Nanosecond},
			{"critical", Spring{Stiffness: 100, Damping: 20, Mass: 1}, 0, 10, 564_231_800 * time.Nanosecond},
			{"overdamped", Spring{Stiffness: 100, Damping: 40, Mass: 1}, 0, 10, 1_145_828 * time.Microsecond},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				got := c.s.Settle(c.from, c.to)
				require.LessOrEqual(t, (got - c.want).Abs(), 10*time.Microsecond)
				require.LessOrEqual(t, got, 20*time.Second)
			})
		}
	})

	t.Run("SpringSettleRestThresholds", func(t *testing.T) {
		// at the settle time both the displacement and the velocity are within the rest thresholds
		s := DefaultSpring()
		from, to := float32(0), float32(100)
		at := s.Settle(from, to)
		pos, vel := s.Eval(from, to, at)
		require.InDelta(t, to, pos, 0.5)
		require.InDelta(t, 0, vel, 2.0)

		// a custom threshold settles no later than the default
		loose := s

		loose.RestDelta = 5
		loose.RestSpeed = 20
		require.LessOrEqual(t, loose.Settle(from, to), at)
	})

	t.Run("SpringSettleInvalid", func(t *testing.T) {
		s := DefaultSpring()
		require.Zero(t, s.Settle(float32(math.NaN()), 1))
		require.Zero(t, s.Settle(0, float32(math.Inf(1))))
	})
}

func TestDefaultInertia(t *testing.T) {
	in := DefaultInertia(3)
	require.InDelta(t, float32(3), in.Velocity, 0)
	require.InDelta(t, float32(0.8), in.Power, 0)
	require.Equal(t, 325*time.Millisecond, in.TimeConstant)
	require.Greater(t, in.Min, in.Max, "default bounds are none")
	require.InDelta(t, float32(500), in.BounceStiffness, 0)
	require.InDelta(t, float32(10), in.BounceDamping, 0)
}
