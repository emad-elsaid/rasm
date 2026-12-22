//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMotion_Progress(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)

	require.True(t, player.Tick(0), "the first tick only sets the clock")
	require.InDelta(t, 0, o.V[0], 1e-6)
	require.True(t, player.Tick(250*time.Millisecond))

	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.InDelta(t, 0.25, m.Progress(), 1e-6)
	require.True(t, player.Tick(500*time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)

	require.False(t, player.Tick(time.Second))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.False(t, player.Active())
	require.False(t, m.Active())
}

func TestMotion_Reverse(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)

	player.Tick(0)
	player.Tick(500 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)

	m.Reverse()
	require.True(t, m.Reversed())
	require.False(t, player.Tick(time.Second))
	require.InDelta(t, 0, o.V[0], 1e-6)
}

func TestMotion_Seek(t *testing.T) {
	t.Run("EndlessCycleOverflow", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		v := linearVars(MaxMotionTime)

		v.Repeat = -1
		v.RepeatDelay = time.Nanosecond

		m := player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 10)}, &v)

		defer m.Release()

		require.True(t, m.Seek(MaxMotionTime))
		require.InDelta(t, 1.0, m.Progress(), 0)

		v.Duration -= time.Nanosecond

		exact := player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 10)}, &v)

		defer exact.Release()

		require.True(t, exact.Seek(MaxMotionTime))
		require.Zero(t, exact.Progress())
	})

	t.Run("PausedHiddenDescendant", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		o := &hiddenTarget{hidden: true}
		v := linearVars(time.Second)
		child := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)

		defer child.Release()

		inner := player.Timeline(nil)

		defer inner.Release()

		inner.Add(child, "0")

		tl := player.Timeline(nil)

		defer tl.Release()

		tl.Add(inner, "0")
		tl.Pause()
		require.True(t, tl.Seek(250*time.Millisecond))

		o.hidden = false

		player.Tick(0)
		require.True(t, tl.Paused())
		require.InDelta(t, 2.5, o.V[0], 1e-6)
	})

	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)
	player.Tick(0)

	require.True(t, m.Seek(250*time.Millisecond))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.True(t, m.Seek(-5*time.Second))
	require.InDelta(t, 0, o.V[0], 1e-6)
	require.True(t, m.Seek(5*time.Second))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.False(t, m.SetProgress(math.NaN()))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.Equal(t, time.Second, m.TotalTime())
}

func TestMotion_Pause(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)

	player.Tick(0)
	player.Tick(250 * time.Millisecond)
	require.InDelta(t, 2.5, o.V[0], 1e-6)

	m.Pause()
	require.True(t, m.Paused())
	player.Tick(500 * time.Millisecond)
	require.InDelta(t, 2.5, o.V[0], 1e-6, "paused motions do not advance")
	m.Resume()
	require.False(t, m.Paused())
	player.Tick(750 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestMotion_Restart(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)

	player.Tick(0)
	player.Tick(500 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)

	m.Restart()
	require.InDelta(t, 0, o.V[0], 1e-6)
	player.Tick(750 * time.Millisecond)
	require.InDelta(t, 2.5, o.V[0], 1e-6)
}

func TestMotion_TimeScale(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)

	player.Tick(0)
	player.Tick(500 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)

	require.True(t, m.SetProgress(0.25))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.InDelta(t, 0.25, m.Progress(), 1e-6)
	require.True(t, m.SetTotalProgress(0.75))
	require.InDelta(t, 7.5, o.V[0], 1e-6)

	player = testPlayer()

	o = &testTarget{}
	v = linearVars(time.Second)
	m = player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.True(t, m.SetTimeScale(2))
	require.InDelta(t, 2.0, m.TimeScale(), 0)

	player.Tick(0)
	player.Tick(250 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)
	require.False(t, m.SetTimeScale(math.NaN()))
	require.InDelta(t, 2.0, m.TimeScale(), 0)
}

func TestMotion_Velocity(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)

	player.Tick(0)
	player.Tick(500 * time.Millisecond)
	require.InDelta(t, 10, m.Velocity(PropX), 0.1)
	require.Zero(t, m.Velocity(PropY))
}

func TestMotion_Complete(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	m.Complete()
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.True(t, m.Paused())
	require.False(t, player.Active())

	require.True(t, m.Seek(500*time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)
	m.Kill()
	require.True(t, m.Seek(750*time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6, "a killed motion stays killed")
	require.False(t, player.Active())
}
