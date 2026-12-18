//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestKillTarget(t *testing.T) {
	resetAnimEngine()
	ox := &testTarget{}
	oy := &testTarget{}
	v1 := linearVars(time.Second)
	m1 := Tween(ox, []Track{scalarTrack(PropX, 10)}, &v1)
	v2 := linearVars(time.Second)
	m2 := Tween(oy, []Track{scalarTrack(PropX, 10)}, &v2)
	require.NotNil(t, m1)
	require.NotNil(t, m2)

	KillTarget(ox, PropX)
	Tick(0)
	Tick(500 * time.Millisecond)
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
	v := linearVars(time.Second)
	layout := Tween(ol, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, layout)

	v2 := linearVars(time.Second)
	fade := Tween(of, []Track{scalarTrack(PropOpacity, 1)}, &v2)
	require.NotNil(t, fade)

	Tick(0)
	require.InDelta(t, 0, ol.V[0], 1e-6, "the first tick only sets the clock")
	Tick(10 * time.Millisecond)
	require.InDelta(t, 10, ol.V[0], 1e-6, "layout jumps to its end")
	require.InDelta(t, 0.01, of.V[0], 1e-6, "opacity still animates")
	Tick(500 * time.Millisecond)
	require.InDelta(t, 0.5, of.V[0], 1e-6)
}

func TestSetTimeScale(t *testing.T) {
	t.Run("FractionalTicks", func(t *testing.T) {
		resetAnimEngine()
		SetTimeScale(0.1)
		v := linearVars(time.Second)
		m := Tween(&testTarget{}, []Track{scalarTrack(PropX, 10)}, &v)

		for i := range 11 {
			Tick(time.Duration(i) * time.Nanosecond)
		}
		require.Equal(t, time.Nanosecond, m.TotalTime())
	})

	resetAnimEngine()
	SetTimeScale(0.5)
	o := &testTarget{}
	v := linearVars(time.Second)
	require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
	Tick(0)
	Tick(time.Second)
	require.InDelta(t, 5, o.V[0], 1e-6)

	resetAnimEngine()
	SetLagSmoothing(100*time.Millisecond, 50*time.Millisecond)
	o = &testTarget{}
	v = linearVars(time.Second)
	require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
	Tick(0)
	Tick(time.Second)
	require.InDelta(t, 0.5, o.V[0], 1e-6, "a stall counts as the adjusted step")
}

func TestHostClock(t *testing.T) {
	resetAnimEngine()
	calls := 0
	SetClock(func() time.Duration {
		calls++

		return 10 * time.Second
	})
	SetHostClock(true)
	require.True(t, HostClock())
	o := &testTarget{}
	v := linearVars(time.Second)
	v.Paused = true
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)
	require.Zero(t, calls, "a host clock means the engine does not read the kit's")

	resetAnimEngine()
	calls = 0
	SetClock(func() time.Duration {
		calls++

		return 10 * time.Second
	})
	woke := 0
	SetWake(func() { woke++ })

	o = &testTarget{}
	v = linearVars(time.Second)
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
	v := linearVars(time.Second)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)
	require.True(t, Active())

	Exit()
	require.False(t, Active())
	require.False(t, Tick(time.Second))
	require.Equal(t, time.Duration(0), m.TotalTime())
}

func TestTick(t *testing.T) {
	t.Run("AnimTickReentrantUpdateCallback", func(t *testing.T) {
		resetAnimEngine()
		o := &testTarget{}
		v := linearVars(time.Second)
		calls := 0
		v.Events = EvMotionUpdate
		v.On = func(m *Motion, ev int) {
			calls++
			Tick(500 * time.Millisecond)
		}
		require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
		runWithTimeout(t, func() {
			Tick(0)
			Tick(500 * time.Millisecond)
		})
		require.Positive(t, calls)
		require.InDelta(t, 5, o.V[0], 1e-6)
	})

	t.Run("AnimTickReentrantTargetSet", func(t *testing.T) {
		resetAnimEngine()
		o := &reentrantTarget{}
		v := linearVars(time.Second)
		require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
		runWithTimeout(t, func() {
			Tick(0)
			Tick(500 * time.Millisecond)
		})
		require.InDelta(t, 5, o.V[0], 1e-6)
	})
}
