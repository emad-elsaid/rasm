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
