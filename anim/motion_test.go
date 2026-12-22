//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type testTarget struct {
	V [4]float32
}

func (o *testTarget) AnimationValue(int) ([4]float32, int, bool) {
	return o.V, UnitNone, true
}

func (o *testTarget) SetAnimationValue(_ int, value []float32, _ int) {
	copy(o.V[:], value)
}

type managedTarget struct {
	testTarget
	events []string
}

func (o *managedTarget) RetainAnimation() {
	o.events = append(o.events, "retain")
}

func (o *managedTarget) ReleaseAnimation() {
	o.events = append(o.events, "release")
}

func TestPlayer_Tween(t *testing.T) {
	t.Run("LargeTrack", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		o := &testTarget{}
		keys := make([]float32, 65537)

		keys[len(keys)-1] = 9

		tr := Track{Prop: PropX, N: 1, NKeys: len(keys), Values: keys}
		m := player.Tween(o, []Track{tr}, nil)
		require.NotNil(t, m)

		defer m.Release()

		m.Complete()
		require.InDelta(t, float32(9), o.V[0], 0)

		tr.NKeys, tr.N, tr.From = math.MaxInt/2+1, 2, true
		require.Nil(t, player.Tween(o, []Track{tr}, nil))
	})

	t.Run("MinimumDelay", func(t *testing.T) {
		player := testPlayer()

		defer player.Reset()

		v := linearVars(MaxMotionTime)

		v.Delay = math.MinInt64
		v.Immediate = true

		m := player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)

		defer m.Release()

		require.Equal(t, MaxMotionTime, m.TotalTime())
	})

	t.Run("TimelineOwnsReleasedTween", func(t *testing.T) {
		player := testPlayer()
		t.Cleanup(player.Reset)

		o := &managedTarget{}
		v := linearVars(time.Second)

		v.Cleanup = func() { o.events = append(o.events, "cleanup") }
		player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v).Release()

		player.Tick(0)
		player.Tick(500 * time.Millisecond)
		require.Equal(t, []string{"retain"}, o.events)
		require.InDelta(t, float32(5), o.V[0], 0)

		player.Tick(time.Second)
		player.KillTarget(o, -1)
		require.InDelta(t, float32(10), o.V[0], 0)
		require.Equal(t, []string{"retain", "release", "cleanup"}, o.events)
	})

	t.Run("MotionInvalidTrack", func(t *testing.T) {
		player := testPlayer()

		o := &testTarget{}
		v := linearVars(time.Second)
		freed := false

		v.Cleanup = func() { freed = true }

		m := player.Tween(o, []Track{{Prop: PropX, N: 5, NKeys: 1, Values: []float32{1, 2, 3, 4, 5}}}, &v)
		require.Nil(t, m)
		require.True(t, freed)

		v = linearVars(time.Second)
		m = player.Tween(o, []Track{{Prop: PropX, N: 1, NKeys: 1, Values: []float32{float32(math.NaN())}}}, &v)
		require.Nil(t, m)
	})

	t.Run("TrackCurrentRelativeAndFrom", func(t *testing.T) {
		// Start at the current value.
		player := testPlayer()

		o := &testTarget{V: [4]float32{5}}
		v := linearVars(time.Second)
		tr := Track{Prop: PropX, N: 1, NKeys: 1, Values: []float32{10}}
		m := player.Tween(o, []Track{tr}, &v)
		require.NotNil(t, m)
		player.Tick(0)
		player.Tick(500 * time.Millisecond)
		require.InDelta(t, 7.5, o.V[0], 1e-6)

		// relative +=5
		player = testPlayer()

		o = &testTarget{V: [4]float32{5}}
		v = linearVars(time.Second)
		tr = Track{Prop: PropX, N: 1, NKeys: 1, Values: []float32{5}, Rel: []int8{1}}
		m = player.Tween(o, []Track{tr}, &v)
		require.NotNil(t, m)
		player.Tick(0)
		player.Tick(500 * time.Millisecond)
		require.InDelta(t, 7.5, o.V[0], 1e-6)

		// Start at the given value and end at the current one.
		player = testPlayer()

		o = &testTarget{V: [4]float32{10}}
		v = linearVars(time.Second)
		tr = Track{Prop: PropX, N: 1, NKeys: 1, Values: []float32{0}, From: true}
		m = player.Tween(o, []Track{tr}, &v)
		require.NotNil(t, m)
		player.Tick(0)
		player.Tick(500 * time.Millisecond)
		require.InDelta(t, 5, o.V[0], 1e-6)
	})

	t.Run("TrackColor", func(t *testing.T) {
		player := testPlayer()

		o := &testTarget{}
		v := linearVars(time.Second)
		tr := Track{
			Prop: PropColor, N: 4, NKeys: 2,
			Values: []float32{1, 0, 0, 1, 0, 0, 1, 1},
		}
		m := player.Tween(o, []Track{tr}, &v)
		require.NotNil(t, m)
		player.Tick(0)
		player.Tick(500 * time.Millisecond)

		require.InDelta(t, 0.5, o.V[0], 1e-6)
		require.InDelta(t, 0, o.V[1], 1e-6)
		require.InDelta(t, 0.5, o.V[2], 1e-6)
		require.InDelta(t, 1, o.V[3], 1e-6)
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

		m1 := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v1)
		require.NotNil(t, m1)

		v2 := linearVars(time.Second)

		v2.Overwrite = OverwriteAuto

		m2 := player.Tween(o, []Track{scalarTrack(PropX, 20)}, &v2)
		require.NotNil(t, m2)

		player.Tick(0)
		player.Tick(500 * time.Millisecond)
		require.True(t, interrupted, "the new motion interrupts the old one")
		require.InDelta(t, 10, o.V[0], 1e-6, "the newer motion drives the property")
	})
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

func scalarTrack(prop int, to float32) Track {
	return Track{Prop: prop, N: 1, NKeys: 2, Values: []float32{0, to}}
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

		m := player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 10)}, &v)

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

		m := player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)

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

		m := player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 10)}, &v)

		player.Tick(0)

		require.True(t, player.Tick(time.Second))
		require.True(t, m.Active())
	})

	t.Run("RepeatOverflow", func(t *testing.T) {
		player := testPlayer()

		v := linearVars(3 * time.Hour)

		v.Repeat = MaxMotionRepeat

		m := player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 10)}, &v)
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

	m := player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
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
		player.Tick(s.now)
		require.InDelta(t, s.want, o.V[0], 1e-6, "t=%v", s.now)
	}

	// yoyo: every other iteration runs backwards
	player = testPlayer()

	o = &testTarget{}
	v = linearVars(500 * time.Millisecond)
	v.Repeat = 1
	v.Yoyo = true
	m = player.Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)

	player.Tick(0)
	player.Tick(750 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)

	player.Tick(875 * time.Millisecond)
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	player.Tick(time.Second)
	require.InDelta(t, 0, o.V[0], 1e-6)
}

func TestTrack_Segment(t *testing.T) {
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(time.Second)
	tr := Track{Prop: PropX, N: 1, NKeys: 3, Values: []float32{0, 10, 0}, Times: []float32{0, 0.25, 1}}
	m := player.Tween(o, []Track{tr}, &v)
	require.NotNil(t, m)
	player.Tick(0)
	player.Tick(500 * time.Millisecond)
	require.InDelta(t, 20.0/3.0, o.V[0], 1e-5)

	// per-segment eases
	player = testPlayer()

	o = &testTarget{}
	v = linearVars(time.Second)

	lin, _ := ParseEase("linear")

	tr = Track{Prop: PropX, N: 1, NKeys: 3, Values: []float32{0, 10, 0}, Eases: []Ease{lin, lin}}
	m = player.Tween(o, []Track{tr}, &v)
	require.NotNil(t, m)

	player.Tick(0)
	player.Tick(500 * time.Millisecond)
	require.InDelta(t, 10, o.V[0], 1e-6)

	player.Tick(750 * time.Millisecond)
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestPlayer_Timeline(t *testing.T) {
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
		tl.Add(player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v), "")
		tl.Seek(tl.Duration())

		require.True(t, completed)
		require.Equal(t, tl.Duration(), tl.Label("end", ">"))
	})

	t.Run("LongScaledChild", func(t *testing.T) {
		player := testPlayer()

		tl := player.Timeline(nil)
		v := linearVars((1<<53 + 1) * time.Nanosecond)

		v.TimeScale = 2

		child := player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)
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

			return player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)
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

		c := player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)
		require.Equal(t, time.Second, tl.Add(c, "mid"))

		v = linearVars(500 * time.Millisecond)
		v.Paused = true
		c = player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)
		require.Equal(t, 1500*time.Millisecond, tl.Add(c, "mid+=0.5"))

		// a fresh label is made at the end when the whole position is valid
		before := tl.Duration()

		v = linearVars(500 * time.Millisecond)
		v.Paused = true
		c = player.Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)
		require.Equal(t, before, tl.Add(c, "later"))
		require.Equal(t, before, tl.LabelTime("later"))

		// timelines tick their children and fire calls when the playhead crosses them
		player = testPlayer()

		tv = DefaultMotionVars()
		tl = player.Timeline(&tv)
		v = linearVars(time.Second)
		v.Paused = true
		c = player.Tween(&testTarget{V: [4]float32{0}}, []Track{scalarTrack(PropX, 10)}, &v)
		require.Equal(t, time.Duration(0), tl.Add(c, "0"))

		fired := 0

		tl.Call(func(m *Motion, event int) { fired++ }, nil, "0.5")

		player.Tick(0)
		player.Tick(400 * time.Millisecond)
		require.Zero(t, fired)
		player.Tick(600 * time.Millisecond)
		require.Equal(t, 1, fired)
		player.Tick(700 * time.Millisecond)
		require.Equal(t, 1, fired)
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
	player := testPlayer()

	o := &testTarget{}
	v := linearVars(0)

	v.Kind = MotionSpringKind
	v.Spring = DefaultSpring()
	v.Overwrite = OverwriteNone

	tr := Track{Prop: PropX, N: 1, NKeys: 2, Values: []float32{0, 10}}
	m := player.Tween(o, []Track{tr}, &v)
	require.NotNil(t, m)
	require.Equal(t, v.Spring.Settle(0, 10), m.Duration())

	at := m.Duration()

	player.Tick(0)
	player.Tick(at / 2)
	require.Greater(t, o.V[0], float32(0))
	player.Tick(at)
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

func (o *reentrantTarget) SetAnimationValue(prop int, value []float32, unit int) {
	o.testTarget.SetAnimationValue(prop, value, unit)
	o.player.Tick(500 * time.Millisecond)
}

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
