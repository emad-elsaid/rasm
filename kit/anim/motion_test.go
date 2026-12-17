//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"math"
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

func TestTimelineOwnsReleasedTween(t *testing.T) {
	resetAnimEngine()
	t.Cleanup(resetAnimEngine)
	o := &managedTarget{}
	v := linearVars(1)
	v.Cleanup = func() { o.events = append(o.events, "cleanup") }
	Tween(o, []Track{scalarTrack(PropX, 10)}, &v).Release()

	Tick(0)
	Tick(0.5)
	require.Equal(t, []string{"retain"}, o.events)
	require.Equal(t, float32(5), o.V[0])

	Tick(1)
	KillTarget(o, -1)
	require.Equal(t, float32(10), o.V[0])
	require.Equal(t, []string{"retain", "release", "cleanup"}, o.events)
}

func resetAnimEngine() {
	Exit()
	SetTimeScale(1)
	SetLagSmoothing(0, 0) // off: tests tick explicitly
	SetReducedMotion(false)
	SetHostClock(false)
	SetClock(nil)
	SetWake(nil)
}

func linearVars(duration float64) MotionVars {
	v := DefaultMotionVars()
	v.Duration = duration
	v.Overwrite = OverwriteNone
	v.Ease, _ = ParseEase("linear")

	return v
}

func scalarTrack(prop int, to float32) Track {
	return Track{Prop: prop, N: 1, NKeys: 2, Values: []float32{0, to}}
}

func TestMotionProgression(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)

	require.True(t, Tick(0), "the first tick only sets the clock")
	require.InDelta(t, 0, o.V[0], 1e-6)
	require.True(t, Tick(0.25))

	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.InDelta(t, 0.25, m.Progress(), 1e-6)
	require.True(t, Tick(0.5))
	require.InDelta(t, 5, o.V[0], 1e-6)

	require.False(t, Tick(1))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.False(t, Active())
	require.False(t, m.Active())
}

func TestMotionReverse(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)

	Tick(0)
	Tick(0.5)
	require.InDelta(t, 5, o.V[0], 1e-6)

	m.Reverse()
	require.True(t, m.Reversed())
	require.False(t, Tick(1.0))
	require.InDelta(t, 0, o.V[0], 1e-6)
}

func TestMotionSeekClamps(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)
	Tick(0)

	require.True(t, m.Seek(0.25))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.True(t, m.Seek(-5))
	require.InDelta(t, 0, o.V[0], 1e-6)
	require.True(t, m.Seek(5))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.False(t, m.Seek(math.NaN()))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.Equal(t, 1.0, m.TotalTime())
}

func TestMotionPauseResume(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	Tick(0)
	Tick(0.25)
	require.InDelta(t, 2.5, o.V[0], 1e-6)

	m.Pause()
	require.True(t, m.Paused())
	Tick(0.5)
	require.InDelta(t, 2.5, o.V[0], 1e-6, "paused motions do not advance")
	m.Resume()
	require.False(t, m.Paused())
	Tick(0.75)
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestMotionRestart(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	Tick(0)
	Tick(0.5)
	require.InDelta(t, 5, o.V[0], 1e-6)

	m.Restart()
	require.InDelta(t, 0, o.V[0], 1e-6)
	Tick(0.75)
	require.InDelta(t, 2.5, o.V[0], 1e-6)
}

func TestMotionRepeatAndYoyo(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(0.5)
	v.Repeat = 1
	v.RepeatDelay = 0.25
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)
	require.InDelta(t, 1.25, m.TotalDuration(), 1e-9)

	steps := []struct {
		now  float64
		want float32
	}{
		{0, 0}, {0.25, 5}, {0.5, 10}, {0.75, 0}, {1.0, 5}, {1.25, 10},
	}
	for _, s := range steps {
		Tick(s.now)
		require.InDelta(t, s.want, o.V[0], 1e-6, "t=%v", s.now)
	}

	// yoyo: every other iteration runs backwards
	resetAnimEngine()
	o = &testTarget{}
	v = linearVars(0.5)
	v.Repeat = 1
	v.Yoyo = true
	m = Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.NotNil(t, m)

	Tick(0)
	Tick(0.75)
	require.InDelta(t, 5, o.V[0], 1e-6)

	Tick(0.875)
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	Tick(1.0)
	require.InDelta(t, 0, o.V[0], 1e-6)
}

func TestMotionProgressAndTimeScale(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	Tick(0)
	Tick(0.5)
	require.InDelta(t, 5, o.V[0], 1e-6)

	require.True(t, m.SetProgress(0.25))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.InDelta(t, 0.25, m.Progress(), 1e-6)
	require.True(t, m.SetTotalProgress(0.75))
	require.InDelta(t, 7.5, o.V[0], 1e-6)

	resetAnimEngine()
	o = &testTarget{}
	v = linearVars(1)
	m = Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	require.True(t, m.SetTimeScale(2))
	require.Equal(t, 2.0, m.TimeScale())

	Tick(0)
	Tick(0.25)
	require.InDelta(t, 5, o.V[0], 1e-6)
	require.False(t, m.SetTimeScale(math.NaN()))
	require.Equal(t, 2.0, m.TimeScale())
}

func TestMotionVelocity(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	Tick(0)
	Tick(0.5)
	require.InDelta(t, 10, m.Velocity(PropX), 0.1)
	require.Zero(t, m.Velocity(PropY))
}

func TestMotionCompleteAndKill(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(o, []Track{scalarTrack(PropX, 10)}, &v)
	m.Complete()
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.True(t, m.Paused())
	require.False(t, Active())

	require.True(t, m.Seek(0.5))
	require.InDelta(t, 5, o.V[0], 1e-6)
	m.Kill()
	require.True(t, m.Seek(0.75))
	require.InDelta(t, 5, o.V[0], 1e-6, "a killed motion stays killed")
	require.False(t, Active())
}

func TestAnimKillTarget(t *testing.T) {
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

func TestMotionInvalidTrack(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	freed := false
	v.Cleanup = func() { freed = true }
	m := Tween(o, []Track{{Prop: PropX, N: 5, NKeys: 1, Values: []float32{1, 2, 3, 4, 5}}}, &v)
	require.Nil(t, m)
	require.True(t, freed)

	v = linearVars(1)
	m = Tween(o, []Track{{Prop: PropX, N: 1, NKeys: 1, Values: []float32{float32(math.NaN())}}}, &v)
	require.Nil(t, m)
}

func TestTrackInterpolation(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	tr := Track{Prop: PropX, N: 1, NKeys: 3, Values: []float32{0, 10, 0}, Times: []float32{0, 0.25, 1}}
	m := Tween(o, []Track{tr}, &v)
	require.NotNil(t, m)
	Tick(0)
	Tick(0.5)
	require.InDelta(t, 20.0/3.0, o.V[0], 1e-5)

	// per-segment eases
	resetAnimEngine()
	o = &testTarget{}
	v = linearVars(1)
	lin, _ := ParseEase("linear")
	tr = Track{Prop: PropX, N: 1, NKeys: 3, Values: []float32{0, 10, 0}, Eases: []Ease{lin, lin}}
	m = Tween(o, []Track{tr}, &v)
	require.NotNil(t, m)

	Tick(0)
	Tick(0.5)
	require.InDelta(t, 10, o.V[0], 1e-6)

	Tick(0.75)
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestTrackCurrentRelativeAndFrom(t *testing.T) {
	// gsap.to: from the value the target has now
	resetAnimEngine()
	o := &testTarget{V: [4]float32{5}}
	v := linearVars(1)
	tr := Track{Prop: PropX, N: 1, NKeys: 1, Values: []float32{10}}
	m := Tween(o, []Track{tr}, &v)
	require.NotNil(t, m)
	Tick(0)
	Tick(0.5)
	require.InDelta(t, 7.5, o.V[0], 1e-6)

	// relative +=5
	resetAnimEngine()
	o = &testTarget{V: [4]float32{5}}
	v = linearVars(1)
	tr = Track{Prop: PropX, N: 1, NKeys: 1, Values: []float32{5}, Rel: []int8{1}}
	m = Tween(o, []Track{tr}, &v)
	require.NotNil(t, m)
	Tick(0)
	Tick(0.5)
	require.InDelta(t, 7.5, o.V[0], 1e-6)

	// gsap.from: start at the given value, end at the current one
	resetAnimEngine()
	o = &testTarget{V: [4]float32{10}}
	v = linearVars(1)
	tr = Track{Prop: PropX, N: 1, NKeys: 1, Values: []float32{0}, From: true}
	m = Tween(o, []Track{tr}, &v)
	require.NotNil(t, m)
	Tick(0)
	Tick(0.5)
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestTrackColor(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	tr := Track{
		Prop: PropColor, N: 4, NKeys: 2,
		Values: []float32{1, 0, 0, 1, 0, 0, 1, 1},
	}
	m := Tween(o, []Track{tr}, &v)
	require.NotNil(t, m)
	Tick(0)
	Tick(0.5)
	require.InDelta(t, 0.5, o.V[0], 1e-6)
	require.InDelta(t, 0, o.V[1], 1e-6)
	require.InDelta(t, 0.5, o.V[2], 1e-6)
	require.InDelta(t, 1, o.V[3], 1e-6)
}

func TestReducedMotionJump(t *testing.T) {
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

func TestGlobalTimeScaleAndLag(t *testing.T) {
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

func TestHostClockAndWake(t *testing.T) {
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

func TestTimelinePlacement(t *testing.T) {
	resetAnimEngine()
	tv := DefaultMotionVars()
	tv.Paused = true
	tl := Timeline(&tv)
	require.NotNil(t, tl)

	mk := func(d float64) *Motion {
		v := linearVars(d)
		v.Paused = true

		return Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)
	}
	c1 := mk(1)
	require.Equal(t, 0.0, tl.Add(c1, ""))
	require.InDelta(t, 1.0, tl.Duration(), 1e-9)

	c2 := mk(2)
	require.Equal(t, 1.5, tl.Add(c2, "1.5"))
	require.InDelta(t, 3.5, tl.Duration(), 1e-9)

	c3 := mk(0.5)
	require.Equal(t, 1.5, tl.Add(c3, "<"))

	c4 := mk(0.5)
	require.Equal(t, 2.0, tl.Add(c4, ">"))

	c5 := mk(0.5)
	require.Equal(t, 3.5+0.5, tl.Add(c5, "+=0.5"))
	c6 := mk(0.5)
	require.Equal(t, 4.5-0.5, tl.Add(c6, "-=0.5"))
	c7 := mk(0.5)
	require.InDelta(t, 4.5*0.5, tl.Add(c7, "50%"), 1e-9)

	require.Equal(t, -1.0, tl.Add(mk(0.5), "bad label"))
}

func TestTimelineLabelsAndCall(t *testing.T) {
	resetAnimEngine()
	tv := DefaultMotionVars()
	tv.Paused = true
	tl := Timeline(&tv)
	require.Equal(t, 1.0, tl.Label("mid", "1"))
	require.Equal(t, 1.0, tl.LabelTime("mid"))
	require.Equal(t, -1.0, tl.LabelTime("none"))

	v := linearVars(0.5)
	v.Paused = true
	c := Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)
	require.Equal(t, 1.0, tl.Add(c, "mid"))
	v = linearVars(0.5)
	v.Paused = true
	c = Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)
	require.Equal(t, 1.5, tl.Add(c, "mid+=0.5"))

	// a fresh label is made at the end when the whole position is valid
	before := tl.Duration()
	v = linearVars(0.5)
	v.Paused = true
	c = Tween(&testTarget{}, []Track{scalarTrack(PropX, 1)}, &v)
	require.Equal(t, before, tl.Add(c, "later"))
	require.Equal(t, before, tl.LabelTime("later"))

	// timelines tick their children and fire calls when the playhead crosses them
	resetAnimEngine()
	tv = DefaultMotionVars()
	tl = Timeline(&tv)
	v = linearVars(1)
	v.Paused = true
	c = Tween(&testTarget{V: [4]float32{0}}, []Track{scalarTrack(PropX, 10)}, &v)
	require.Equal(t, 0.0, tl.Add(c, "0"))
	fired := 0
	tl.Call(func(m *Motion, event int) { fired++ }, nil, "0.5")

	Tick(0)
	Tick(0.4)
	require.Zero(t, fired)
	Tick(0.6)
	require.Equal(t, 1, fired)
	Tick(0.7)
	require.Equal(t, 1, fired)
}

func TestStaggerOffsets(t *testing.T) {
	cases := []struct {
		name string
		s    Stagger
		want []float64
	}{
		{"start", Stagger{Each: 0.1}, []float64{0, 0.1, 0.2}},
		{"end", Stagger{Each: 0.1, From: "end"}, []float64{0.2, 0.1, 0}},
		{"center", Stagger{Each: 0.1, From: "center"}, []float64{0.1, 0, 0.1}},
		{"index", Stagger{Each: 0.1, From: "index", FromIndex: 1}, []float64{0.1, 0, 0.1}},
		{"amount", Stagger{Each: 0.1, Amount: 1}, []float64{0, 0.5, 1}},
		{"grid", Stagger{Each: 0.1, GridRows: 2, GridCols: 2}, []float64{0, 0.1, 0.1}},
		{"grid x", Stagger{Each: 0.1, GridRows: 2, GridCols: 2, Axis: "x"}, []float64{0, 0.1, 0}},
		{"grid y", Stagger{Each: 0.1, GridRows: 2, GridCols: 2, Axis: "y"}, []float64{0, 0, 0.1}},
		{"edges", Stagger{Each: 0.1, From: "edges"}, []float64{0, 0.1, 0}},
		{
			"ease",
			Stagger{Each: 1, Ease: Ease{Kind: EaseKindPower, Mode: EaseIn, P: [4]float32{2}}},
			[]float64{0, 0.5, 2},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := StaggerOffsets(&c.s, 3)
			require.Len(t, got, len(c.want))

			for i := range c.want {
				require.InDelta(t, c.want[i], got[i], 1e-6, "i=%d", i)
			}
		})
	}

	got := StaggerOffsets(&Stagger{Each: 0.1, From: "random"}, 5)
	again := StaggerOffsets(&Stagger{Each: 0.1, From: "random"}, 5)
	require.Equal(t, got, again, "random stagger is deterministic")

	for _, f := range got {
		require.GreaterOrEqual(t, f, 0.0)
		require.LessOrEqual(t, f, 0.4+1e-6)
	}
	require.Nil(t, StaggerOffsets(nil, 3))
	require.Nil(t, StaggerOffsets(&Stagger{}, 0))
}

func TestMotionSpring(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(0)
	v.Kind = MotionSpringKind
	v.Spring = DefaultSpring()
	v.Overwrite = OverwriteNone

	tr := Track{Prop: PropX, N: 1, NKeys: 2, Values: []float32{0, 10}}
	m := Tween(o, []Track{tr}, &v)
	require.NotNil(t, m)
	require.InDelta(t, v.Spring.Settle(0, 10), m.Duration(), 1e-9)

	at := m.Duration()
	Tick(0)
	Tick(at * 0.5)
	require.Greater(t, o.V[0], float32(0))
	Tick(at)
	require.InDelta(t, 10, o.V[0], 0.5)
	require.False(t, Active())
}

func TestMotionOverwrite(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	interrupted := false
	v1 := linearVars(1)
	v1.Overwrite = OverwriteAuto
	v1.Events = EvMotionInterrupt
	v1.On = func(m *Motion, event int) {
		if event == EvMotionInterrupt {
			interrupted = true
		}
	}
	m1 := Tween(o, []Track{scalarTrack(PropX, 10)}, &v1)
	require.NotNil(t, m1)

	v2 := linearVars(1)
	v2.Overwrite = OverwriteAuto
	m2 := Tween(o, []Track{scalarTrack(PropX, 20)}, &v2)
	require.NotNil(t, m2)

	Tick(0)
	Tick(0.5)
	require.True(t, interrupted, "the new motion interrupts the old one")
	require.InDelta(t, 10, o.V[0], 1e-6, "the newer motion drives the property")
}

func TestAnimExit(t *testing.T) {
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

func TestAnimTickReentrantUpdateCallback(t *testing.T) {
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
}

type reentrantTarget struct{ testTarget }

func (o *reentrantTarget) SetAnimationValue(prop int, value []float32, unit int) {
	o.testTarget.SetAnimationValue(prop, value, unit)
	Tick(0.5)
}

func TestAnimTickReentrantTargetSet(t *testing.T) {
	resetAnimEngine()
	o := &reentrantTarget{}
	v := linearVars(1)
	require.NotNil(t, Tween(o, []Track{scalarTrack(PropX, 10)}, &v))
	runWithTimeout(t, func() {
		Tick(0)
		Tick(0.5)
	})
	require.InDelta(t, 5, o.V[0], 1e-6)
}
