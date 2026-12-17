//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKillTarget(t *testing.T) {
	resetAnimEngine()
	ox := &testTarget{}
	oy := &testTarget{}
	v1 := linearVars(1)
	m1 := Tween(ox, []Track{scalarTrack(PropX, 10)}, &v1)
	v2 := linearVars(1)
	m2 := Tween(oy, []Track{scalarTrack(PropX, 10)}, &v2)
	require.NotNil(t, m1)
	require.NotNil(t, m2)

	KillTarget(ox, PropX)
	Tick(0)
	Tick(0.5)
	require.InDelta(t, 0, ox.V[0], 1e-6)
	require.InDelta(t, 5, oy.V[0], 1e-6)
	require.True(t, Active())

	KillTarget(oy, -1)
	require.False(t, Active())
}

func TestReducedMotion(t *testing.T) {
	resetAnimEngine()
	SetReducedMotion(true)
	require.True(t, ReducedMotion())

	ol := &testTarget{}
	of := &testTarget{}
	v := linearVars(1)
	layout := Tween(ol, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, layout)

	v2 := linearVars(1)
	fade := Tween(of, []Track{scalarTrack(PropOpacity, 1)}, &v2)
	require.NotNil(t, fade)

	Tick(0)
	require.InDelta(t, 0, ol.V[0], 1e-6, "the first tick only sets the clock")
	Tick(0.01)
	require.InDelta(t, 10, ol.V[0], 1e-6, "layout jumps to its end")
	require.InDelta(t, 0.01, of.V[0], 1e-6, "opacity still animates")
	Tick(0.5)
	require.InDelta(t, 0.5, of.V[0], 1e-6)
}

func TestSetTimeScale(t *testing.T) {
	resetAnimEngine()
	SetTimeScale(0.5)
	o := &testTarget{}
	v := linearVars(1)
	require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
	Tick(0)
	Tick(1.0)
	require.InDelta(t, 5, o.V[0], 1e-6)

	resetAnimEngine()
	SetLagSmoothing(0.1, 0.05)
	o = &testTarget{}
	v = linearVars(1)
	require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
	Tick(0)
	Tick(1.0)
	require.InDelta(t, 0.5, o.V[0], 1e-6, "a stall counts as the adjusted step")
}

func TestHostClock(t *testing.T) {
	resetAnimEngine()
	calls := 0
	SetClock(func() float64 {
		calls++

		return 10
	})
	SetHostClock(true)
	require.True(t, HostClock())
	o := &testTarget{}
	v := linearVars(1)
	v.Paused = true
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)
	require.Zero(t, calls, "a host clock means the engine does not read the kit's")

	resetAnimEngine()
	calls = 0
	SetClock(func() float64 {
		calls++

		return 10
	})
	woke := 0
	SetWake(func() { woke++ })

	o = &testTarget{}
	v = linearVars(1)
	v.Paused = true
	m = Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.Equal(t, 1, calls, "a motion started while frames stopped catches up")
	require.Zero(t, woke, "a paused motion does not wake the host")

	m.Play()
	require.Equal(t, 1, woke)
}

func TestExit(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)
	require.True(t, Active())

	Exit()
	require.False(t, Active())
	require.False(t, Tick(1))
	require.Equal(t, 0.0, m.TotalTime())
}

func TestTick(t *testing.T) {
	t.Run("AnimTickReentrantUpdateCallback", func(t *testing.T) {
		resetAnimEngine()
		o := &testTarget{}
		v := linearVars(1)
		calls := 0
		v.Events = EvMotionUpdate
		v.On = func(m *Motion, ev int) {
			calls++
			Tick(0.5)
		}
		require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
		runWithTimeout(t, func() {
			Tick(0)
			Tick(0.5)
		})
		require.Positive(t, calls)
		require.InDelta(t, 5, o.V[0], 1e-6)
	})

	t.Run("AnimTickReentrantTargetSet", func(t *testing.T) {
		resetAnimEngine()
		o := &reentrantTarget{}
		v := linearVars(1)
		require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
		runWithTimeout(t, func() {
			Tick(0)
			Tick(0.5)
		})
		require.InDelta(t, 5, o.V[0], 1e-6)
	})
}
