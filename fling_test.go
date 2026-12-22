// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the touch physics: the velocity tracker and the spline fling.

package rasm

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestVtVelocity(t *testing.T) {
	var vt velocityTracker

	vtClear(&vt)
	vtAdd(&vt, 0, 0, 0)
	vtAdd(&vt, 10*time.Millisecond, 10, 20)
	vtAdd(&vt, 20*time.Millisecond, 20, 40)

	vx, vy, ok := vtVelocity(&vt, 20*time.Millisecond)
	require.True(t, ok)
	require.InDelta(t, 1000, vx, 1)
	require.InDelta(t, 2000, vy, 1)

	// a finger that rested before lifting has no velocity
	require.False(t, func() bool {
		_, _, ok := vtVelocity(&vt, 100*time.Millisecond)

		return ok
	}())
}

func TestSplinePosition(t *testing.T) {
	const p1 = 0.5 * flingInflexion

	lo := float32(0)

	for i := range flingSamples {
		target := float32(i) / flingSamples
		hi := float32(1)

		var want float32

		for range 32 {
			x := lo + (hi-lo)/2
			coef := 3 * x * (1 - x)
			at := coef*((1-x)*p1+x*flingInflexion) + x*x*x

			if FAbs(at-target) < 1e-5 {
				want = coef*((1-x)*0.5+x) + x*x*x

				break
			}

			if at > target {
				hi = x
			} else {
				lo = x
			}
		}

		require.InDelta(t, want, splinePosition(i), 1e-6, "sample %d", i)
	}

	require.InDelta(t, 1, splinePosition(flingSamples), 0)
}

func TestFlingStart(t *testing.T) {
	_, ok := flingStart(10, 1)
	require.False(t, ok, "below the minimum fling velocity")

	f, ok := flingStart(2000, 1)
	require.True(t, ok)
	require.Greater(t, f.Duration, time.Duration(0))
	require.Greater(t, f.DistancePx, float32(0))

	back, ok := flingStart(-2000, 1)
	require.True(t, ok)
	require.Less(t, back.DistancePx, float32(0))

	prev := float32(0)

	for _, ms := range []int{0, 10, 50, 100, 200} {
		d, done := flingAt(&f, time.Duration(ms)*time.Millisecond)
		require.GreaterOrEqual(t, d, prev)

		prev = d

		if done {
			break
		}
	}

	d, done := flingAt(&f, f.Duration)
	require.True(t, done)
	require.InDelta(t, f.DistancePx, d, 0)
}
