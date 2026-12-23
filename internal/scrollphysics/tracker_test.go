// SPDX-License-Identifier: GPL-3.0-or-later

package scrollphysics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTracker_Velocity(t *testing.T) {
	var vt Tracker

	vt.Clear()
	vt.Add(0, 0, 0)
	vt.Add(10*time.Millisecond, 10, 20)
	vt.Add(20*time.Millisecond, 20, 40)

	vx, vy, ok := vt.Velocity(20 * time.Millisecond)
	require.True(t, ok)
	require.InDelta(t, 1000, vx, 1)
	require.InDelta(t, 2000, vy, 1)

	// a finger that rested before lifting has no velocity
	require.False(t, func() bool {
		_, _, ok := vt.Velocity(100 * time.Millisecond)

		return ok
	}())
}
