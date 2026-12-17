// Tests for the touch physics: the velocity tracker and the spline fling.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVelocityTrackerSlope(t *testing.T) {
	var vt velocityTracker
	vtClear(&vt)
	vtAdd(&vt, 0, 0, 0)
	vtAdd(&vt, 10, 10, 20)
	vtAdd(&vt, 20, 20, 40)
	vx, vy, ok := vtVelocity(&vt, 20)
	require.True(t, ok)
	require.InDelta(t, 1000, vx, 1)
	require.InDelta(t, 2000, vy, 1)

	// a finger that rested before lifting has no velocity
	require.False(t, func() bool {
		_, _, ok := vtVelocity(&vt, 100)
		return ok
	}())
}

func TestFlingSpline(t *testing.T) {
	var f fling
	require.False(t, flingStart(&f, 10, 1), "below the minimum fling velocity")
	require.True(t, flingStart(&f, 2000, 1))
	require.Greater(t, f.DurationMS, float32(0))
	require.Greater(t, f.DistancePx, float32(0))

	var back fling
	require.True(t, flingStart(&back, -2000, 1))
	require.Less(t, back.DistancePx, float32(0))

	prev := float32(0)

	for _, ms := range []float64{0, 10, 50, 100, 200} {
		d, done := flingAt(&f, ms)
		require.GreaterOrEqual(t, d, prev)
		prev = d
		if done {
			break
		}
	}
	d, done := flingAt(&f, 1e9)
	require.True(t, done)
	require.Equal(t, f.DistancePx, d)
}
