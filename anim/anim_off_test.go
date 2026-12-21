//go:build noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAvailable(t *testing.T) {
	require.False(t, Available())

	e, ok := ParseEase("linear")
	require.False(t, ok)
	require.Equal(t, Ease{}, e)
	require.Equal(t, float32(0.3), e.Eval(0.3))
	require.Equal(t, Ease{}, EaseBezier(0, 0, 1, 1))

	e, ok = EasePoints([][2]float32{{0, 0}, {1, 1}})
	require.False(t, ok)

	e, ok = EasePath("M0,0 C1,1 1,1 1,1")
	require.False(t, ok)
	require.False(t, EaseRegister("name", &e))

	s := DefaultSpring()
	require.Equal(t, Spring{}, s)
	require.Equal(t, Spring{}, SpringBounce(1, time.Second))
	require.Equal(t, Spring{}, SpringDuration(time.Second, 0, 0, 1))

	pos, vel := s.Eval(1, 9, 500*time.Millisecond)
	require.Equal(t, float32(9), pos)
	require.Zero(t, vel)
	require.Zero(t, s.Settle(0, 1))
	require.Equal(t, Inertia{Velocity: 3}, DefaultInertia(3))

	require.Zero(t, Prop("x"))
	require.Empty(t, PropName(PropX))

	_, unit, rel, ok := ParseValue("10px")
	require.False(t, ok)
	require.Equal(t, UnitNone, unit)
	require.Equal(t, 0, rel)

	require.Equal(t, MotionVars{}, DefaultMotionVars())
	require.Zero(t, ClampRepeat(-1))
	require.True(t, (&MotionVars{}).Normalize())

	dur, ease := MotionDefaults(3, false)
	require.Zero(t, dur)
	require.Equal(t, Ease{}, ease)
}

func TestMotion_Call(t *testing.T) {
	freed := false
	vars := &MotionVars{Cleanup: func() { freed = true }}
	require.Nil(t, Tween(nil, nil, vars))
	require.True(t, freed)

	freed = false
	vars = &MotionVars{Cleanup: func() { freed = true }}
	require.Nil(t, Timeline(vars))
	require.True(t, freed)

	require.Zero(t, (*Motion)(nil).Add(nil, ""))
	require.Zero(t, (*Motion)(nil).Label("a", ""))

	freed = false

	require.Zero(t, (*Motion)(nil).Call(func(*Motion, int) {}, func() { freed = true }, ""))
	require.True(t, freed)
	require.Equal(t, time.Duration(-1), (*Motion)(nil).LabelTime("a"))

	require.Equal(t, []time.Duration{0, 0, 0}, StaggerOffsets(&Stagger{}, 3))
	require.Nil(t, StaggerOffsets(&Stagger{}, 0))
}

func TestMotion_Play(t *testing.T) {
	var m Motion

	m.Play()
	m.Pause()
	m.Resume()
	m.Reverse()
	m.Restart()

	require.True(t, m.Seek(time.Second))
	require.True(t, m.SetProgress(0.5))
	require.True(t, m.SetTotalProgress(0.5))
	require.True(t, m.SetTimeScale(2))

	m.Complete()
	m.Kill()
	require.False(t, m.Active())
	require.False(t, m.Paused())
	require.False(t, m.Reversed())

	require.Zero(t, m.Time())
	require.Zero(t, m.TotalTime())
	require.Zero(t, m.Duration())
	require.Zero(t, m.TotalDuration())
	require.Equal(t, 1.0, m.Progress())
	require.Equal(t, 1.0, m.TimeScale())
	require.Zero(t, m.Velocity(PropX))

	m.Retain()
	m.Release()
}

func TestSetHostClock(t *testing.T) {
	require.False(t, Tick(time.Second))
	require.False(t, Active())
	require.False(t, ReducedMotion())
	require.False(t, HostClock())

	SetReducedMotion(true)
	SetTimeScale(2)
	SetLagSmoothing(time.Second, time.Second)
	KillTarget(nil, -1)
	SetHostClock(true)
	SetClock(nil)
	SetWake(nil)
	Exit()
}
