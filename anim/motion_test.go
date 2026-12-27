// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type testTarget struct {
	V [4]float32
}

func (o *testTarget) set(v float32) {
	o.V[0] = v
}

type testSetter interface{ set(value float32) }

func playTest(p *Player, o testSetter, to float32, v MotionVars) *Motion {
	return Setter(o.set).To(to).Key(o).Options(v).Play(p.For(o))
}

type managedTarget struct {
	testTarget
	events   []string
	onRetain func()
}

func (o *managedTarget) RetainAnimation() {
	o.events = append(o.events, "retain")
	if o.onRetain != nil {
		o.onRetain()
	}
}

func (o *managedTarget) ReleaseAnimation() {
	o.events = append(o.events, "release")
}

func TestAnimation_Play(t *testing.T) {
	t.Run("IgnoredKey", func(t *testing.T) {
		x := 0
		v := DefaultMotionVars()

		v.Overwrite = OverwriteNone

		m := Value(&x).To(1).Key(math.NaN()).Options(v).Play(testPlayer())
		require.NotNil(t, m)
		m.Release()
	})

	for _, tc := range []struct {
		name       string
		key, owner any
	}{
		{"NaNKey", math.NaN(), nil},
		{"NaNOwner", 1, [1]float64{math.NaN()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := testPlayer()
			x := 0
			cleaned := 0
			v := DefaultMotionVars()

			v.Cleanup = func() { cleaned++ }

			m := Value(&x).To(1).Options(v).Key(tc.key).Play(p.For(tc.owner))
			require.Nil(t, m)
			require.Equal(t, 1, cleaned)
			require.False(t, p.Active())
		})
	}

	t.Run("CanceledBeforeClaim", func(t *testing.T) {
		p := testPlayer()
		x := 0
		first := Value(&x).To(2).Play(p)

		defer first.Release()

		owner := &managedTarget{}

		owner.onRetain = func() { p.CancelOwner(owner) }
		Value(&x).To(1).Play(p.For(owner)).Release()
		require.True(t, first.Active())
		require.Equal(t, []string{"retain", "release"}, owner.events)
	})

	t.Run("LargeTrack", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		o := &testTarget{}
		keys := make([]float32, 65537)

		keys[len(keys)-1] = 9

		m := Setter(o.set).Keyframes(keys...).Play(player)
		require.NotNil(t, m)

		defer m.Release()

		m.Complete()
		require.InDelta(t, float32(9), o.V[0], 0)
	})

	t.Run("MinimumDelay", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		v := linearVars(MaxMotionTime)

		v.Delay = math.MinInt64
		v.Immediate = true

		m := playTest(player, &testTarget{}, 1, v)

		defer m.Release()

		require.Equal(t, MaxMotionTime, m.TotalTime())
	})

	t.Run("TimelineOwnsReleasedTween", func(t *testing.T) {
		player := testPlayer()
		t.Cleanup(player.Reset)

		o := &managedTarget{}
		v := linearVars(time.Second)

		v.Cleanup = func() { o.events = append(o.events, "cleanup") }
		playTest(player, o, 10, v).Release()

		player.Tick(tickTime(0))
		player.Tick(tickTime(500 * time.Millisecond))
		require.Equal(t, []string{"retain"}, o.events)
		require.InDelta(t, float32(5), o.V[0], 0)

		player.Tick(tickTime(time.Second))
		player.CancelOwner(o)
		require.InDelta(t, float32(10), o.V[0], 0)
		require.Equal(t, []string{"retain", "release", "cleanup"}, o.events)
	})

	t.Run("MotionInvalidTrack", func(t *testing.T) {
		player := testPlayer()

		o := &testTarget{}
		v := linearVars(time.Second)
		freed := false

		v.Cleanup = func() { freed = true }

		m := Setter(o.set).Options(v).Play(player)
		require.Nil(t, m)
		require.True(t, freed)

		v = linearVars(time.Second)
		m = Setter(o.set).To(float32(math.NaN())).Options(v).Play(player)
		require.Nil(t, m)
	})

	t.Run("CurrentAndExplicitStart", func(t *testing.T) {
		// Start at the current value.
		player := testPlayer()

		o := &testTarget{V: [4]float32{5}}
		v := linearVars(time.Second)
		m := Value(&o.V[0]).To(10).Options(v).Play(player)
		require.NotNil(t, m)
		player.Tick(tickTime(0))
		player.Tick(tickTime(500 * time.Millisecond))
		require.InDelta(t, 7.5, o.V[0], 1e-6)

		// Start at the given value and end at the current one.
		player = testPlayer()

		o = &testTarget{V: [4]float32{10}}
		v = linearVars(time.Second)
		m = Setter(o.set).From(0).To(o.V[0]).Options(v).Play(player)
		require.NotNil(t, m)
		player.Tick(tickTime(0))
		player.Tick(tickTime(500 * time.Millisecond))
		require.InDelta(t, 5, o.V[0], 1e-6)
	})

	t.Run("MotionOverwrite", func(t *testing.T) {
		player := testPlayer()

		o := &testTarget{}
		interrupted := false
		v1 := linearVars(time.Second)

		v1.Overwrite = OverwriteAuto
		v1.Events = EvMotionInterrupt
		v1.On = func(m *Motion, event int) {
			if event == EvMotionInterrupt {
				interrupted = true
			}
		}

		m1 := playTest(player, o, 10, v1)
		require.NotNil(t, m1)

		v2 := linearVars(time.Second)

		v2.Overwrite = OverwriteAuto

		m2 := playTest(player, o, 20, v2)
		require.NotNil(t, m2)

		player.Tick(tickTime(0))
		player.Tick(tickTime(500 * time.Millisecond))
		require.True(t, interrupted, "the new motion interrupts the old one")
		require.InDelta(t, 10, o.V[0], 1e-6, "the newer motion drives the property")
	})
}

func tickTime(elapsed time.Duration) time.Time {
	return time.Time{}.Add(elapsed)
}

func testPlayer() *Player {
	p := NewPlayer()
	p.SetLagSmoothing(0, 0)

	return p
}

func linearVars(duration time.Duration) MotionVars {
	v := DefaultMotionVars()

	v.Duration = duration
	v.Overwrite = OverwriteNone
	v.Ease, _ = ParseEase("linear")

	return v
}

func TestClampRepeat(t *testing.T) {
	require.Equal(t, math.MaxInt, ClampRepeat(math.MaxFloat64))
	require.Equal(t, 1_000_001, ClampRepeat(1_000_001.9))
	require.Equal(t, -1, ClampRepeat(math.Inf(1)))
	require.Zero(t, ClampRepeat(math.NaN()))
}

func TestMotionVars_Normalize(t *testing.T) {
	v := linearVars(2e9 * time.Second)

	v.Delay = -v.Duration
	v.RepeatDelay = v.Duration
	v.Repeat = math.MaxInt - 1
	v.TimeScale = math.MaxFloat64

	want := v
	require.True(t, v.Normalize())
	require.Equal(t, want, v)
}

func TestMotion_TotalDuration(t *testing.T) {
	t.Run("LongEndlessYoyo", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		v := linearVars(2 * time.Nanosecond)

		v.Repeat, v.Yoyo = -1, true

		m := playTest(player, &testTarget{}, 10, v)

		defer m.Release()

		const at = (math.MaxInt32 + 1) * 2 * time.Nanosecond

		m.Seek(at)
		require.Zero(t, m.Time())
		m.SetProgress(0.5)
		require.Equal(t, at+time.Nanosecond, m.TotalTime())
	})

	t.Run("LargeFiniteRepeat", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		v := linearVars(time.Nanosecond)

		v.Repeat = math.MaxInt - 2

		m := playTest(player, &testTarget{}, 1, v)

		defer m.Release()

		require.Equal(t, time.Duration(math.MaxInt-1), m.TotalDuration())
	})

	t.Run("EndlessAtClockLimit", func(t *testing.T) {
		player := testPlayer()

		v := linearVars(time.Second)

		v.Repeat = -1
		v.TimeScale = 1e12
		v.Events = EvMotionComplete
		v.On = func(*Motion, int) { t.Error("endless motion completed") }

		m := playTest(player, &testTarget{}, 10, v)

		player.Tick(tickTime(0))

		require.True(t, player.Tick(tickTime(time.Second)))
		require.True(t, m.Active())
	})

	t.Run("RepeatOverflow", func(t *testing.T) {
		player := testPlayer()

		v := linearVars(3 * time.Hour)

		v.Repeat = MaxMotionRepeat

		m := playTest(player, &testTarget{}, 10, v)
		require.Equal(t, time.Duration(math.MaxInt64), m.TotalDuration())
		m.SetTotalProgress(1)
		require.Equal(t, m.TotalDuration(), m.TotalTime())
		require.InDelta(t, 1.0, m.Progress(), 0)
	})

	player := testPlayer()

	o := &testTarget{}
	v := linearVars(500 * time.Millisecond)

	v.Repeat = 1
	v.RepeatDelay = 250 * time.Millisecond

	m := playTest(player, o, 10, v)
	require.NotNil(t, m)
	require.Equal(t, 1250*time.Millisecond, m.TotalDuration())

	steps := []struct {
		now  time.Duration
		want float32
	}{
		{
			0,
			0,
		},
		{250 * time.Millisecond, 5},
		{500 * time.Millisecond, 10},
		{750 * time.Millisecond, 0},
		{time.Second, 5},
		{1250 * time.Millisecond, 10},
	}
	for _, s := range steps {
		player.Tick(tickTime(s.now))
		require.InDelta(t, s.want, o.V[0], 1e-6, "t=%v", s.now)
	}

	// yoyo: every other iteration runs backwards
	player = testPlayer()

	o = &testTarget{}
	v = linearVars(500 * time.Millisecond)
	v.Repeat = 1
	v.Yoyo = true
	m = playTest(player, o, 10, v)
	require.NotNil(t, m)

	player.Tick(tickTime(0))
	player.Tick(tickTime(750 * time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)

	player.Tick(tickTime(875 * time.Millisecond))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	player.Tick(tickTime(time.Second))
	require.InDelta(t, 0, o.V[0], 1e-6)
}

func TestPath_Segment(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := Setter(o.set).At(0, 0).At(0.25, 10).At(1, 0).Options(v).Play(player)
	require.NotNil(t, m)
	player.Tick(tickTime(0))
	player.Tick(tickTime(500 * time.Millisecond))
	require.InDelta(t, 20.0/3.0, o.V[0], 1e-5)

	// per-segment eases
	player = testPlayer()

	o = &testTarget{}
	v = linearVars(time.Second)

	lin, _ := ParseEase("linear")

	m = Setter(o.set).Keyframes(0, 10, 0).Segments(lin, lin).Options(v).Play(player)
	require.NotNil(t, m)

	player.Tick(tickTime(0))
	player.Tick(tickTime(500 * time.Millisecond))
	require.InDelta(t, 10, o.V[0], 1e-6)

	player.Tick(tickTime(750 * time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestMotionFree(t *testing.T) {
	t.Run("CleanupCancelsNextSibling", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		var (
			second  *Motion
			cleaned []int
		)

		for i := range 3 {
			v := DefaultMotionVars()

			v.Cleanup = func() {
				cleaned = append(cleaned, i)
				if i == 0 {
					second.Cancel()
				}
			}

			m := Value(new(int)).To(1).Options(v).Play(p)
			tl.Add(m, "0")

			if i == 1 {
				second = m
			} else {
				m.Release()
			}
		}

		tl.Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))
		require.Equal(t, []int{0, 2}, cleaned)
		second.Release()
		require.Equal(t, []int{0, 2, 1}, cleaned)
	})
}

func TestMotion_Add(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		t.Run("CrossEntireChild/"+strconv.FormatBool(reversed), func(t *testing.T) {
			p := testPlayer()
			p.Tick(tickTime(0))

			v := DefaultMotionVars()

			v.Reversed = true

			outer := p.Timeline(&v)

			defer outer.Release()

			v.Reversed = reversed

			inner := p.Timeline(&v)

			defer inner.Release()

			var calls []int

			for i, pos := range []string{"0", ".05", ".1"} {
				inner.Call(func(*Motion, int) { calls = append(calls, i*50) }, nil, pos)
			}

			outer.Add(inner, ".02")
			outer.Call(func(*Motion, int) {}, nil, ".24")
			p.Tick(tickTime(490 * time.Millisecond))

			if reversed {
				require.Equal(t, []int{0, 50, 100}, calls)
			} else {
				require.Equal(t, []int{100, 50, 0}, calls)
			}
		})
	}

	for _, action := range []string{"Extend", "RestartChild"} {
		t.Run(action+"AfterCompletion", func(t *testing.T) {
			p := testPlayer()
			tl := p.Timeline(nil)

			defer tl.Release()

			x := 0
			a := Value(&x).Duration(100 * time.Millisecond).Ease(Linear)
			child := a.To(10).Play(p)

			defer child.Release()

			tl.Add(child, "0")
			p.Tick(tickTime(0))
			p.Tick(tickTime(100 * time.Millisecond))

			replacement := a.From(100).To(200).Play(p)

			defer replacement.Release()

			replacement.SetProgress(.25)

			if action == "Extend" {
				tl.Call(func(*Motion, int) {}, nil, ".2")
				p.Tick(tickTime(110 * time.Millisecond))
				require.Equal(t, 135, x)
				require.True(t, replacement.Active())
			} else {
				child.Restart()
				require.True(t, p.Tick(tickTime(150*time.Millisecond)))
				require.Equal(t, 5, x)
				require.False(t, replacement.Active())
			}
		})
	}

	t.Run("PastIntervalOnRunningTimeline", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		x := 0
		child := Value(&x).To(10).Play(p)

		defer child.Release()

		tl.Call(func(*Motion, int) {}, nil, "2")
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))

		x = 42

		tl.Add(child, "0")
		p.Tick(tickTime(1100 * time.Millisecond))
		require.Equal(t, 10, x)
	})
}

func TestPlayer_Timeline(t *testing.T) {
	t.Run("ExtendedByFinalCallback", func(t *testing.T) {
		p := testPlayer()

		var completed []time.Duration

		v := DefaultMotionVars()

		v.Events = EvMotionComplete
		v.On = func(m *Motion, _ int) { completed = append(completed, m.TotalTime()) }

		tl := p.Timeline(&v)

		defer tl.Release()

		tl.Call(func(*Motion, int) { tl.Call(func(*Motion, int) {}, nil, "0.02") }, nil, "0.01")
		p.Tick(tickTime(0))
		p.Tick(tickTime(10 * time.Millisecond))
		p.Tick(tickTime(20 * time.Millisecond))
		require.Equal(t, []time.Duration{20 * time.Millisecond}, completed)
	})

	t.Run("YoyoRestartDuringDelayedReclaim", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat, v.Yoyo = 1, true

		tl := p.Timeline(&v)

		defer tl.Release()

		x := 0.0
		child := Value(&x).To(10).Duration(10 * time.Millisecond).Ease(Linear).Play(p)

		defer child.Release()

		tl.Add(child, "0.01")
		p.Tick(tickTime(0))
		p.Tick(tickTime(15 * time.Millisecond))
		p.Tick(tickTime(40 * time.Millisecond))

		v = DefaultMotionVars()
		v.Events = EvMotionInterrupt
		v.On = func(*Motion, int) { tl.Restart() }
		Value(&x).To(20).Options(v).Play(p).Release()
		tl.Seek(15 * time.Millisecond)
		require.Zero(t, tl.TotalTime())
		require.Zero(t, child.TotalTime())
		require.Zero(t, x)

		p.CancelKey(&x)
		require.Equal(t, 20*time.Millisecond, tl.Duration())
	})

	t.Run("RewindUpdatesObserver", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		x, observed := 0, 0
		v := DefaultMotionVars()

		v.Events = EvMotionUpdate
		v.On = func(*Motion, int) { observed = x }

		child := Value(&x).To(10).Options(v).Play(p)
		tl.Add(child, "1")
		child.Release()
		tl.Seek(1250 * time.Millisecond)
		require.Positive(t, observed)
		tl.Seek(0)
		require.Zero(t, observed)
	})

	t.Run("PlacementAfterPriorSeek", func(t *testing.T) {
		p := testPlayer()
		x := 0
		child := Value(&x).To(10).Play(p)

		defer child.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))

		tl := p.Timeline(nil)

		defer tl.Release()

		tl.Call(func(*Motion, int) {}, nil, "3")
		tl.Seek(2 * time.Second)

		replacement := Value(&x).From(100).To(200).Ease(Linear).Play(p)

		defer replacement.Release()

		replacement.SetProgress(0.25)
		tl.Add(child, "1")
		tl.Seek(0)
		require.True(t, replacement.Active())
		require.Equal(t, 125, x)
	})

	t.Run("RewindYoyoCompletion", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		v := linearVars(time.Second)
		x, completions := 0, 0

		v.Repeat, v.Yoyo = 1, true
		v.Events = EvMotionReverseComplete
		v.On = func(*Motion, int) { completions++ }

		child := Value(&x).To(10).Options(v).Play(p)
		tl.Add(child, "1")
		child.Release()
		tl.Seek(3 * time.Second)
		tl.Seek(0)
		require.Equal(t, 1, completions)
	})

	for _, name := range []string{"Value", "Setter", "NestedSetter"} {
		t.Run("ReparentCompletedTween/"+name, func(t *testing.T) {
			p := testPlayer()
			x, completions := 0, 0
			v := DefaultMotionVars()

			v.Events = EvMotionComplete
			v.On = func(*Motion, int) { completions++ }

			a := Value(&x)
			if name != "Value" {
				a = Setter(func(val int) { x = val }).From(0)
			}

			child := a.To(10).Options(v).Play(p)

			defer child.Release()

			if name == "NestedSetter" {
				parent := p.Timeline(nil)
				defer parent.Release()

				parent.Add(child, "0")
			}

			p.Tick(tickTime(0))
			p.Tick(tickTime(time.Second))

			tl := p.Timeline(nil)

			defer tl.Release()

			tl.Add(child, "1")

			x = 42

			p.Tick(tickTime(3 * time.Second))
			require.Equal(t, 2, completions)
			require.Equal(t, 10, x)
		})
	}

	t.Run("DelayedInstantRestart", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		v := DefaultMotionVars()

		var times []time.Duration

		v.Duration, v.Delay = 0, time.Second
		v.Events = EvMotionComplete
		v.On = func(*Motion, int) { times = append(times, tl.Time()) }

		x := 0
		child := Value(&x).To(1).Options(v).Play(p)
		tl.Add(child, "1")
		child.Release()
		tl.Call(func(*Motion, int) {}, nil, "2")

		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))
		tl.Restart()
		require.Equal(t, []time.Duration{time.Second}, times)
		require.Zero(t, x)
		p.Tick(tickTime(2 * time.Second))
		require.Equal(t, []time.Duration{time.Second, time.Second}, times)
		require.Equal(t, 1, x)
	})

	t.Run("JumpAcrossDelayedReplay", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		v := DefaultMotionVars()
		x, completions := 0, 0

		v.Events = EvMotionComplete
		v.On = func(*Motion, int) { completions++ }

		child := Value(&x).To(10).Options(v).Play(p)
		tl.Add(child, "1")
		child.Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(2 * time.Second))
		require.Equal(t, 1, completions)
		tl.Restart()
		p.Tick(tickTime(4 * time.Second))
		require.Equal(t, 2, completions)
	})

	t.Run("RewindActiveDelayedTimeline", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		inner := p.Timeline(nil)

		defer inner.Release()

		x := 0
		child := Value(&x).To(100).Ease(Linear).Play(p)

		defer child.Release()

		inner.Add(child, "0")
		tl.Add(inner, "0.1")
		p.Tick(tickTime(0))
		p.Tick(tickTime(350 * time.Millisecond))
		require.Equal(t, 50, x)
		tl.Restart()
		require.Zero(t, child.TotalTime())
		require.Zero(t, x)
	})

	t.Run("RestartFromChildUpdate", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		calls := 0
		v := linearVars(time.Second)

		v.Events = EvMotionUpdate
		v.On = func(*Motion, int) {
			calls++
			if calls < 5 {
				tl.Restart()
			}
		}

		x := 0
		child := Value(&x).To(10).Options(v).Play(p)
		tl.Add(child, "0")
		child.Release()

		y := 0
		sibling := Value(&y).From(100).To(200).Play(p)
		tl.Add(sibling, "0")
		sibling.Release()

		p.Tick(tickTime(0))
		require.Equal(t, 1, calls)
		require.Equal(t, 100, y)
		p.Tick(tickTime(time.Second / 2))
		require.Equal(t, 2, calls)
		require.Zero(t, x)
	})

	for _, delay := range []time.Duration{0, time.Second} {
		t.Run("RestartDuringReclaim/"+delay.String(), func(t *testing.T) {
			p := testPlayer()
			tl := p.Timeline(nil)

			defer tl.Release()

			x := 0
			child := Value(&x).To(10).Ease(Linear).Play(p)

			defer child.Release()

			tl.Add(child, strconv.Itoa(int(delay.Seconds())))
			p.Tick(tickTime(0))
			p.Tick(tickTime(2 * time.Second))

			v := DefaultMotionVars()

			v.Events = EvMotionInterrupt
			v.On = func(*Motion, int) { tl.Restart() }
			Value(&x).To(20).Options(v).Play(p).Release()

			if delay > 0 {
				tl.Restart()
			}

			tl.Seek(delay + time.Second/4)
			require.Zero(t, tl.TotalTime())
			require.Zero(t, child.TotalTime())
			require.Zero(t, x)
		})
	}

	for _, tc := range []struct {
		name, child, parent string
		delay               time.Duration
		reversed            bool
		initial             int
	}{
		{"DelayedChild", "1", "0", time.Second, false, 0},
		{"ReversedChild", "1", "0", time.Second, true, 10},
		{"DelayedParent", "0", "1", time.Second, false, 0},
		{"Both", "1", "1", 2 * time.Second, false, 0},
	} {
		t.Run("RestartWaitsFor"+tc.name, func(t *testing.T) {
			p := testPlayer()
			tl := p.Timeline(nil)

			defer tl.Release()

			x := 0
			v := DefaultMotionVars()

			v.Reversed = tc.reversed

			child := Value(&x).To(10).Options(v).Play(p)
			inner := p.Timeline(nil)

			defer inner.Release()

			inner.Add(child, tc.child)
			tl.Add(inner, tc.parent)
			child.Release()
			p.Tick(tickTime(0))
			p.Tick(tickTime(3 * time.Second))

			replacement := Value(&x).From(100).To(200).Duration(4 * time.Second).Ease(Linear).Play(p)
			defer replacement.Release()

			replacement.SetProgress(0.25)
			tl.Restart()
			require.True(t, replacement.Active())
			require.Equal(t, 125, x)
			p.Tick(tickTime(3*time.Second + tc.delay - time.Second/4))
			require.True(t, replacement.Active())
			p.Tick(tickTime(3*time.Second + tc.delay))
			require.False(t, replacement.Active())
			require.Equal(t, tc.initial, x)
		})
	}

	for _, delay := range []string{"0", "0.1"} {
		t.Run("RestartFromChildEase/"+delay, func(t *testing.T) {
			p := testPlayer()
			tl := p.Timeline(nil)

			defer tl.Release()

			x := 0
			curve := EaseFunc(func(u float32) float32 {
				if u > 0 {
					tl.Restart()
				}

				return u
			})
			child := Value(&x).To(100).Ease(curve).Play(p)

			defer child.Release()

			tl.Add(child, delay)
			p.Tick(tickTime(0))
			p.Tick(tickTime(time.Second / 4))
			require.Zero(t, tl.TotalTime())
			require.Zero(t, child.TotalTime())
			require.Zero(t, x)
		})
	}

	t.Run("NestedDuration", func(t *testing.T) {
		p := testPlayer()
		outer := p.Timeline(nil)

		defer outer.Release()

		inner := p.Timeline(nil)
		defer inner.Release()

		outer.Add(inner, "0")

		x := 0
		child := Value(&x).To(100).Ease(Linear).Play(p)

		defer child.Release()

		inner.Add(child, "0")
		require.Equal(t, time.Second/2, outer.Duration())
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second / 4))
		require.Equal(t, 50, x)
		child.Cancel()
		require.Zero(t, outer.Duration())
	})

	t.Run("SeekBeforeCompletedChild", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		x := 0
		child := Value(&x).To(10).Play(p)

		defer child.Release()

		tl.Add(child, "1")
		p.Tick(tickTime(0))
		p.Tick(tickTime(2 * time.Second))
		require.Equal(t, 10, x)
		tl.Seek(0)
		require.Zero(t, x)
		require.Zero(t, child.TotalTime())
	})

	t.Run("ReclaimDoesNotSkipSibling", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		x, y := 0, 0
		child := Value(&x).To(10).Play(p)
		tl.Add(child, "0")
		child.Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))

		Value(&x).To(20).Play(p).Release()
		tl.Reverse()
		Value(&y).To(42).Duration(250 * time.Millisecond).Play(p).Release()
		p.Tick(tickTime(1250 * time.Millisecond))
		require.Equal(t, 42, y)
	})

	t.Run("ReverseCrossesDelayedStart", func(t *testing.T) {
		p := testPlayer()
		x := 0
		tl := p.Timeline(nil)

		defer tl.Release()

		child := Value(&x).To(10).Play(p)
		tl.Add(child, "1")
		child.Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(2 * time.Second))
		require.Equal(t, 10, x)
		tl.Reverse()
		p.Tick(tickTime(3 * time.Second))
		require.Zero(t, x)
	})

	t.Run("DelayedReplayWaitsForStart", func(t *testing.T) {
		p := testPlayer()
		x := 0
		child := Value(&x).To(10).Play(p)

		defer child.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))

		tl := p.Timeline(nil)

		defer tl.Release()

		tl.Add(child, "1")

		replacement := Value(&x).From(100).To(200).Duration(2 * time.Second).Ease(Linear).Play(p)

		defer replacement.Release()

		replacement.SetProgress(0.25)
		p.Tick(tickTime(time.Second + time.Millisecond))
		require.Equal(t, 125, x)
		require.True(t, replacement.Active())
		p.Tick(tickTime(2 * time.Second))
		require.False(t, replacement.Active())
		require.Zero(t, x)
	})

	t.Run("ReverseRewritesCachedValue", func(t *testing.T) {
		p := testPlayer()
		x := 0
		tl := p.Timeline(nil)

		defer tl.Release()

		child := Value(&x).To(1).Ease(Linear).Play(p)
		tl.Add(child, "0")
		child.Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second / 2))

		replacement := Value(&x).From(100).To(200).Play(p)
		defer replacement.Release()

		replacement.SetProgress(0.5)
		tl.Reverse()
		p.Tick(tickTime(510 * time.Millisecond))
		require.False(t, replacement.Active())
		require.Equal(t, 1, x)
	})

	t.Run("DirectSeekReclaimsKey", func(t *testing.T) {
		p := testPlayer()
		x := 0.0
		tl := p.Timeline(nil)

		defer tl.Release()

		child := Value(&x).To(10).Play(p)

		defer child.Release()

		tl.Add(child, "0")
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second / 2))

		replacement := Value(&x).To(20).Play(p)

		defer replacement.Release()

		child.Seek(0)
		require.False(t, replacement.Active())
	})

	t.Run("RetainedChildReclaimsKey", func(t *testing.T) {
		p := testPlayer()
		x := 0.0
		tl := p.Timeline(nil)

		defer tl.Release()

		child := Value(&x).To(10).Ease(Linear).Play(p)
		tl.Add(child, "0")
		child.Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second / 2))

		replacement := Value(&x).To(20).Play(p)

		defer replacement.Release()

		require.Equal(t, time.Second/2, tl.Duration())
		tl.Restart()
		require.False(t, replacement.Active())
		p.Tick(tickTime(750 * time.Millisecond))
		require.InDelta(t, 5, x, 0.001)
	})

	t.Run("LongPositions", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		tl := player.Timeline(nil)

		defer tl.Release()

		label := strings.Repeat("a", 80)

		const at = 2e9 * time.Second

		require.Equal(t, at, tl.Label(label, strings.Repeat("0", 80)+"2000000000"))
		require.Equal(t, at+time.Second, tl.Label("after", label+"+=1"))
	})

	t.Run("ScaledChildCompletes", func(t *testing.T) {
		player := testPlayer()

		tl := player.Timeline(nil)
		v := linearVars(time.Second)

		v.TimeScale = 3

		completed := false

		v.Events = EvMotionComplete
		v.On = func(*Motion, int) { completed = true }
		tl.Add(playTest(player, &testTarget{}, 1, v), "")
		tl.Seek(tl.Duration())

		require.True(t, completed)
		require.Equal(t, tl.Duration(), tl.Label("end", ">"))
	})

	t.Run("LongScaledChild", func(t *testing.T) {
		player := testPlayer()

		tl := player.Timeline(nil)
		v := linearVars((1<<53 + 1) * time.Nanosecond)

		v.TimeScale = 2

		child := playTest(player, &testTarget{}, 1, v)
		tl.Add(child, "")
		tl.Seek(tl.Duration())
		require.Equal(t, v.Duration, child.TotalTime())
	})

	t.Run("TimelinePlacement", func(t *testing.T) {
		player := testPlayer()

		tv := DefaultMotionVars()

		tv.Paused = true

		tl := player.Timeline(&tv)
		require.NotNil(t, tl)

		mk := func(d time.Duration) *Motion {
			v := linearVars(d)

			v.Paused = true

			return playTest(player, &testTarget{}, 1, v)
		}
		c1 := mk(time.Second)
		require.Equal(t, time.Duration(0), tl.Add(c1, ""))
		require.Equal(t, time.Second, tl.Duration())

		c2 := mk(2 * time.Second)
		require.Equal(t, 1500*time.Millisecond, tl.Add(c2, "1.5"))
		require.Equal(t, 3500*time.Millisecond, tl.Duration())

		c3 := mk(500 * time.Millisecond)
		require.Equal(t, 1500*time.Millisecond, tl.Add(c3, "<"))

		c4 := mk(500 * time.Millisecond)
		require.Equal(t, 2*time.Second, tl.Add(c4, ">"))

		c5 := mk(500 * time.Millisecond)
		require.Equal(t, 4*time.Second, tl.Add(c5, "+=0.5"))

		c6 := mk(500 * time.Millisecond)
		require.Equal(t, 4*time.Second, tl.Add(c6, "-=0.5"))

		c7 := mk(500 * time.Millisecond)
		require.Equal(t, 2250*time.Millisecond, tl.Add(c7, "50%"))

		require.Equal(t, time.Duration(-1), tl.Add(mk(500*time.Millisecond), "bad label"))
	})

	t.Run("TimelineLabelsAndCall", func(t *testing.T) {
		player := testPlayer()

		tv := DefaultMotionVars()

		tv.Paused = true

		tl := player.Timeline(&tv)
		require.Equal(t, time.Second, tl.Label("mid", "1"))
		require.Equal(t, time.Second, tl.LabelTime("mid"))
		require.Equal(t, time.Duration(-1), tl.LabelTime("none"))

		v := linearVars(500 * time.Millisecond)

		v.Paused = true

		c := playTest(player, &testTarget{}, 1, v)
		require.Equal(t, time.Second, tl.Add(c, "mid"))

		v = linearVars(500 * time.Millisecond)
		v.Paused = true
		c = playTest(player, &testTarget{}, 1, v)
		require.Equal(t, 1500*time.Millisecond, tl.Add(c, "mid+=0.5"))

		// a fresh label is made at the end when the whole position is valid
		before := tl.Duration()

		v = linearVars(500 * time.Millisecond)
		v.Paused = true
		c = playTest(player, &testTarget{}, 1, v)
		require.Equal(t, before, tl.Add(c, "later"))
		require.Equal(t, before, tl.LabelTime("later"))

		// timelines tick their children and fire calls when the playhead crosses them
		player = testPlayer()

		tv = DefaultMotionVars()
		tl = player.Timeline(&tv)
		v = linearVars(time.Second)
		v.Paused = true
		c = playTest(player, &testTarget{V: [4]float32{0}}, 10, v)
		require.Equal(t, time.Duration(0), tl.Add(c, "0"))

		fired := 0

		tl.Call(func(m *Motion, event int) { fired++ }, nil, "0.5")

		player.Tick(tickTime(0))
		player.Tick(tickTime(400 * time.Millisecond))
		require.Zero(t, fired)
		player.Tick(tickTime(600 * time.Millisecond))
		require.Equal(t, 1, fired)
		player.Tick(tickTime(700 * time.Millisecond))
		require.Equal(t, 1, fired)
	})
}

func TestRenderRepeatCalls(t *testing.T) {
	for _, reuse := range []bool{false, true} {
		t.Run("NewDuringRepeat/"+strconv.FormatBool(reuse), func(t *testing.T) {
			p := testPlayer()
			p.SetReducedMotion(true)

			v := DefaultMotionVars()

			v.Repeat = 1

			tl := p.Timeline(&v)

			defer tl.Release()

			tl.Call(func(*Motion, int) {}, nil, ".2")

			x := 0
			a := Value(&x).To(10).Duration(100 * time.Millisecond)

			var m *Motion

			if reuse {
				m = a.Play(p)
			}

			p.Tick(tickTime(0))

			if reuse {
				p.Tick(tickTime(50 * time.Millisecond))
				m.Reverse()
				p.Tick(tickTime(100 * time.Millisecond))
			}

			p.Tick(tickTime(250 * time.Millisecond))

			if reuse {
				m.Play()
			} else {
				m = a.Play(p)
			}

			tl.Add(m, ".1")
			m.Release()
			p.Tick(tickTime(299 * time.Millisecond))
			p.Tick(tickTime(300 * time.Millisecond))
			require.Zero(t, x)
			p.Tick(tickTime(301 * time.Millisecond))
			require.Equal(t, 10, x)
		})
	}

	t.Run("ReducedUpdates", func(t *testing.T) {
		p := testPlayer()
		p.SetReducedMotion(true)

		v := DefaultMotionVars()

		v.Repeat = 1

		tl := p.Timeline(&v)

		defer tl.Release()

		inner := p.Timeline(nil)

		defer inner.Release()

		v = linearVars(100 * time.Millisecond)

		updates := 0

		v.Events = EvMotionUpdate
		v.On = func(m *Motion, _ int) {
			if m.TotalTime() == 0 {
				updates++
			}
		}

		x := 0
		child := Value(&x).To(10).Options(v).Play(p)
		inner.Add(child, "0")
		child.Release()
		tl.Add(inner, "0")
		p.Tick(tickTime(0))
		p.Tick(tickTime(50 * time.Millisecond))

		updates = 0

		p.Tick(tickTime(100 * time.Millisecond))
		require.Equal(t, 2, updates)
		require.Equal(t, 10, x)
	})

	for _, nested := range []bool{false, true} {
		t.Run("ReducedMotion/"+strconv.FormatBool(nested), func(t *testing.T) {
			p := testPlayer()
			p.SetReducedMotion(true)

			v := DefaultMotionVars()

			v.Repeat = 1

			tl := p.Timeline(&v)

			defer tl.Release()

			x := 0
			m := Value(&x).To(10).Duration(100 * time.Millisecond).Play(p)

			if nested {
				inner := p.Timeline(nil)
				defer inner.Release()

				inner.Add(m, "0")
				tl.Add(inner, "0")
			} else {
				tl.Add(m, "0")
			}

			m.Release()
			p.Tick(tickTime(0))
			require.Zero(t, x)

			for _, ms := range []int{50, 100, 101} {
				p.Tick(tickTime(time.Duration(ms) * time.Millisecond))
				require.Equal(t, 10, x)
			}
		})
	}

	t.Run("NestedYoyo", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat, v.Yoyo = 3, true

		outer, inner := p.Timeline(&v), p.Timeline(nil)

		defer outer.Release()
		defer inner.Release()

		v = linearVars(100 * time.Millisecond)
		v.Reversed = true

		n := 0

		v.Events = EvMotionReverseComplete
		v.On = func(*Motion, int) { n++ }

		m := Value(new(int)).To(10).Options(v).Play(p)
		inner.Add(m, "0")
		m.Release()
		outer.Add(inner, "0")
		p.Tick(tickTime(0))
		p.Tick(tickTime(400 * time.Millisecond))
		require.Equal(t, 2, n)
	})
}

func TestRenderPlaced(t *testing.T) {
	for _, mode := range []string{"Stepped", "Skipped", "Yoyo"} {
		t.Run("ReversedTimelineDelay/"+mode, func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Repeat = 1
			v.Yoyo = mode == "Yoyo"

			outer := p.Timeline(&v)

			defer outer.Release()

			v.Repeat, v.Reversed, v.Yoyo = 0, true, false

			inner := p.Timeline(&v)

			defer inner.Release()

			x := 0
			completions := 0

			v = linearVars(100 * time.Millisecond)
			v.Events = EvMotionComplete
			v.On = func(*Motion, int) { completions++ }

			child := Value(&x).To(10).Options(v).Play(p)

			defer child.Release()

			inner.Add(child, "0")

			var calls []int

			for i, pos := range []string{"0", ".05", ".1"} {
				inner.Call(func(*Motion, int) { calls = append(calls, i*50) }, nil, pos)
			}

			outer.Add(inner, ".1")

			if mode == "Stepped" {
				for _, ms := range []int{0, 100, 150, 210} {
					p.Tick(tickTime(time.Duration(ms) * time.Millisecond))
				}

				require.Equal(t, 10, x)
				require.Equal(t, 100*time.Millisecond, child.TotalTime())
				require.Equal(t, []int{100, 50, 0}, calls)
				require.Equal(t, 1, completions)
				p.Tick(tickTime(300 * time.Millisecond))
				require.Equal(t, 2, completions)
				p.Tick(tickTime(350 * time.Millisecond))
			} else {
				p.Tick(tickTime(0))
			}

			p.Tick(tickTime(400 * time.Millisecond))

			want := []int{100, 50, 0, 100, 50, 0}
			if mode == "Yoyo" {
				want = []int{100, 50, 0, 50, 100}
			}

			require.Equal(t, want, calls)
		})
	}

	for _, reduced := range []bool{false, true} {
		t.Run("ReversedYoyoDelay/"+strconv.FormatBool(reduced), func(t *testing.T) {
			p := testPlayer()
			p.SetReducedMotion(reduced)

			v := DefaultMotionVars()

			v.Repeat = 1

			tl := p.Timeline(&v)

			defer tl.Release()

			v.Reversed, v.Yoyo, v.Duration = true, true, 100*time.Millisecond

			x := 0
			m := Value(&x).To(10).Options(v).Play(p)

			defer m.Release()

			tl.Add(m, ".1")
			tl.Call(func(*Motion, int) {}, nil, ".3")
			p.Tick(tickTime(0))
			p.Tick(tickTime(100 * time.Millisecond))
			p.Tick(tickTime(200 * time.Millisecond))
			p.Tick(tickTime(310 * time.Millisecond))

			if reduced {
				require.Equal(t, 10, x)
			} else {
				require.Zero(t, x)
			}

			require.Equal(t, 200*time.Millisecond, m.TotalTime())
		})
	}

	t.Run("HiddenDelayedReverse", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		tl := p.Timeline(&v)

		defer tl.Release()

		v = linearVars(100 * time.Millisecond)
		v.Reversed = true

		target := new(hiddenTarget)
		m := playTest(p, target, 10, v)

		defer m.Release()

		tl.Add(m, ".1")
		tl.Call(func(*Motion, int) {}, nil, ".2")
		p.Tick(tickTime(0))
		p.Tick(tickTime(150 * time.Millisecond))

		target.hidden = true

		p.Tick(tickTime(200 * time.Millisecond))

		target.hidden = false

		p.Tick(tickTime(210 * time.Millisecond))
		require.InDelta(t, 10, target.V[0], 0)
	})
	t.Run("NestedPaused", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		outer, inner := p.Timeline(&v), p.Timeline(nil)

		defer outer.Release()
		defer inner.Release()

		v = linearVars(100 * time.Millisecond)

		events := 0

		v.Events = EvMotionUpdate | EvMotionStart
		v.On = func(*Motion, int) { events++ }

		m := Value(new(int)).To(10).Options(v).Play(p)

		defer m.Release()

		inner.Add(m, "0")
		outer.Add(inner, "0")

		v.Events = EvMotionComplete
		v.On = func(*Motion, int) {}

		sibling := Value(new(int)).To(2).Options(v).Duration(200 * time.Millisecond).Play(p)
		outer.Add(sibling, "0")
		sibling.Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(50 * time.Millisecond))
		m.Pause()

		events = 0

		p.Tick(tickTime(210 * time.Millisecond))
		require.Zero(t, events)
	})

	t.Run("ReversedDelayedStart", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		tl := p.Timeline(&v)

		defer tl.Release()

		v = linearVars(100 * time.Millisecond)
		v.Reversed = true

		starts := 0

		v.Events = EvMotionStart
		v.On = func(*Motion, int) { starts++ }

		m := Value(new(int)).To(10).Options(v).Play(p)

		defer m.Release()

		tl.Add(m, ".1")
		p.Tick(tickTime(0))
		p.Tick(tickTime(100 * time.Millisecond))
		p.Tick(tickTime(200 * time.Millisecond))
		require.Equal(t, 1, starts)
		p.Tick(tickTime(300 * time.Millisecond))
		require.Equal(t, 2, starts)
	})
}

func TestHasObservers(t *testing.T) {
	t.Run("HiddenCompletion", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = -1

		tl := p.Timeline(&v)

		defer tl.Release()

		v = linearVars(time.Nanosecond)

		var samples int

		curve := EaseFunc(func(t float32) float32 {
			samples++

			return t
		})
		m := Setter(func(int) {}).To(10).Options(v).Ease(curve).Play(p)
		tl.Add(m, "0")
		m.Release()

		v.Events = EvMotionComplete
		v.On = func(*Motion, int) { t.Fatal("hidden completion") }

		hidden := playTest(p, &hiddenTarget{hidden: true}, 10, v)
		tl.Add(hidden, "0")
		hidden.Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Microsecond))
		require.LessOrEqual(t, samples, 2)
	})

	t.Run("PausedChild", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		tl := p.Timeline(&v)

		defer tl.Release()

		v = linearVars(100 * time.Millisecond)

		events := 0

		v.Events = EvMotionStart | EvMotionUpdate
		v.On = func(*Motion, int) { events++ }

		m := Value(new(int)).To(10).Options(v).Play(p)

		defer m.Release()

		tl.Add(m, "0")
		tl.Call(func(*Motion, int) {}, nil, ".2")
		p.Tick(tickTime(0))
		p.Tick(tickTime(50 * time.Millisecond))
		m.Pause()

		events = 0

		p.Tick(tickTime(210 * time.Millisecond))
		require.Zero(t, events)
	})

	t.Run("UnobservableEvents", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = -1

		tl := p.Timeline(&v)

		defer tl.Release()

		v = linearVars(time.Nanosecond)
		v.Events = EvMotionInterrupt | EvMotionRepeat | EvMotionReverseComplete
		v.On = func(*Motion, int) {}

		writes := 0
		ease := EaseFunc(func(t float32) float32 {
			writes++

			return t
		})
		m := Value(new(int)).To(10).Options(v).Ease(ease).Play(p)

		defer m.Release()

		tl.Add(m, "0")
		tl.Seek(time.Microsecond)
		require.LessOrEqual(t, writes, 1)
	})

	t.Run("VisibleAfterYoyo", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat, v.Yoyo = 1, true

		outer := p.Timeline(&v)

		defer outer.Release()

		v.Repeat, v.Yoyo, v.Reversed = 0, false, true

		inner := p.Timeline(&v)

		defer inner.Release()

		target := new(hiddenTarget)
		child := playTest(p, target, 10, linearVars(100*time.Millisecond))
		inner.Add(child, "0")
		child.Release()
		outer.Add(inner, "0")
		outer.Call(func(*Motion, int) {}, nil, ".24")
		p.Tick(tickTime(0))
		p.Tick(tickTime(50 * time.Millisecond))

		target.hidden = true

		p.Tick(tickTime(240 * time.Millisecond))

		target.hidden = false

		p.Tick(tickTime(250 * time.Millisecond))
		require.Zero(t, target.V[0])
	})

	t.Run("ResetReversedTween", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Reversed, v.Repeat = true, 1

		outer := p.Timeline(&v)

		defer outer.Release()

		x := 0

		v.Repeat = 0

		child := Value(&x).To(10).Options(v).Duration(100 * time.Millisecond).Ease(Linear).Play(p)
		outer.Add(child, "0")
		child.Release()
		outer.Call(func(*Motion, int) {}, nil, ".24")

		for _, ms := range []int{0, 140, 200, 239, 251} {
			p.Tick(tickTime(time.Duration(ms) * time.Millisecond))
		}

		require.Zero(t, x)
	})

	t.Run("WaitForReverseEntry", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Reversed, v.Repeat = true, 1

		outer := p.Timeline(&v)

		defer outer.Release()

		v.Repeat = 0

		inner := p.Timeline(&v)

		defer inner.Release()

		var calls []int

		for i, pos := range []string{"0", ".05", ".1"} {
			inner.Call(func(*Motion, int) { calls = append(calls, i*50) }, nil, pos)
		}

		outer.Add(inner, ".02")
		outer.Call(func(*Motion, int) {}, nil, ".24")

		for _, ms := range []int{0, 120, 180, 239, 251, 359} {
			p.Tick(tickTime(time.Duration(ms) * time.Millisecond))
		}

		require.Equal(t, []int{0, 50, 100}, calls)
		p.Tick(tickTime(360 * time.Millisecond))
		require.Equal(t, []int{0, 50, 100, 0}, calls)
	})

	for _, scenario := range []string{"Direct", "Nested", "SkipDirect", "SkipNested"} {
		t.Run("ForwardEvents/"+scenario, func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Repeat = 1

			outer := p.Timeline(&v)

			defer outer.Release()

			v = linearVars(100 * time.Millisecond)

			var events []int

			v.Events = EvMotionComplete | EvMotionReverseComplete
			v.On = func(_ *Motion, event int) { events = append(events, event) }

			child := Value(new(int)).To(10).Options(v).Play(p)

			defer child.Release()

			if scenario == "Nested" || scenario == "SkipNested" {
				inner := p.Timeline(nil)
				defer inner.Release()

				inner.Add(child, "0")
				outer.Add(inner, "0")
			} else {
				outer.Add(child, "0")
			}

			p.Tick(tickTime(0))
			p.Tick(tickTime(90 * time.Millisecond))

			if scenario == "Direct" || scenario == "Nested" {
				p.Tick(tickTime(100 * time.Millisecond))
				require.Equal(t, []int{EvMotionComplete}, events)
			}

			p.Tick(tickTime(200 * time.Millisecond))
			require.Equal(t, []int{EvMotionComplete, EvMotionComplete}, events)
		})
	}
}

func TestRewind(t *testing.T) {
	for _, nested := range []bool{false, true} {
		t.Run("ReducedBeforeDelay/"+strconv.FormatBool(nested), func(t *testing.T) {
			p := testPlayer()
			p.SetReducedMotion(true)

			v := DefaultMotionVars()

			v.Repeat = 1

			tl := p.Timeline(&v)

			defer tl.Release()

			x := 0
			m := Value(&x).To(10).Duration(100 * time.Millisecond).Play(p)

			if nested {
				inner := p.Timeline(nil)
				defer inner.Release()

				inner.Add(m, "0")
				tl.Add(inner, ".1")
			} else {
				tl.Add(m, ".1")
			}

			m.Release()

			tl.Seek(150 * time.Millisecond)
			require.Equal(t, 10, x)
			tl.Seek(250 * time.Millisecond)
			require.Zero(t, x)
			tl.Seek(0)
			require.Zero(t, x)
		})
	}

	t.Run("ReverseWrapRebasesIteration", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Reversed, v.Repeat = true, 1

		outer := p.Timeline(&v)

		defer outer.Release()

		repeats := 0

		v.Reversed = false
		v.Events = EvMotionRepeat
		v.On = func(*Motion, int) { repeats++ }

		inner := p.Timeline(&v)

		defer inner.Release()

		child := Value(new(int)).To(1).Duration(50 * time.Millisecond).Play(p)
		inner.Add(child, "0")
		child.Release()
		outer.Add(inner, "0")
		outer.Call(func(*Motion, int) {}, nil, ".1")
		p.Tick(tickTime(0))
		p.Tick(tickTime(99 * time.Millisecond))

		repeats = 0

		p.Tick(tickTime(101 * time.Millisecond))
		require.Zero(t, repeats)
	})

	for _, reverse := range []bool{false, true} {
		t.Run("ReverseEntry/"+strconv.FormatBool(reverse), func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Reversed, v.Repeat = true, 1

			outer := p.Timeline(&v)

			defer outer.Release()

			v.Reversed, v.Repeat = reverse, 0

			var events []int

			v.Events = EvMotionStart | EvMotionComplete | EvMotionReverseComplete
			v.On = func(_ *Motion, event int) { events = append(events, event) }

			inner := p.Timeline(&v)

			defer inner.Release()

			x := 0
			tween := Value(&x).To(10).Duration(100 * time.Millisecond).Ease(Linear).Play(p)
			inner.Add(tween, "0")
			tween.Release()
			outer.Add(inner, ".02")
			outer.Call(func(*Motion, int) {
				if reverse {
					require.Equal(t, inner.Time(), inner.TotalTime())
				}
			}, nil, ".24")
			p.Tick(tickTime(0))

			if reverse {
				p.Tick(tickTime(180 * time.Millisecond))
				p.Tick(tickTime(239 * time.Millisecond))

				events = nil

				p.Tick(tickTime(251 * time.Millisecond))
				require.Zero(t, x)
				require.NotContains(t, events, EvMotionReverseComplete)
			} else {
				require.Equal(t, []int{EvMotionStart, EvMotionComplete}, events)
			}
		})
	}

	for _, action := range []string{"Hide", "Pause"} {
		t.Run("Rewind/"+action, func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Repeat = 1

			outer := p.Timeline(&v)

			defer outer.Release()

			target := new(hiddenTarget)

			v.Repeat = 0
			v.Events = EvMotionUpdate
			v.On = func(m *Motion, _ int) {
				if action == "Pause" && m.Time() == 0 {
					m.Pause()
				}
			}

			inner := p.Timeline(&v)

			defer inner.Release()

			tween := playTest(p, target, 10, linearVars(100*time.Millisecond))
			inner.Add(tween, "0")
			tween.Release()

			calls := 0

			inner.Call(func(*Motion, int) { calls++ }, nil, "0")
			outer.Add(inner, ".02")
			outer.Call(func(*Motion, int) { target.hidden = action == "Hide" }, nil, ".24")
			p.Tick(tickTime(0))
			p.Tick(tickTime(300 * time.Millisecond))

			if action == "Hide" {
				require.InDelta(t, 10, target.V[0], 0)
			} else {
				require.True(t, inner.Paused())
				require.Zero(t, inner.Time())
				p.Tick(tickTime(310 * time.Millisecond))
				require.Equal(t, 1, calls)
				inner.Resume()
				p.Tick(tickTime(320 * time.Millisecond))
				require.Equal(t, 2, calls)
			}
		})
	}
}

func TestRenderObserved(t *testing.T) {
	t.Run("SeekAfterReverse", func(t *testing.T) {
		p := testPlayer()
		p.Tick(tickTime(0))

		v := linearVars(100 * time.Millisecond)

		v.Reversed, v.Repeat = true, 1

		repeats := 0

		v.Events = EvMotionRepeat
		v.On = func(*Motion, int) { repeats++ }

		m := Value(new(int)).To(1).Options(v).Play(p)

		defer m.Release()

		p.Tick(tickTime(220 * time.Millisecond))
		require.Equal(t, 1, repeats)
		m.Seek(10 * time.Millisecond)
		require.Equal(t, 1, repeats)
	})

	t.Run("HiddenAtEntry", func(t *testing.T) {
		p := testPlayer()
		outer, inner := p.Timeline(nil), p.Timeline(nil)

		defer outer.Release()
		defer inner.Release()

		v := linearVars(time.Second)
		updates := 0

		v.Events = EvMotionUpdate
		v.On = func(*Motion, int) { updates++ }

		child := playTest(p, &hiddenTarget{hidden: true}, 10, v)
		inner.Add(child, "0")
		child.Release()
		inner.Call(func(*Motion, int) {}, nil, ".1")
		outer.Add(inner, ".02")
		p.Tick(tickTime(0))
		p.Tick(tickTime(20 * time.Millisecond))
		require.Zero(t, updates)
	})

	for _, tc := range []struct {
		at    time.Duration
		start string
		value int
		calls []int
	}{
		{240 * time.Millisecond, "0", 0, []int{0, 50, 100, 0}},
		{250 * time.Millisecond, ".02", 0, []int{0, 50, 100}},
		{251 * time.Millisecond, ".02", 0, nil},
		{260 * time.Millisecond, ".02", 0, []int{0, 50, 100, 0}},
		{360 * time.Millisecond, ".02", 10, []int{0, 50, 100, 0, 50, 100}},
		{480 * time.Millisecond, ".02", 10, []int{0, 50, 100, 0, 50, 100}},
	} {
		t.Run("NestedRestart/"+tc.at.String(), func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Repeat = 1

			reversed := 0
			outer := p.Timeline(&v)
			inner := p.Timeline(&MotionVars{Events: EvMotionReverseComplete, On: func(*Motion, int) { reversed++ }})

			defer outer.Release()
			defer inner.Release()

			x := 0

			var calls []int

			for i, pos := range []string{"0", ".05", ".1"} {
				if tc.calls == nil {
					break
				}

				inner.Call(func(*Motion, int) {
					if i == 0 {
						require.Zero(t, x)
					}

					calls = append(calls, i*50)
				}, nil, pos)
			}

			opts := linearVars(100 * time.Millisecond)

			opts.Events = EvMotionReverseComplete
			opts.On = func(*Motion, int) { reversed++ }

			tween := Value(&x).To(10).Options(opts).Play(p)
			inner.Add(tween, "0")
			tween.Release()
			outer.Add(inner, tc.start)
			outer.Call(func(*Motion, int) {}, nil, ".24")
			p.Tick(tickTime(0))
			p.Tick(tickTime(tc.at))

			require.Zero(t, reversed)
			require.Equal(t, tc.value, x)
			require.Equal(t, tc.calls, calls)
		})
	}

	t.Run("ReverseStartAddsCalls", func(t *testing.T) {
		p := testPlayer()
		p.Tick(tickTime(0))

		v := DefaultMotionVars()

		v.Reversed, v.Repeat = true, 1

		var calls []int

		v.Events = EvMotionStart
		v.On = func(tl *Motion, _ int) {
			tl.Call(func(*Motion, int) { calls = append(calls, 20) }, nil, ".02")
			tl.Call(func(*Motion, int) { calls = append(calls, 95) }, nil, ".095")
		}

		tl := p.Timeline(&v)

		defer tl.Release()

		tl.Call(func(*Motion, int) {}, nil, ".1")
		p.Tick(tickTime(10 * time.Millisecond))
		require.Equal(t, []int{95}, calls)
	})

	for _, kind := range []string{"Timeline", "Tween"} {
		t.Run("ReverseRepeatEvent/"+kind, func(t *testing.T) {
			p := testPlayer()
			p.Tick(tickTime(0))

			v := DefaultMotionVars()

			v.Repeat, v.Reversed = 1, true

			repeats := 0

			v.Events = EvMotionRepeat
			v.On = func(*Motion, int) { repeats++ }

			v.Duration = 100 * time.Millisecond

			var m *Motion

			if kind == "Timeline" {
				m = p.Timeline(&v)
				m.Call(func(*Motion, int) {}, nil, ".1")
			} else {
				m = Value(new(int)).To(1).Options(v).Play(p)
			}

			defer m.Release()

			p.Tick(tickTime(time.Millisecond))
			require.Zero(t, repeats)
			p.Tick(tickTime(101 * time.Millisecond))
			require.Equal(t, 1, repeats)
		})
	}

	t.Run("ExtensionCompletesLast", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		var events []int

		v.Events = EvMotionUpdate | EvMotionComplete
		v.On = func(_ *Motion, event int) { events = append(events, event) }

		tl := p.Timeline(&v)

		defer tl.Release()

		tl.Call(func(*Motion, int) {
			if tl.Duration() == 100*time.Millisecond {
				tl.Call(func(*Motion, int) {}, nil, ".2")
			}
		}, nil, ".1")
		p.Tick(tickTime(0))

		events = nil

		p.Tick(tickTime(480 * time.Millisecond))
		require.Equal(t, []int{EvMotionUpdate, EvMotionComplete}, events)
	})
}

func TestMotion_Call(t *testing.T) {
	t.Run("ChainedExtension", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		tl := p.Timeline(&v)

		defer tl.Release()

		var first, second int

		tl.Call(func(*Motion, int) {
			first++
			if first == 1 {
				tl.Call(func(*Motion, int) {
					second++
					if second == 2 {
						tl.Call(func(*Motion, int) {}, nil, ".3")
					}
				}, nil, ".2")
			}
		}, nil, ".1")
		p.Tick(tickTime(0))
		p.Tick(tickTime(480 * time.Millisecond))
		require.Equal(t, 480*time.Millisecond, tl.TotalTime())
	})

	for _, step := range []time.Duration{110 * time.Millisecond, 410 * time.Millisecond} {
		t.Run("ExtendAtRepeatBoundary/"+step.String(), func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Repeat = 1

			tl := p.Timeline(&v)
			defer tl.Release()

			var calls []int

			tl.Call(func(*Motion, int) { calls = append(calls, 0) }, nil, "0")
			tl.Call(func(*Motion, int) {
				calls = append(calls, 100)

				if len(calls) == 2 {
					tl.Call(func(*Motion, int) { calls = append(calls, 200) }, nil, ".2")
				}
			}, nil, ".1")
			p.Tick(tickTime(0))
			p.Tick(tickTime(60 * time.Millisecond))
			p.Tick(tickTime(step))

			if step > 400*time.Millisecond {
				require.Equal(t, []int{0, 100, 200, 0, 100, 200}, calls)

				return
			}

			require.Equal(t, 110*time.Millisecond, tl.Time())

			p.Tick(tickTime(120 * time.Millisecond))
			require.Equal(t, []int{0, 100}, calls)
			p.Tick(tickTime(200 * time.Millisecond))
			require.Equal(t, []int{0, 100, 200, 0}, calls)
		})
	}

	t.Run("BeforeSlowStart", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		inner := p.Timeline(nil)

		defer inner.Release()

		inner.SetTimeScale(1e-6)

		calls := 0

		inner.Call(func(*Motion, int) { calls++ }, nil, "0")
		inner.Call(func(*Motion, int) {}, nil, "1")
		tl.Add(inner, "1")
		tl.Seek(2 * time.Second)
		tl.Seek(time.Second - 400*time.Microsecond)
		tl.Seek(2 * time.Second)
		require.Equal(t, 3, calls)
	})

	t.Run("RecrossNestedZero", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		middle := p.Timeline(nil)
		defer middle.Release()

		inner := p.Timeline(nil)
		inner.SetTimeScale(0.25)

		defer inner.Release()

		calls := 0

		inner.Call(func(*Motion, int) { calls++ }, nil, "0")
		inner.Call(func(*Motion, int) {}, nil, "1")
		middle.Add(inner, "0")
		tl.Add(middle, "1")
		tl.Seek(1500 * time.Millisecond)
		tl.Seek(500 * time.Millisecond)
		tl.Seek(1500 * time.Millisecond)
		require.Equal(t, 3, calls)
	})

	for _, start := range []time.Duration{100 * time.Millisecond, 101 * time.Millisecond} {
		t.Run("ReentrantDelayed/"+start.String(), func(t *testing.T) {
			p := testPlayer()
			outer := p.Timeline(nil)

			defer outer.Release()

			inner := p.Timeline(nil)

			defer inner.Release()

			calls := 0

			inner.Call(func(*Motion, int) {
				calls++
				if calls == 1 {
					outer.Restart()
				}
			}, nil, "0")
			inner.Call(func(*Motion, int) {}, nil, "1")
			outer.Add(inner, "0.1")
			p.Tick(tickTime(0))
			p.Tick(tickTime(start))
			p.Tick(tickTime(start + 50*time.Millisecond))
			require.Equal(t, 1, calls)
			p.Tick(tickTime(start + 100*time.Millisecond))
			require.Equal(t, 2, calls)
		})
	}

	t.Run("RestartFromZeroCall", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		calls := 0

		tl.Call(func(*Motion, int) {
			calls++

			tl.Restart()
		}, nil, "0")
		tl.Call(func(*Motion, int) {}, nil, "1")
		tl.Seek(0)
		tl.Seek(time.Millisecond)
		require.Equal(t, 1, calls)
	})

	t.Run("RestartAcrossDelayedZero", func(t *testing.T) {
		p := testPlayer()
		outer := p.Timeline(nil)

		defer outer.Release()

		inner := p.Timeline(nil)
		defer inner.Release()

		calls := 0

		inner.Call(func(*Motion, int) { calls++ }, nil, "0")
		inner.Call(func(*Motion, int) {}, nil, "1")
		outer.Add(inner, "1")
		p.Tick(tickTime(0))
		p.Tick(tickTime(2 * time.Second))
		require.Equal(t, 1, calls)
		outer.Restart()
		p.Tick(tickTime(3010 * time.Millisecond))
		require.Equal(t, 2, calls)

		outer.Restart()
		require.Equal(t, 2, calls)
		p.Tick(tickTime(4010 * time.Millisecond))
		require.Equal(t, 3, calls)
	})

	t.Run("ReentrantFirstFrame", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		calls := 0

		tl.Call(func(*Motion, int) { calls++ }, nil, "0")
		tl.Call(func(*Motion, int) { tl.Seek(time.Second / 2) }, nil, "0")
		tl.Call(func(*Motion, int) {}, nil, "1")
		p.Tick(tickTime(0))
		require.Equal(t, 1, calls)
	})

	t.Run("ChildSeeksAcrossCall", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		v := linearVars(time.Second)

		v.Events = EvMotionUpdate
		v.On = func(m *Motion, _ int) {
			if m.Time() == time.Second/4 {
				tl.Seek(time.Second / 2)
			}
		}

		x, calls := 0, 0
		child := Value(&x).To(10).Options(v).Play(p)
		tl.Add(child, "0")
		child.Release()
		tl.Call(func(*Motion, int) { calls++ }, nil, "0.1")
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second / 4))
		require.Equal(t, 1, calls)
	})
}

func TestStaggerOffsets(t *testing.T) {
	cases := []struct {
		name string
		s    Stagger
		want []time.Duration
	}{
		{
			"start",
			Stagger{Each: 100 * time.Millisecond},
			[]time.Duration{0, 100 * time.Millisecond, 200 * time.Millisecond},
		},
		{
			"end",
			Stagger{Each: 100 * time.Millisecond, From: "end"},
			[]time.Duration{200 * time.Millisecond, 100 * time.Millisecond, 0},
		},
		{
			"center",
			Stagger{Each: 100 * time.Millisecond, From: "center"},
			[]time.Duration{100 * time.Millisecond, 0, 100 * time.Millisecond},
		},
		{
			"index",
			Stagger{Each: 100 * time.Millisecond, From: "index", FromIndex: 1},
			[]time.Duration{100 * time.Millisecond, 0, 100 * time.Millisecond},
		},
		{
			"amount",
			Stagger{Each: 100 * time.Millisecond, Amount: time.Second},
			[]time.Duration{0, 500 * time.Millisecond, time.Second},
		},
		{
			"grid",
			Stagger{Each: 100 * time.Millisecond, GridRows: 2, GridCols: 2},
			[]time.Duration{0, 100 * time.Millisecond, 100 * time.Millisecond},
		},
		{
			"grid x",
			Stagger{Each: 100 * time.Millisecond, GridRows: 2, GridCols: 2, Axis: "x"},
			[]time.Duration{0, 100 * time.Millisecond, 0},
		},
		{
			"grid y",
			Stagger{Each: 100 * time.Millisecond, GridRows: 2, GridCols: 2, Axis: "y"},
			[]time.Duration{0, 0, 100 * time.Millisecond},
		},
		{"edges", Stagger{Each: 100 * time.Millisecond, From: "edges"}, []time.Duration{0, 100 * time.Millisecond, 0}},
		{
			"ease",
			Stagger{Each: time.Second, Ease: Ease{Kind: EaseKindPower, Mode: EaseIn, P: [4]float32{2}}},
			[]time.Duration{0, 500 * time.Millisecond, 2 * time.Second},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := StaggerOffsets(&c.s, 3)
			require.Len(t, got, len(c.want))

			for i := range c.want {
				require.Equal(t, c.want[i], got[i], "i=%d", i)
			}
		})
	}

	got := StaggerOffsets(&Stagger{Each: 100 * time.Millisecond, From: "random"}, 5)
	again := StaggerOffsets(&Stagger{Each: 100 * time.Millisecond, From: "random"}, 5)
	require.Equal(t, got, again, "random stagger is deterministic")

	for _, f := range got {
		require.GreaterOrEqual(t, f, time.Duration(0))
		require.LessOrEqual(t, f, 400*time.Millisecond)
	}

	require.Nil(t, StaggerOffsets(nil, 3))
	require.Nil(t, StaggerOffsets(&Stagger{}, 0))
}

func TestMotion_Duration(t *testing.T) {
	t.Run("RebaseWithoutCalls", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		outer := p.Timeline(&v)

		defer outer.Release()

		repeats := 0

		v.Events = EvMotionRepeat
		v.On = func(*Motion, int) { repeats++ }

		inner := p.Timeline(&v)

		defer inner.Release()

		child := Value(new(int)).To(1).Duration(50 * time.Millisecond).Play(p)
		inner.Add(child, "0")
		child.Release()
		outer.Add(inner, "0")
		p.Tick(tickTime(0))
		p.Tick(tickTime(120 * time.Millisecond))

		repeats = 0

		outer.Call(func(*Motion, int) {}, nil, ".2")
		require.Equal(t, 100*time.Millisecond, inner.TotalTime())
		p.Tick(tickTime(121 * time.Millisecond))
		require.Zero(t, repeats)
	})

	t.Run("RebaseBeforeNestedStart", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = -1

		outer, inner := p.Timeline(&v), p.Timeline(nil)

		defer outer.Release()
		defer inner.Release()

		x := 0
		tween := Value(&x).To(1).Duration(100 * time.Millisecond).Play(p)
		inner.Add(tween, "0")
		tween.Release()
		inner.Call(func(*Motion, int) {}, nil, ".05")
		outer.Add(inner, ".1")

		long := Value(new(int)).To(1).Duration(time.Second).Play(p)

		defer long.Release()

		outer.Add(long, "0")
		p.Tick(tickTime(0))
		p.Tick(tickTime(410 * time.Millisecond))
		require.Equal(t, 1, x)
		long.Cancel()
		p.Tick(tickTime(411 * time.Millisecond))
		require.Zero(t, x)
	})

	t.Run("ShortenNestedEndless", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = -1

		outer, inner := p.Timeline(&v), p.Timeline(nil)

		defer outer.Release()
		defer inner.Release()

		calls := 0

		inner.Call(func(*Motion, int) { calls++ }, nil, ".05")
		inner.Call(func(*Motion, int) {}, nil, ".1")
		outer.Add(inner, "0")

		child := Value(new(int)).To(1).Duration(time.Second).Play(p)
		defer child.Release()

		outer.Add(child, "0")
		p.Tick(tickTime(0))
		p.Tick(tickTime(410 * time.Millisecond))
		require.Equal(t, 1, calls)
		child.Cancel()
		p.Tick(tickTime(411 * time.Millisecond))
		require.Equal(t, 1, calls)
		p.Tick(tickTime(450 * time.Millisecond))
		require.Equal(t, 2, calls)
	})

	t.Run("ShortenForwardEndless", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = -1

		tl := p.Timeline(&v)
		defer tl.Release()

		calls := 0

		tl.Call(func(*Motion, int) { calls++ }, nil, ".001")

		child := Value(new(int)).To(1).Duration(time.Second).Play(p)
		defer child.Release()

		tl.Add(child, "0")
		p.Tick(tickTime(0))
		p.Tick(tickTime(500 * time.Millisecond))
		require.Equal(t, 1, calls)
		child.Cancel()
		p.Tick(tickTime(501 * time.Millisecond))
		require.Equal(t, 2, calls)
	})

	for _, cancel := range []bool{false, true} {
		t.Run("ReverseOpen/Cancel="+strconv.FormatBool(cancel), func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Reversed = true

			tl := p.Timeline(&v)
			defer tl.Release()

			x := 0.0
			child := Value(&x).From(0).To(1).Duration(100 * time.Millisecond).Ease(Linear).Repeat(-1).Play(p)

			defer child.Release()

			tl.Add(child, "0")
			p.Tick(tickTime(0))
			require.Equal(t, 100*time.Millisecond, tl.Time())
			require.InDelta(t, 1, x, 1e-6)
			p.Tick(tickTime(time.Millisecond))
			require.InDelta(t, 0.99, x, 1e-6)
			p.Tick(tickTime(50 * time.Millisecond))
			require.InDelta(t, 0.5, x, 1e-6)

			if cancel {
				child.Cancel()
				require.Zero(t, tl.Duration())
				require.Zero(t, tl.TotalDuration())
				require.False(t, p.Tick(tickTime(51*time.Millisecond)))

				return
			}

			p.Tick(tickTime(125 * time.Millisecond))
			require.Equal(t, 75*time.Millisecond, tl.Time())
			require.InDelta(t, 0.75, x, 1e-6)
			p.Tick(tickTime(250 * time.Millisecond))
			require.InDelta(t, 0.5, x, 1e-6)
			tl.Play()
			p.Tick(tickTime(500 * time.Millisecond))
			require.Zero(t, child.Time())
		})
	}

	t.Run("ShortenReversedEndless", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat, v.Reversed = -1, true

		tl := p.Timeline(&v)
		defer tl.Release()

		calls := 0

		tl.Call(func(*Motion, int) { calls++ }, nil, ".01")
		tl.Call(func(*Motion, int) {}, nil, ".1")

		child := Value(new(int)).To(1).Duration(time.Second).Play(p)
		defer child.Release()

		tl.Add(child, "0")
		p.Tick(tickTime(0))
		p.Tick(tickTime(50 * time.Millisecond))
		child.Cancel()
		p.Tick(tickTime(51 * time.Millisecond))
		require.Zero(t, calls)
		p.Tick(tickTime(90 * time.Millisecond))
		require.Equal(t, 1, calls)
	})

	for _, action := range []string{"Play", "Reverse", "SetProgress"} {
		t.Run("ReversedEndless/"+action, func(t *testing.T) {
			p := testPlayer()
			v := linearVars(time.Second)

			v.Repeat, v.Reversed = -1, true

			x := 0.0
			m := Value(&x).From(0).To(1).Options(v).Play(p)

			defer m.Release()

			p.Tick(tickTime(0))

			if action == "SetProgress" {
				m.SetProgress(1)
				require.InDelta(t, 1, x, 1e-6)

				return
			}

			p.Tick(tickTime(250 * time.Millisecond))

			if action == "Reverse" {
				m.Reverse()
			} else {
				m.Play()
			}

			p.Tick(tickTime(3 * time.Second))
			require.InDelta(t, 0.5, x, 1e-6)
			p.Tick(tickTime(3250 * time.Millisecond))
			require.InDelta(t, 0.75, x, 1e-6)
		})
	}

	t.Run("ReversedEndlessRoot", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat, v.Reversed = -1, true

		tl := p.Timeline(&v)

		defer tl.Release()

		tl.Call(func(*Motion, int) {}, nil, "1")
		require.True(t, p.Tick(tickTime(0)))
		require.Equal(t, time.Second, tl.Time())
		runWithTimeout(t, func() { tl.SetProgress(0.5) })
		require.Equal(t, 500*time.Millisecond, tl.Time())
		require.True(t, p.Tick(tickTime(750*time.Millisecond)))
		require.Equal(t, 750*time.Millisecond, tl.Time())
	})

	t.Run("ScaleEndlessDuringPlayback", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		child := Value(new(int)).To(1).Duration(time.Second).Repeat(-1).Play(p)

		defer child.Release()

		tl.Add(child, "0")
		tl.Seek(time.Second / 2)
		child.SetTimeScale(2)
		require.Equal(t, 750*time.Millisecond, tl.Label("next", ">"))
	})

	t.Run("ReverseEndlessDuringPlayback", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		child := Value(new(int)).To(1).Duration(time.Second).Repeat(-1).Play(p)

		defer child.Release()

		tl.Add(child, "0")
		tl.Seek(time.Second / 2)
		child.Reverse()
		require.Equal(t, time.Second, tl.Duration())
		require.Equal(t, time.Second, tl.Label("next", ""))
		require.Equal(t, time.Second, tl.TotalDuration())
		p.Tick(tickTime(0))
		require.False(t, p.Tick(tickTime(time.Second/2)))
		require.False(t, child.Active())
	})

	t.Run("ReversedEndlessChild", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		v := linearVars(time.Second)

		v.Repeat, v.Reversed = -1, true

		x := -1.0
		child := Value(&x).From(0).To(1).Options(v).Play(p)

		defer child.Release()

		tl.Add(child, "0")
		require.Equal(t, time.Second, tl.Duration())
		p.Tick(tickTime(0))
		require.InDelta(t, 1.0, x, 1e-6)
		p.Tick(tickTime(250 * time.Millisecond))
		require.InDelta(t, 0.75, x, 1e-6)
		p.Tick(tickTime(1250 * time.Millisecond))
		require.InDelta(t, 0.75, x, 1e-6)
		require.True(t, tl.Active())
	})

	t.Run("ReverseChildAtMidpoint", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		child := Value(new(int)).To(1).Duration(100 * time.Millisecond).Play(p)

		defer child.Release()

		tl.Add(child, "0")
		tl.Seek(50 * time.Millisecond)
		child.Reverse()
		require.Equal(t, 100*time.Millisecond, tl.Duration())
	})

	t.Run("ReanchoredChild", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		add := func(d time.Duration) *Motion {
			m := Value(new(int)).To(1).Duration(d).Play(p)
			tl.Add(m, "0")

			return m
		}
		first := add(100 * time.Millisecond)

		defer first.Release()

		second := add(10 * time.Millisecond)

		defer second.Release()

		add(100 * time.Millisecond).Release()
		tl.Seek(50 * time.Millisecond)
		first.Seek(0)
		second.Cancel()
		require.Equal(t, 150*time.Millisecond, tl.Duration())
	})

	player := testPlayer()

	o := &testTarget{}
	v := linearVars(0)

	v.Kind = MotionSpringKind
	v.Spring = DefaultSpring()
	v.Overwrite = OverwriteNone

	m := playTest(player, o, 10, v)
	require.NotNil(t, m)
	require.Equal(t, v.Spring.Settle(0, 10), m.Duration())

	at := m.Duration()

	player.Tick(tickTime(0))
	player.Tick(tickTime(at / 2))
	require.Greater(t, o.V[0], float32(0))
	player.Tick(tickTime(at))
	require.InDelta(t, 10, o.V[0], 0.5)
	require.False(t, player.Active())
}

func runWithTimeout(t *testing.T, f func()) {
	t.Helper()

	done := make(chan struct{})

	go func() {
		f()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Tick deadlocked on reentry")
	}
}

type reentrantTarget struct {
	testTarget
	player *Player
}

func (o *reentrantTarget) set(v float32) {
	o.testTarget.set(v)
	o.player.Tick(tickTime(500 * time.Millisecond))
}

func TestMotion_Progress(t *testing.T) {
	t.Run("ReversedEndlessTotalProgress", func(t *testing.T) {
		p := testPlayer()
		v := linearVars(time.Second)

		v.Repeat, v.Reversed = -1, true

		x := 0.0
		m := Value(&x).From(0).To(1).Options(v).Play(p)

		defer m.Release()

		p.Tick(tickTime(0))
		m.SetTotalProgress(0.5)
		require.InDelta(t, 0.5, x, 1e-6)
		require.True(t, p.Tick(tickTime(750*time.Millisecond)))
		require.InDelta(t, 0.75, x, 1e-6)
	})

	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := playTest(player, o, 10, v)
	require.NotNil(t, m)

	require.True(t, player.Tick(tickTime(0)), "the first tick only sets the clock")
	require.InDelta(t, 0, o.V[0], 1e-6)
	require.True(t, player.Tick(tickTime(250*time.Millisecond)))

	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.InDelta(t, 0.25, m.Progress(), 1e-6)
	require.True(t, player.Tick(tickTime(500*time.Millisecond)))
	require.InDelta(t, 5, o.V[0], 1e-6)

	require.False(t, player.Tick(tickTime(time.Second)))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.False(t, player.Active())
	require.False(t, m.Active())
}

func TestMotion_Reverse(t *testing.T) {
	recordCalls := func(tl *Motion, calls *[]int) {
		for i, pos := range []string{"0", ".05", ".1"} {
			tl.Call(func(*Motion, int) { *calls = append(*calls, i*50) }, nil, pos)
		}
	}

	t.Run("DelayedEntry", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Reversed, v.Delay = true, time.Second

		tl := p.Timeline(&v)

		defer tl.Release()

		calls := 0

		tl.Call(func(*Motion, int) { calls++ }, nil, ".1")
		p.Tick(tickTime(0))
		require.Zero(t, calls)
		p.Tick(tickTime(time.Second))
		require.Equal(t, 1, calls)
	})

	t.Run("FirstTickAfterEnd", func(t *testing.T) {
		p := testPlayer()
		p.Tick(tickTime(0))

		v := DefaultMotionVars()

		v.Reversed, v.Repeat = true, 1

		tl := p.Timeline(&v)

		defer tl.Release()

		var calls []int

		recordCalls(tl, &calls)
		p.Tick(tickTime(201 * time.Millisecond))
		require.Equal(t, []int{100, 50, 0, 100, 50, 0}, calls)
	})

	for _, scenario := range []string{"DoubleReverse", "LateFirstTick"} {
		t.Run(scenario, func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Reversed = true

			if scenario == "LateFirstTick" {
				p.Tick(tickTime(0))

				v.Repeat = 1
			}

			tl := p.Timeline(&v)

			defer tl.Release()

			var calls []int

			recordCalls(tl, &calls)

			if scenario == "DoubleReverse" {
				outer := p.Timeline(&v)
				defer outer.Release()

				outer.Add(tl, "0")
				outer.Call(func(*Motion, int) {}, nil, ".25")
				p.Tick(tickTime(0))
				require.Empty(t, calls)
				p.Tick(tickTime(150 * time.Millisecond))
				require.Equal(t, []int{0}, calls)
			} else {
				p.Tick(tickTime(125 * time.Millisecond))
				require.Equal(t, []int{100, 50, 0, 100}, calls)
			}
		})
	}

	t.Run("InitiallyReversedFinite", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Reversed, v.Repeat = true, 1

		tl := p.Timeline(&v)

		defer tl.Release()

		var calls []int

		recordCalls(tl, &calls)
		require.True(t, p.Tick(tickTime(0)))
		require.Equal(t, 200*time.Millisecond, tl.TotalTime())
		require.Equal(t, []int{100}, calls)
		p.Tick(tickTime(50 * time.Millisecond))
		require.Equal(t, 50*time.Millisecond, tl.Time())
		require.Equal(t, []int{100, 50}, calls)
	})

	t.Run("PopulateAfterNesting", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Reversed = true

		tl, inner := p.Timeline(&v), p.Timeline(nil)

		defer tl.Release()
		defer inner.Release()

		tl.Add(inner, "0")

		child := Value(new(int)).To(1).Duration(100 * time.Millisecond).Play(p)
		inner.Add(child, "0")
		child.Release()
		require.True(t, p.Tick(tickTime(0)))
		require.Equal(t, 100*time.Millisecond, tl.Time())
	})

	t.Run("NestedOpenEndpoint", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Reversed = true

		tl, inner := p.Timeline(&v), p.Timeline(nil)

		defer tl.Release()
		defer inner.Release()

		x := 0.0
		child := Value(&x).To(1).Duration(100 * time.Millisecond).Ease(Linear).Repeat(-1).Play(p)
		inner.Add(child, "0")
		child.Release()
		tl.Add(inner, "0")
		p.Tick(tickTime(0))
		require.InDelta(t, 1, x, 1e-6)
	})

	t.Run("LandOnRepeat", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = -1

		tl := p.Timeline(&v)

		defer tl.Release()

		var calls []int

		for i, pos := range []string{"0", ".05", ".1"} {
			tl.Call(func(*Motion, int) { calls = append(calls, i*50) }, nil, pos)
		}

		p.Tick(tickTime(0))
		p.Tick(tickTime(150 * time.Millisecond))

		calls = nil

		tl.Reverse()
		p.Tick(tickTime(200 * time.Millisecond))
		require.Zero(t, tl.Time())
		tl.Play()
		p.Tick(tickTime(201 * time.Millisecond))
		require.Equal(t, []int{0}, calls)
	})

	t.Run("SampleAtWrap", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		tl := p.Timeline(&v)
		defer tl.Release()

		x := 0
		child := Value(&x).To(100).Duration(100 * time.Millisecond).Ease(Linear).Play(p)

		defer child.Release()

		tl.Add(child, "0")

		var (
			at     time.Duration
			sample int
		)

		tl.Call(func(*Motion, int) { sample, at = x, tl.Time() }, nil, ".1")
		p.Tick(tickTime(0))
		p.Tick(tickTime(60 * time.Millisecond))
		p.Tick(tickTime(110 * time.Millisecond))
		require.Equal(t, 100, sample)
		require.Equal(t, 100*time.Millisecond, at)
		require.Equal(t, 10, x)
	})

	for _, action := range []string{"Pause", "Reverse"} {
		t.Run(action+"AtWrap", func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Repeat = 1

			tl := p.Timeline(&v)
			defer tl.Release()

			var calls []int

			tl.Call(func(*Motion, int) { calls = append(calls, 0) }, nil, "0")
			tl.Call(func(*Motion, int) {
				calls = append(calls, 100)

				if action == "Pause" {
					tl.Pause()
				} else {
					tl.Reverse()
				}
			}, nil, ".1")
			p.Tick(tickTime(0))
			p.Tick(tickTime(60 * time.Millisecond))
			p.Tick(tickTime(130 * time.Millisecond))
			require.Equal(t, []int{0, 100}, calls)
			require.Equal(t, 100*time.Millisecond, tl.TotalTime())
			p.Tick(tickTime(160 * time.Millisecond))
			require.Equal(t, []int{0, 100}, calls)

			if action == "Pause" {
				tl.Resume()
				p.Tick(tickTime(170 * time.Millisecond))
				require.Equal(t, []int{0, 100, 0}, calls)
			} else {
				require.Equal(t, 70*time.Millisecond, tl.TotalTime())
			}
		})
	}

	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := playTest(player, o, 10, v)
	require.NotNil(t, m)

	player.Tick(tickTime(0))
	player.Tick(tickTime(500 * time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)

	m.Reverse()
	require.True(t, m.Reversed())
	require.False(t, player.Tick(tickTime(time.Second)))
	require.InDelta(t, 0, o.V[0], 1e-6)
}

func TestMotion_Seek(t *testing.T) {
	for _, tc := range []struct {
		repeat   int
		from, to int
		want     []int
	}{
		{0, 160, 25, []int{50, 0, 100, 50}},
		{1, 360, 125, []int{50, 0, 100, 50, 0, 100, 50}},
		{1, 260, 25, []int{50, 0, 100, 50, 0, 100, 50}},
	} {
		t.Run("NestedBackwardWrap/"+strconv.Itoa(tc.from), func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Repeat = 1

			outer := p.Timeline(&v)

			v.Repeat = tc.repeat

			inner := p.Timeline(&v)

			defer outer.Release()
			defer inner.Release()

			var calls []int

			for i, pos := range []string{"0", ".05", ".1"} {
				inner.Call(func(*Motion, int) { calls = append(calls, i*50) }, nil, pos)
			}

			outer.Add(inner, "0")
			outer.Seek(time.Duration(tc.from) * time.Millisecond)

			calls = nil

			outer.Seek(time.Duration(tc.to) * time.Millisecond)
			require.Equal(t, tc.want, calls)
		})
	}

	t.Run("ReenterAtWrap", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 2

		tl := p.Timeline(&v)

		defer tl.Release()

		var calls []int

		tl.Call(func(*Motion, int) { calls = append(calls, 0) }, nil, "0")
		tl.Call(func(*Motion, int) {
			calls = append(calls, 100)

			tl.Seek(25 * time.Millisecond)
		}, nil, ".1")
		tl.Seek(60 * time.Millisecond)
		tl.Seek(260 * time.Millisecond)
		require.Equal(t, []int{0, 100}, calls)
		require.Equal(t, 25*time.Millisecond, tl.TotalTime())
	})

	t.Run("EndlessCycleOverflow", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		v := linearVars(MaxMotionTime)

		v.Repeat = -1
		v.RepeatDelay = time.Nanosecond

		m := playTest(player, &testTarget{}, 10, v)

		defer m.Release()

		m.Seek(MaxMotionTime)
		require.InDelta(t, 1.0, m.Progress(), 0)

		v.Duration -= time.Nanosecond

		exact := playTest(player, &testTarget{}, 10, v)

		defer exact.Release()

		exact.Seek(MaxMotionTime)
		require.Zero(t, exact.Progress())
	})

	t.Run("PausedHiddenDescendant", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		o := &hiddenTarget{hidden: true}
		v := linearVars(time.Second)
		child := playTest(player, o, 10, v)

		defer child.Release()

		inner := player.Timeline(nil)

		defer inner.Release()

		inner.Add(child, "0")

		tl := player.Timeline(nil)

		defer tl.Release()

		tl.Add(inner, "0")
		tl.Pause()
		tl.Seek(250 * time.Millisecond)

		o.hidden = false

		player.Tick(tickTime(0))
		require.True(t, tl.Paused())
		require.InDelta(t, 2.5, o.V[0], 1e-6)
	})

	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := playTest(player, o, 10, v)
	require.NotNil(t, m)
	player.Tick(tickTime(0))

	m.Seek(250 * time.Millisecond)
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	m.Seek(-5 * time.Second)
	require.InDelta(t, 0, o.V[0], 1e-6)
	m.Seek(5 * time.Second)
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.False(t, m.SetProgress(math.NaN()))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.Equal(t, time.Second, m.TotalTime())
}

func TestMotion_Pause(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := playTest(player, o, 10, v)

	player.Tick(tickTime(0))
	player.Tick(tickTime(250 * time.Millisecond))
	require.InDelta(t, 2.5, o.V[0], 1e-6)

	m.Pause()
	require.True(t, m.Paused())
	player.Tick(tickTime(500 * time.Millisecond))
	require.InDelta(t, 2.5, o.V[0], 1e-6, "paused motions do not advance")
	m.Resume()
	require.False(t, m.Paused())
	player.Tick(tickTime(750 * time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestMotion_Restart(t *testing.T) {
	t.Run("SeekDuringReparentedChildReclaim", func(t *testing.T) {
		p := testPlayer()
		x := 0

		var trace []string

		v := linearVars(time.Second)

		v.Overwrite = OverwriteAuto
		v.Events = EvMotionStart | EvMotionComplete
		v.On = func(_ *Motion, event int) {
			if event == EvMotionStart {
				trace = append(trace, "start")
			} else {
				trace = append(trace, "finish")
			}
		}

		child := Value(&x).To(100).Options(v).Play(p)
		defer child.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))
		require.False(t, p.Active())
		require.Equal(t, []string{"start", "finish"}, trace)

		tl := p.Timeline(nil)
		defer tl.Release()

		v.Events = EvMotionInterrupt
		v.On = func(*Motion, int) {
			trace = append(trace, "interrupt")

			tl.Seek(time.Second / 4)
		}
		v.Cleanup = func() { trace = append(trace, "cleanup") }
		Value(&x).To(200).Options(v).Play(p).Release()

		tl.Add(child, "0")
		require.Equal(t, []string{"start", "finish"}, trace)
		tl.Seek(time.Second)
		require.Equal(t, []string{"start", "finish", "interrupt", "start", "cleanup"}, trace)
		require.Equal(t, time.Second/4, tl.TotalTime())
		require.Equal(t, 25, x)

		trace = nil

		tl.Restart()
		require.Zero(t, x)
		p.Tick(tickTime(2 * time.Second))
		require.Equal(t, []string{"start", "finish"}, trace)
		require.Equal(t, 100, x)
		require.False(t, p.Active())
	})

	t.Run("FirstTickCrossesRepeat", func(t *testing.T) {
		p := testPlayer()
		v := linearVars(100 * time.Millisecond)
		repeats := 0

		v.Delay = time.Millisecond
		v.Events = EvMotionRepeat
		v.Repeat = 2
		v.On = func(*Motion, int) { repeats++ }

		x := 0
		m := Value(&x).To(100).Options(v).Play(p)

		defer m.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(150 * time.Millisecond))
		require.Equal(t, 1, repeats)
	})

	t.Run("RestartAtReverseCompletion", func(t *testing.T) {
		p := testPlayer()
		v := linearVars(time.Second)

		v.Events = EvMotionReverseComplete
		v.On = func(*Motion, int) { t.Error("stale reverse completion") }

		var m *Motion

		set := func(x int) {
			if x == 0 && m.Reversed() {
				m.Restart()
			}
		}

		m = Setter(set).From(0).To(10).Options(v).Play(p)

		defer m.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))
		m.Reverse()
		p.Tick(tickTime(2 * time.Second))
		require.False(t, m.Reversed())
	})

	t.Run("SetterRestartsAtEndpoint", func(t *testing.T) {
		p := testPlayer()
		v := linearVars(time.Second)
		completions := 0

		v.Events = EvMotionComplete
		v.On = func(*Motion, int) { completions++ }

		var m *Motion

		restart := true
		set := func(x int) {
			if restart && x == 10 {
				restart = false

				m.Restart()
			}
		}

		m = Setter(set).From(0).To(10).Options(v).Play(p)

		defer m.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))
		require.Zero(t, m.TotalTime())
		require.Zero(t, completions)
		p.Tick(tickTime(2 * time.Second))
		require.Equal(t, 1, completions)
	})

	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := playTest(player, o, 10, v)

	player.Tick(tickTime(0))
	player.Tick(tickTime(500 * time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)

	m.Restart()
	require.InDelta(t, 0, o.V[0], 1e-6)
	player.Tick(tickTime(750 * time.Millisecond))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
}

func TestMotion_TimeScale(t *testing.T) {
	t.Run("ChangeAtWrap", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		tl := p.Timeline(&v)
		defer tl.Release()

		calls := 0

		tl.Call(func(*Motion, int) { calls++ }, nil, ".05")
		tl.Call(func(*Motion, int) { tl.SetTimeScale(2) }, nil, ".1")
		p.Tick(tickTime(0))
		p.Tick(tickTime(60 * time.Millisecond))
		p.Tick(tickTime(170 * time.Millisecond))
		require.Equal(t, 100*time.Millisecond, tl.TotalTime())
		p.Tick(tickTime(171 * time.Millisecond))
		require.Equal(t, 102*time.Millisecond, tl.TotalTime())
		require.Equal(t, 1, calls)
	})

	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := playTest(player, o, 10, v)

	player.Tick(tickTime(0))
	player.Tick(tickTime(500 * time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)

	require.True(t, m.SetProgress(0.25))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.InDelta(t, 0.25, m.Progress(), 1e-6)
	require.True(t, m.SetTotalProgress(0.75))
	require.InDelta(t, 7.5, o.V[0], 1e-6)

	player = testPlayer()

	o = &testTarget{}
	v = linearVars(time.Second)
	m = playTest(player, o, 10, v)
	require.True(t, m.SetTimeScale(2))
	require.InDelta(t, 2.0, m.TimeScale(), 0)

	player.Tick(tickTime(0))
	player.Tick(tickTime(250 * time.Millisecond))
	require.InDelta(t, 5, o.V[0], 1e-6)
	require.False(t, m.SetTimeScale(math.NaN()))
	require.InDelta(t, 2.0, m.TimeScale(), 0)
}

func TestMotion_Velocity(t *testing.T) {
	t.Run("BoundaryCallback", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		tl := p.Timeline(&v)

		defer tl.Release()

		child := Value(new(float64)).To(10).Duration(100 * time.Millisecond).Ease(Linear).Play(p)

		defer child.Release()

		tl.Add(child, "0")

		var observed []float32

		tl.Call(func(*Motion, int) { observed = append(observed, child.Velocity()) }, nil, ".1")
		p.Tick(tickTime(0))
		p.Tick(tickTime(60 * time.Millisecond))
		p.Tick(tickTime(110 * time.Millisecond))
		require.Equal(t, []float32{0}, observed)
	})

	for _, query := range []string{"Active", "Velocity"} {
		t.Run("ShortenedParent/"+query, func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Repeat = -1

			tl := p.Timeline(&v)

			defer tl.Release()

			short := Value(new(float64)).To(10).Duration(100 * time.Millisecond).Ease(Linear).Play(p)
			long := Value(new(float64)).To(1).Duration(time.Second).Play(p)

			defer short.Release()
			defer long.Release()

			tl.Add(short, "0")
			tl.Add(long, "0")
			p.Tick(tickTime(0))
			p.Tick(tickTime(250 * time.Millisecond))
			long.Cancel()

			if query == "Active" {
				require.True(t, short.Active())
			} else {
				require.InDelta(t, 100, short.Velocity(), 0.001)
			}

			require.Equal(t, 50*time.Millisecond, tl.Time())
		})
	}

	t.Run("ReversedEndlessDelay", func(t *testing.T) {
		p := testPlayer()
		v := linearVars(time.Second)

		v.Reversed, v.Repeat, v.RepeatDelay = true, -1, time.Second

		x := 0.0
		m := Value(&x).To(100).Options(v).Play(p)

		defer m.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(1500 * time.Millisecond))
		require.Zero(t, m.Velocity())
	})

	t.Run("ReversedLongEndless", func(t *testing.T) {
		p := testPlayer()
		v := linearVars(never / 4 * 3)

		v.Reversed, v.Repeat = true, -1

		x := 0.0
		m := Value(&x).Keyframes(0, 1e10, 1e10).Options(v).Ease(Linear).Play(p)

		defer m.Release()

		m.SetProgress(0.25)
		require.InDelta(t, -2e10/v.Duration.Seconds(), m.Velocity(), 0.05)
	})

	t.Run("ReversedWideTween", func(t *testing.T) {
		x := 1e308
		v := linearVars(time.Second)

		v.Reversed = true

		m := Value(&x).From(-1e308).To(x).Options(v).Play(testPlayer())

		defer m.Release()

		require.InDelta(t, -math.MaxFloat32, m.Velocity(), 0)
	})

	t.Run("ReversedStart", func(t *testing.T) {
		p := testPlayer()
		x := 100.0
		v := DefaultMotionVars()

		v.Reversed = true

		m := Value(&x).From(0).To(100).Options(v).Duration(time.Second).Ease(Linear).Play(p)

		defer m.Release()

		require.InDelta(t, -100, m.Velocity(), 0.001)

		spring := Value(&x).To(10).Spring(500, 25).Play(p)

		defer spring.Release()

		require.InDelta(t, -100, spring.Velocity(), 0.001)
	})

	t.Run("RepeatDelay", func(t *testing.T) {
		p := testPlayer()
		v := linearVars(time.Second / 2)

		v.Repeat, v.RepeatDelay = 1, time.Second/2

		x := 0.0
		m := Value(&x).To(100).Options(v).Key(&x).Play(p)

		defer m.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(750 * time.Millisecond))
		require.Zero(t, m.Velocity())
		Value(&x).To(100).Spring(500, 25).Play(p).Release()
		p.Tick(tickTime(850 * time.Millisecond))
		require.InDelta(t, 100, x, 0)
	})

	t.Run("ReversedScaledTimeline", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		x := 0.0
		child := Value(&x).To(100).Duration(time.Second).Ease(Linear).Play(p)

		defer child.Release()

		tl.Add(child, "0")
		tl.SetTimeScale(2)
		tl.SetProgress(1)
		tl.Reverse()
		require.InDelta(t, -200, child.Velocity(), 0.001)

		v := DefaultMotionVars()

		v.TimeScale = 2

		spring := Value(&x).To(10).Options(v).Spring(500, 25).Play(p)

		defer spring.Release()

		require.InDelta(t, -200, spring.Velocity(), 0.001)
	})

	t.Run("LargeInteger", func(t *testing.T) {
		p := testPlayer()
		x := int64(1<<60 + 1)
		m := Value(&x).To(x + 100).Duration(time.Second).Ease(Linear).Play(p)

		defer m.Release()

		m.SetProgress(0.5)
		require.InDelta(t, 100, m.Velocity(), 0.001)

		spring := Value(&x).To(x+100).Spring(500, 25).Play(p)

		defer spring.Release()

		require.InDelta(t, 100, spring.Velocity(), 0.001)
	})

	t.Run("PausedTimeline", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		m := playTest(p, &testTarget{}, 10, linearVars(time.Second))
		defer m.Release()

		tl.Add(m, "0")
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second / 2))
		tl.Pause()
		require.Zero(t, m.Velocity())
	})

	for _, tc := range []struct {
		name   string
		delay  time.Duration
		paused bool
		want   float32
	}{
		{"running", 0, false, 10},
		{"paused", 0, true, 0},
		{"delayed", time.Second, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			player := testPlayer()
			v := linearVars(time.Second)

			v.Delay = tc.delay

			m := playTest(player, &testTarget{}, 10, v)

			defer m.Release()

			player.Tick(tickTime(0))
			player.Tick(tickTime(500 * time.Millisecond))

			if tc.paused {
				m.Pause()
			}

			require.InDelta(t, tc.want, m.Velocity(), 0.1)
		})
	}
}

func TestMotion_Complete(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func(*Motion)
	}{
		{"Seek", func(tl *Motion) { tl.Seek(0) }},
		{"Complete", (*Motion).Complete},
		{"Restart", (*Motion).Restart},
		{"Extend", func(tl *Motion) {
			tl.Call(func(*Motion, int) {}, nil, "2")
			tl.player.Tick(tickTime(time.Millisecond))
		}},
	} {
		t.Run("ReversedEndless/"+tc.name, func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Repeat, v.Reversed = -1, true

			tl := p.Timeline(&v)

			defer tl.Release()

			calls := 0

			tl.Call(func(*Motion, int) {
				calls++
				if calls > 4 {
					tl.Cancel()
				}
			}, nil, "1")
			p.Tick(tickTime(0))
			require.Equal(t, 1, calls)

			tc.run(tl)
			require.Equal(t, 1, calls)
		})
	}

	t.Run("SeekAcrossWrap", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = 1

		tl := p.Timeline(&v)

		defer tl.Release()

		var calls []int

		tl.Call(func(*Motion, int) { calls = append(calls, 0) }, nil, "0")
		tl.Call(func(*Motion, int) { calls = append(calls, 100) }, nil, ".1")
		tl.Seek(60 * time.Millisecond)
		tl.Seek(110 * time.Millisecond)
		require.Equal(t, []int{0, 100, 0}, calls)
	})

	t.Run("HugeSeekWithoutCalls", func(t *testing.T) {
		p := testPlayer()
		v := DefaultMotionVars()

		v.Repeat = -1

		tl := p.Timeline(&v)

		defer tl.Release()

		child := Value(new(int)).To(1).Duration(time.Nanosecond).Play(p)
		tl.Add(child, "0")
		child.Release()
		runWithTimeout(t, func() { tl.Seek(never) })
	})

	for _, tc := range []struct {
		name   string
		repeat int
		yoyo   bool
		ticks  []int
		want   []int
	}{
		{"Wrap", 1, false, []int{0, 60, 90, 110, 160, 200}, []int{0, 50, 100, 0, 50, 100}},
		{"Exact", 1, false, []int{0, 100, 200}, []int{0, 50, 100, 0, 50, 100}},
		{"Yoyo", 1, true, []int{0, 60, 90, 110, 160, 200}, []int{0, 50, 100, 50, 0}},
		{"Skipped", 2, false, []int{0, 60, 260}, []int{0, 50, 100, 0, 50, 100, 0, 50}},
		{"SkippedYoyo", 2, true, []int{0, 60, 260}, []int{0, 50, 100, 50, 0, 50}},
		{"Nested", 1, false, []int{0, 60, 110, 160, 200}, []int{0, 50, 100, 0, 50, 100}},
		{"NestedYoyo", 2, true, []int{0, 60, 260}, []int{0, 50, 100, 50, 0, 50}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := testPlayer()
			v := DefaultMotionVars()

			v.Repeat, v.Yoyo = tc.repeat, tc.yoyo

			tl := p.Timeline(&v)

			defer tl.Release()

			if tc.name == "Nested" || tc.name == "NestedYoyo" {
				inner := p.Timeline(nil)

				defer inner.Release()

				tl.Add(inner, "0")

				tl = inner
			}

			var calls []int

			for i, pos := range []string{"0", ".05", ".1"} {
				tl.Call(func(*Motion, int) { calls = append(calls, i*50) }, nil, pos)
			}

			for _, tick := range tc.ticks {
				p.Tick(tickTime(time.Duration(tick) * time.Millisecond))
			}

			require.Equal(t, tc.want, calls)
		})
	}

	t.Run("LastChildCancelsAtEnd", func(t *testing.T) {
		p := testPlayer()
		completed := 0
		v := DefaultMotionVars()

		v.Events = EvMotionComplete
		v.On = func(*Motion, int) { completed++ }

		tl := p.Timeline(&v)

		defer tl.Release()

		v.On = func(m *Motion, _ int) { m.Cancel() }

		child := Value(new(int)).To(1).Options(v).Duration(10 * time.Millisecond).Play(p)
		tl.Add(child, "0")
		child.Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(5 * time.Millisecond))
		p.Tick(tickTime(10 * time.Millisecond))
		require.Equal(t, 1, completed)
	})

	for _, order := range []string{"Before", "After"} {
		t.Run("Pause"+order+"Extension", func(t *testing.T) {
			p := testPlayer()
			tl := p.Timeline(nil)

			defer tl.Release()

			fired := false

			tl.Call(func(*Motion, int) {
				if order == "Before" {
					tl.Pause()
				}

				tl.Call(func(*Motion, int) { fired = true }, nil, "0.02")

				if order == "After" {
					tl.Pause()
				}
			}, nil, "0.01")
			p.Tick(tickTime(0))
			p.Tick(tickTime(30 * time.Millisecond))
			p.Tick(tickTime(31 * time.Millisecond))
			require.False(t, fired)
			require.Equal(t, 10*time.Millisecond, tl.TotalTime())
			tl.Resume()
			p.Tick(tickTime(41 * time.Millisecond))
			require.True(t, fired)
		})
	}

	t.Run("NestedExtension", func(t *testing.T) {
		p := testPlayer()
		outer, inner := p.Timeline(nil), p.Timeline(nil)

		defer outer.Release()
		defer inner.Release()

		var events []int

		inner.Call(func(*Motion, int) {
			events = append(events, 10)

			inner.Call(func(*Motion, int) { events = append(events, 20) }, nil, "0.02")
		}, nil, "0.01")
		outer.Add(inner, "0")
		outer.Call(func(*Motion, int) { events = append(events, 25) }, nil, "0.025")
		p.Tick(tickTime(0))
		p.Tick(tickTime(30 * time.Millisecond))
		require.Equal(t, []int{10, 20, 25}, events)
	})

	t.Run("TickPastExtendedEnd", func(t *testing.T) {
		p := testPlayer()

		var events []string

		v := DefaultMotionVars()

		v.Events = EvMotionComplete
		v.On = func(*Motion, int) { events = append(events, "complete") }

		tl := p.Timeline(&v)

		defer tl.Release()

		tl.Call(func(*Motion, int) {
			tl.Call(func(*Motion, int) { events = append(events, "appended") }, nil, "0.02")
		}, nil, "0.01")
		p.Tick(tickTime(0))
		p.Tick(tickTime(30 * time.Millisecond))
		p.Tick(tickTime(31 * time.Millisecond))
		require.Equal(t, []string{"appended", "complete"}, events)
	})

	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	m := playTest(player, o, 10, v)
	m.Complete()
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.True(t, m.Paused())
	require.False(t, player.Active())

	m.Seek(500 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)
	m.Cancel()
	m.Seek(750 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6, "a killed motion stays killed")
	require.False(t, player.Active())
}
