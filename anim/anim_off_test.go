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
	require.InDelta(t, float32(0.3), e.Eval(0.3), 0)
	require.Equal(t, Ease{}, EaseBezier(0, 0, 1, 1))

	e, ok = EasePoints([][2]float32{{0, 0}, {1, 1}})
	require.False(t, ok)

	e, ok = EasePath("M0,0 C1,1 1,1 1,1")
	require.False(t, ok)

	var parser EaseParser

	require.False(t, parser.Register("name", e))

	_, ok = parser.Parse("name")
	require.False(t, ok)

	s := DefaultSpring()
	require.Equal(t, Spring{}, s)
	require.Equal(t, Spring{}, SpringBounce(1, time.Second))
	require.Equal(t, Spring{}, SpringDuration(time.Second, 0, 0, 1))

	pos, vel := s.Eval(1, 9, 500*time.Millisecond)
	require.InDelta(t, float32(9), pos, 0)
	require.Zero(t, vel)
	require.Zero(t, s.Settle(0, 1))
	require.Equal(t, Inertia{Velocity: 3}, DefaultInertia(3))

	var props Properties

	require.Zero(t, props.Prop("x"))
	require.Empty(t, props.PropName(PropX))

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
	player := NewPlayer()
	freed := false
	vars := &MotionVars{Cleanup: func() { freed = true }}
	require.Nil(t, player.Tween(nil, nil, vars))
	require.True(t, freed)

	freed = false
	vars = &MotionVars{Cleanup: func() { freed = true }}
	require.Nil(t, player.Timeline(vars))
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
	require.InDelta(t, 1.0, m.Progress(), 0)
	require.InDelta(t, 1.0, m.TimeScale(), 0)
	require.Zero(t, m.Velocity(PropX))

	m.Retain()
	m.Release()
}

func TestPlayer_SetHostClock(t *testing.T) {
	player := NewPlayer()
	require.False(t, player.Tick(time.Second))
	require.False(t, player.Active())
	require.False(t, player.ReducedMotion())
	require.False(t, player.HostClock())

	player.SetReducedMotion(true)
	player.SetTimeScale(2)
	player.SetLagSmoothing(time.Second, time.Second)
	player.KillTarget(nil, -1)
	player.SetHostClock(true)
	player.SetClock(nil)
	player.SetWake(nil)
	player.Reset()
}
