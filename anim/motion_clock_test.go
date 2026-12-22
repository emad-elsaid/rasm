//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPlayer_KillTarget(t *testing.T) {
	player := testPlayer()

	ox := &testTarget{}
	oy := &testTarget{}
	v1 := linearVars(time.Second)
	m1 := player.Tween(ox, []Track{scalarTrack(PropX, 10)}, &v1)
	v2 := linearVars(time.Second)
	m2 := player.Tween(oy, []Track{scalarTrack(PropX, 10)}, &v2)

	require.NotNil(t, m1)
	require.NotNil(t, m2)

	player.KillTarget(ox, PropX)
	player.Tick(0)
	player.Tick(500 * time.Millisecond)
	require.InDelta(t, 0, ox.V[0], 1e-6)
	require.InDelta(t, 5, oy.V[0], 1e-6)
	require.True(t, player.Active())

	player.KillTarget(oy, -1)
	require.False(t, player.Active())
}

func TestPlayer_ReducedMotion(t *testing.T) {
	t.Run("adopted layout follows the destination", func(t *testing.T) {
		src, dst := testPlayer(), testPlayer()
		dst.SetReducedMotion(true)

		o := &testTarget{}
		v := linearVars(time.Second)
		src.Tween(o, []Track{scalarTrack(PropX, 10)}, &v).Release()
		dst.Adopt(src)
		dst.Tick(0)
		dst.Tick(time.Millisecond)
		require.InDelta(t, float32(10), o.V[0], 0)
	})

	player := testPlayer()

	player.SetReducedMotion(true)
	require.True(t, player.ReducedMotion())

	ol := &testTarget{}
	of := &testTarget{}
	v := linearVars(time.Second)
	layout := player.Tween(ol, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, layout)

	v2 := linearVars(time.Second)
	fade := player.Tween(of, []Track{scalarTrack(PropOpacity, 1)}, &v2)
	require.NotNil(t, fade)

	player.Tick(0)
	require.InDelta(t, 0, ol.V[0], 1e-6, "the first tick only sets the clock")
	player.Tick(10 * time.Millisecond)
	require.InDelta(t, 10, ol.V[0], 1e-6, "layout jumps to its end")
	require.InDelta(t, 0.01, of.V[0], 1e-6, "opacity still animates")
	player.Tick(500 * time.Millisecond)
	require.InDelta(t, 0.5, of.V[0], 1e-6)
}

func TestPlayer_SetTimeScale(t *testing.T) {
	t.Run("FractionalTicks", func(t *testing.T) {
		player := testPlayer()
		player.SetTimeScale(0.1)

		v := linearVars(time.Second)
		m := player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 10)}, &v)

		for i := range 11 {
			player.Tick(time.Duration(i) * time.Nanosecond)
		}

		require.Equal(t, time.Nanosecond, m.TotalTime())
	})

	player := testPlayer()
	player.SetTimeScale(0.5)

	o := &testTarget{}
	v := linearVars(time.Second)
	require.NotNil(t, player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
	player.Tick(0)
	player.Tick(time.Second)
	require.InDelta(t, 5, o.V[0], 1e-6)

	player = testPlayer()
	player.SetLagSmoothing(100*time.Millisecond, 50*time.Millisecond)

	o = &testTarget{}
	v = linearVars(time.Second)
	require.NotNil(t, player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
	player.Tick(0)
	player.Tick(time.Second)
	require.InDelta(t, 0.5, o.V[0], 1e-6, "a stall counts as the adjusted step")
}

func TestPlayer_HostClock(t *testing.T) {
	player := testPlayer()

	calls := 0

	player.SetClock(func() time.Duration {
		calls++

		return 10 * time.Second
	})
	player.SetHostClock(true)
	require.True(t, player.HostClock())

	o := &testTarget{}
	v := linearVars(time.Second)

	v.Paused = true

	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)

	require.NotNil(t, m)
	require.Zero(t, calls, "a host clock means the engine does not read Rasm's")

	player = testPlayer()

	calls = 0

	player.SetClock(func() time.Duration {
		calls++

		return 10 * time.Second
	})

	woke := 0

	player.SetWake(func() { woke++ })

	o = &testTarget{}
	v = linearVars(time.Second)
	v.Paused = true
	m = player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)

	require.Equal(t, 1, calls, "a motion started while frames stopped catches up")
	require.Zero(t, woke, "a paused motion does not wake the host")

	m.Play()
	require.Equal(t, 1, woke)
}

func TestPlayer_Adopt(t *testing.T) {
	t.Run("interrupt can kill a multi-track motion", func(t *testing.T) {
		src, dst := testPlayer(), testPlayer()
		target := &testTarget{}
		tracks := []Track{scalarTrack(PropX, 10), scalarTrack(PropY, 20)}
		v := DefaultMotionVars()

		var events []string

		v.Events = EvMotionInterrupt
		v.On = func(m *Motion, _ int) {
			events = append(events, "interrupt")

			m.Kill()
		}
		v.Cleanup = func() { events = append(events, "cleanup") }
		dst.Tween(target, tracks, &v).Release()
		src.Tween(target, tracks, nil).Release()

		for _, p := range []*Player{dst, src} {
			p.Tick(0)
			p.Tick(time.Millisecond)
		}

		dst.Adopt(src)
		require.Equal(t, []string{"interrupt", "cleanup"}, events)
	})

	for _, overwrite := range []int{OverwriteNone, OverwriteAuto} {
		src, dst := testPlayer(), testPlayer()
		target := &testTarget{}
		v := linearVars(time.Second)

		v.Overwrite = overwrite

		for _, p := range []*Player{dst, src} {
			p.Tween(target, []Track{scalarTrack(PropX, 10)}, &v).Release()
			p.Tick(0)
			p.Tick(time.Millisecond)
		}

		dst.Adopt(src)
		dst.KillTarget(target, -1)
		require.False(t, dst.Active())
		require.False(t, src.Active())
	}
}

func TestPlayer_Reset(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)
	require.True(t, player.Active())

	player.Reset()
	require.False(t, player.Active())
	require.False(t, player.Tick(time.Second))
	require.Equal(t, time.Duration(0), m.TotalTime())
}

type hiddenTarget struct {
	testTarget
	hidden bool
}

func (o *hiddenTarget) AnimationVisible() bool {
	return !o.hidden
}

func TestPlayer_Tick(t *testing.T) {
	t.Run("MixedTimeline", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		hidden, visible := &hiddenTarget{hidden: true}, &testTarget{}
		v := linearVars(time.Second)
		tl := player.Timeline(nil)

		defer tl.Release()

		for _, target := range []Target{hidden, visible} {
			m := player.Tween(target, []Track{scalarTrack(PropX, 10)}, &v)
			tl.Add(m, "0")
			m.Release()
		}

		player.Tick(0)
		player.Tick(200 * time.Millisecond)
		require.Zero(t, hidden.V[0])
		require.InDelta(t, 2, visible.V[0], 1e-6)

		hidden.hidden = false

		player.Tick(300 * time.Millisecond)
		require.InDelta(t, 3, hidden.V[0], 1e-6)

		hidden.hidden = true

		player.Tick(time.Second)

		require.False(t, player.Active())
		require.InDelta(t, 10, hidden.V[0], 1e-6)
	})

	t.Run("HiddenTweenCreatedDuringTick", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		o := &hiddenTarget{hidden: true}
		tl := player.Timeline(nil)

		defer tl.Release()

		tl.Call(func(*Motion, int) {
			v := linearVars(time.Second)
			player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v).Release()
		}, nil, "0.1")
		player.Tick(0)
		player.Tick(200 * time.Millisecond)

		o.hidden = false

		player.Tick(300 * time.Millisecond)
		player.Tick(400 * time.Millisecond)
		require.InDelta(t, 1, o.V[0], 1e-6)
	})

	t.Run("AnimTickReentrantUpdateCallback", func(t *testing.T) {
		player := testPlayer()

		o := &testTarget{}
		v := linearVars(time.Second)
		calls := 0

		v.Events = EvMotionUpdate
		v.On = func(m *Motion, ev int) {
			calls++

			player.Tick(500 * time.Millisecond)
		}
		require.NotNil(t, player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
		runWithTimeout(t, func() {
			player.Tick(0)
			player.Tick(500 * time.Millisecond)
		})

		require.Positive(t, calls)
		require.InDelta(t, 5, o.V[0], 1e-6)
	})

	t.Run("AnimTickReentrantTargetSet", func(t *testing.T) {
		player := testPlayer()

		o := &reentrantTarget{player: player}
		v := linearVars(time.Second)
		require.NotNil(t, player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
		runWithTimeout(t, func() {
			player.Tick(0)
			player.Tick(500 * time.Millisecond)
		})
		require.InDelta(t, 5, o.V[0], 1e-6)
	})
}
