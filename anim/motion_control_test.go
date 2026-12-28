// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type hiddenTarget struct {
	testTarget

	hidden bool
}

func TestPlayer_CancelOwner(t *testing.T) {
	player := testPlayer()

	ox := &testTarget{}
	oy := &testTarget{}
	v1 := linearVars(time.Second)
	m1 := playTest(player, ox, 10, v1)
	v2 := linearVars(time.Second)
	m2 := playTest(player, oy, 10, v2)

	require.NotNil(t, m1)
	require.NotNil(t, m2)

	player.CancelOwner(ox)
	player.Tick(tickTime(0))
	player.Tick(tickTime(500 * time.Millisecond))
	require.InDelta(t, 0, ox.V[0], 1e-6)
	require.InDelta(t, 5, oy.V[0], 1e-6)
	require.True(t, player.Active())

	player.CancelOwner(oy)
	require.False(t, player.Active())
}

func TestPlayer_ReducedMotion(t *testing.T) {
	t.Run("RepeatBoundary", func(t *testing.T) {
		p := testPlayer()
		p.SetReducedMotion(true)

		x := 0.0
		m := Value(&x).To(10).Duration(time.Second).Ease(Linear).Repeat(-1).Play(p)

		defer m.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second / 2))
		require.Zero(t, m.Velocity())
		p.Tick(tickTime(time.Second))
		require.InDelta(t, 10, x, 0)
	})

	t.Run("adopted layout follows the destination", func(t *testing.T) {
		src, dst := testPlayer(), testPlayer()
		dst.SetReducedMotion(true)

		o := &testTarget{}
		v := linearVars(time.Second)
		playTest(src, o, 10, v).Release()
		dst.Adopt(src)
		dst.Tick(tickTime(0))
		dst.Tick(tickTime(time.Millisecond))
		require.InDelta(t, float32(10), o.V[0], 0)
	})

	player := testPlayer()

	player.SetReducedMotion(true)
	require.True(t, player.ReducedMotion())

	ol := &testTarget{}
	of := &testTarget{}
	v := linearVars(time.Second)
	layout := playTest(player, ol, 10, v)
	require.NotNil(t, layout)

	v2 := linearVars(time.Second)
	fade := Setter(of.set).To(1).Essential().Options(v2).Play(player)
	require.NotNil(t, fade)

	player.Tick(tickTime(0))
	require.InDelta(t, 0, ol.V[0], 1e-6, "the first tick only sets the clock")
	player.Tick(tickTime(10 * time.Millisecond))
	require.InDelta(t, 10, ol.V[0], 1e-6, "layout jumps to its end")
	require.InDelta(t, 0.01, of.V[0], 1e-6, "opacity still animates")
	player.Tick(tickTime(500 * time.Millisecond))
	require.InDelta(t, 0.5, of.V[0], 1e-6)
}

func TestPlayer_SetTimeScale(t *testing.T) {
	t.Run("FractionalTicks", func(t *testing.T) {
		player := testPlayer()
		player.SetTimeScale(0.1)

		v := linearVars(time.Second)
		m := playTest(player, &testTarget{}, 10, v)

		for i := range 11 {
			player.Tick(tickTime(time.Duration(i) * time.Nanosecond))
		}

		require.Equal(t, time.Nanosecond, m.TotalTime())
	})

	player := testPlayer()
	player.SetTimeScale(0.5)

	o := &testTarget{}
	v := linearVars(time.Second)
	require.NotNil(t, playTest(player, o, 10, v))
	player.Tick(tickTime(0))
	player.Tick(tickTime(time.Second))
	require.InDelta(t, 5, o.V[0], 1e-6)

	player = testPlayer()
	player.SetLagSmoothing(100*time.Millisecond, 50*time.Millisecond)

	o = &testTarget{}
	v = linearVars(time.Second)
	require.NotNil(t, playTest(player, o, 10, v))
	player.Tick(tickTime(0))
	player.Tick(tickTime(time.Second))
	require.InDelta(t, 0.5, o.V[0], 1e-6, "a stall counts as the adjusted step")
}

func TestPlayer_HostClock(t *testing.T) {
	player := testPlayer()

	calls := 0

	player.SetClock(func() time.Time {
		calls++

		return tickTime(10 * time.Second)
	})
	player.SetHostClock(true)
	require.True(t, player.HostClock())

	o := &testTarget{}
	v := linearVars(time.Second)

	v.Paused = true

	m := playTest(player, o, 10, v)

	require.NotNil(t, m)
	require.Zero(t, calls, "a host clock means the engine does not read Rasm's")

	player = testPlayer()

	calls = 0

	player.SetClock(func() time.Time {
		calls++

		return tickTime(10 * time.Second)
	})

	woke := 0

	player.SetWake(func() { woke++ })

	o = &testTarget{}
	v = linearVars(time.Second)
	v.Paused = true
	m = playTest(player, o, 10, v)

	require.Equal(t, 1, calls, "a motion started while frames stopped catches up")
	require.Zero(t, woke, "a paused motion does not wake the host")

	m.Play()
	require.Equal(t, 1, woke)
}

func TestPlayer_Adopt(t *testing.T) {
	t.Run("ResolveIncomingOwner", func(t *testing.T) {
		src := testPlayer()
		owner := new(managedTarget)
		dst := NewPlayerWithOwners(func(value any) any {
			if value == "alias" {
				return owner
			}

			return value
		})

		Setter(owner.set).To(1).Repeat(-1).Play(src.For("alias")).Release()
		dst.Adopt(src)
		dst.CancelOwner("alias")
		require.False(t, dst.Active())
		require.Equal(t, []string{"retain", "release"}, owner.events)
	})

	t.Run("interrupt can cancel a motion", func(t *testing.T) {
		src, dst := testPlayer(), testPlayer()
		target := &testTarget{}
		v := DefaultMotionVars()

		var events []string

		v.Events = EvMotionInterrupt
		v.On = func(m *Motion, _ int) {
			events = append(events, "interrupt")

			m.Cancel()
		}
		v.Cleanup = func() { events = append(events, "cleanup") }
		playTest(dst, target, 10, v).Release()
		playTest(src, target, 10, DefaultMotionVars()).Release()

		for _, p := range []*Player{dst, src} {
			p.Tick(tickTime(0))
			p.Tick(tickTime(time.Millisecond))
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
			playTest(p, target, 10, v).Release()
			p.Tick(tickTime(0))
			p.Tick(tickTime(time.Millisecond))
		}

		dst.Adopt(src)
		dst.CancelOwner(target)
		require.False(t, dst.Active())
		require.False(t, src.Active())
	}
}

func TestPlayer_Reset(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := playTest(player, o, 10, v)
	require.NotNil(t, m)
	require.True(t, player.Active())

	player.Reset()
	require.False(t, player.Active())
	require.False(t, player.Tick(tickTime(time.Second)))
	require.Equal(t, time.Duration(0), m.TotalTime())
}

func (o *hiddenTarget) AnimationVisible() bool {
	return !o.hidden
}

func TestPlayer_Tick(t *testing.T) {
	t.Run("CancelVisitedRootFromLast", func(t *testing.T) {
		p := testPlayer()
		a, b := p.Timeline(nil), p.Timeline(nil)

		defer a.Release()
		defer b.Release()

		a.Call(func(*Motion, int) {}, nil, ".2")
		b.Call(func(*Motion, int) { a.Cancel() }, nil, ".1")
		p.Tick(tickTime(0))
		require.False(t, p.Tick(tickTime(100*time.Millisecond)))
	})

	t.Run("MixedTimeline", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		hidden, visible := &hiddenTarget{hidden: true}, &testTarget{}
		v := linearVars(time.Second)
		tl := player.Timeline(nil)

		defer tl.Release()

		for _, target := range []testSetter{hidden, visible} {
			m := playTest(player, target, 10, v)
			tl.Add(m, "0")
			m.Release()
		}

		player.Tick(tickTime(0))
		player.Tick(tickTime(200 * time.Millisecond))
		require.Zero(t, hidden.V[0])
		require.InDelta(t, 2, visible.V[0], 1e-6)

		hidden.hidden = false

		player.Tick(tickTime(300 * time.Millisecond))
		require.InDelta(t, 3, hidden.V[0], 1e-6)

		hidden.hidden = true

		player.Tick(tickTime(time.Second))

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
			playTest(player, o, 10, v).Release()
		}, nil, "0.1")
		player.Tick(tickTime(0))
		player.Tick(tickTime(200 * time.Millisecond))

		o.hidden = false

		player.Tick(tickTime(300 * time.Millisecond))
		player.Tick(tickTime(400 * time.Millisecond))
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

			player.Tick(tickTime(500 * time.Millisecond))
		}
		require.NotNil(t, playTest(player, o, 10, v))
		runWithTimeout(t, func() {
			player.Tick(tickTime(0))
			player.Tick(tickTime(500 * time.Millisecond))
		})

		require.Positive(t, calls)
		require.InDelta(t, 5, o.V[0], 1e-6)
	})

	t.Run("AnimTickReentrantTargetSet", func(t *testing.T) {
		player := testPlayer()

		o := &reentrantTarget{player: player}
		v := linearVars(time.Second)
		require.NotNil(t, playTest(player, o, 10, v))
		runWithTimeout(t, func() {
			player.Tick(tickTime(0))
			player.Tick(tickTime(500 * time.Millisecond))
		})
		require.InDelta(t, 5, o.V[0], 1e-6)
	})
}
