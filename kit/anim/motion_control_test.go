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
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(time.Second)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)

	require.True(t, Tick(0), "the first tick only sets the clock")
	require.InDelta(t, 0, o.V[0], 1e-6)
	require.True(t, Tick(250*time.Millisecond))

	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.InDelta(t, 0.25, m.Progress(), 1e-6)
	require.True(t, Tick(500*time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)

	require.False(t, Tick(time.Second))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.False(t, Active())
	require.False(t, m.Active())
}

func TestMotion_Reverse(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(time.Second)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)

	Tick(0)
	Tick(500 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)

	m.Reverse()
	require.True(t, m.Reversed())
	require.False(t, Tick(time.Second))
	require.InDelta(t, 0, o.V[0], 1e-6)
}

func TestMotion_Seek(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(time.Second)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)
	Tick(0)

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
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(time.Second)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	Tick(0)
	Tick(250 * time.Millisecond)
	require.InDelta(t, 2.5, o.V[0], 1e-6)

	m.Pause()
	require.True(t, m.Paused())
	Tick(500 * time.Millisecond)
	require.InDelta(t, 2.5, o.V[0], 1e-6, "paused motions do not advance")
	m.Resume()
	require.False(t, m.Paused())
	Tick(750 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestMotion_Restart(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(time.Second)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	Tick(0)
	Tick(500 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)

	m.Restart()
	require.InDelta(t, 0, o.V[0], 1e-6)
	Tick(750 * time.Millisecond)
	require.InDelta(t, 2.5, o.V[0], 1e-6)
}

func TestMotion_TimeScale(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(time.Second)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	Tick(0)
	Tick(500 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)

	require.True(t, m.SetProgress(0.25))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.InDelta(t, 0.25, m.Progress(), 1e-6)
	require.True(t, m.SetTotalProgress(0.75))
	require.InDelta(t, 7.5, o.V[0], 1e-6)

	resetAnimEngine()
	o = &testTarget{}
	v = linearVars(time.Second)
	m = Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.True(t, m.SetTimeScale(2))
	require.Equal(t, 2.0, m.TimeScale())

	Tick(0)
	Tick(250 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)
	require.False(t, m.SetTimeScale(math.NaN()))
	require.Equal(t, 2.0, m.TimeScale())
}

func TestMotion_Velocity(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(time.Second)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	Tick(0)
	Tick(500 * time.Millisecond)
	require.InDelta(t, 10, m.Velocity(PropX), 0.1)
	require.Zero(t, m.Velocity(PropY))
}

func TestMotion_Complete(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(time.Second)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	m.Complete()
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.True(t, m.Paused())
	require.False(t, Active())

	require.True(t, m.Seek(500*time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)
	m.Kill()
	require.True(t, m.Seek(750*time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6, "a killed motion stays killed")
	require.False(t, Active())
}
