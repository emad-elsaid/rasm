//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

type testTarget struct {
	V [4]float32
}

func testTargetClass() *AnimClass {
	return &AnimClass{
		Get: func(obj any, prop int, value *[4]float32, unit *int) int {
			o := obj.(*testTarget)
			*value = o.V
			*unit = UnitNone
			if prop == PropColor || prop == PropBackgroundColor {
				return 4
			}
			return 1
		},
		Set: func(obj any, prop int, value []float32, n, unit int) {
			o := obj.(*testTarget)
			for i := 0; i < n; i++ {
				o.V[i] = value[i]
			}
		},
	}
}

func resetAnimEngine() {
	AnimExit()
	AnimSetTimeScale(1)
	AnimSetLagSmoothing(0, 0) // off: tests tick explicitly
	AnimSetReducedMotion(false)
	AnimSetHostClock(false)
	AnimSetClock(nil)
	AnimSetWake(nil, nil)
}

func linearVars(duration float64) MotionVars {
	v := MotionVarsDefault()
	v.Duration = duration
	v.Overwrite = OverwriteNone
	EaseParse("linear", &v.Ease)
	return v
}

func scalarTrack(prop int, from, to float32) Track {
	return Track{Prop: prop, N: 1, NKeys: 2, Values: []float32{from, to}}
}

func TestMotionProgression(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.NotNil(t, m)

	require.True(t, AnimTick(0), "the first tick only sets the clock")
	require.InDelta(t, 0, o.V[0], 1e-6)
	require.True(t, AnimTick(0.25))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.InDelta(t, 0.25, MotionProgress(m), 1e-6)
	require.True(t, AnimTick(0.5))
	require.InDelta(t, 5, o.V[0], 1e-6)
	require.False(t, AnimTick(1))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.False(t, AnimActive())
	require.False(t, MotionIsActive(m))
}

func TestMotionReverse(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.NotNil(t, m)

	AnimTick(0)
	AnimTick(0.5)
	require.InDelta(t, 5, o.V[0], 1e-6)

	MotionReverse(m)
	require.True(t, MotionReversed(m))
	require.False(t, AnimTick(1.0))
	require.InDelta(t, 0, o.V[0], 1e-6)
}

func TestMotionSeekClamps(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.NotNil(t, m)
	AnimTick(0)

	require.True(t, MotionSeek(m, 0.25))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.True(t, MotionSeek(m, -5))
	require.InDelta(t, 0, o.V[0], 1e-6)
	require.True(t, MotionSeek(m, 5))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.False(t, MotionSeek(m, math.NaN()))
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.Equal(t, 1.0, MotionTotalTime(m))
}

func TestMotionPauseResume(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	AnimTick(0)
	AnimTick(0.25)
	require.InDelta(t, 2.5, o.V[0], 1e-6)

	MotionPause(m)
	require.True(t, MotionPaused(m))
	AnimTick(0.5)
	require.InDelta(t, 2.5, o.V[0], 1e-6, "paused motions do not advance")
	MotionResume(m)
	require.False(t, MotionPaused(m))
	AnimTick(0.75)
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestMotionRestart(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	AnimTick(0)
	AnimTick(0.5)
	require.InDelta(t, 5, o.V[0], 1e-6)

	MotionRestart(m)
	require.InDelta(t, 0, o.V[0], 1e-6)
	AnimTick(0.75)
	require.InDelta(t, 2.5, o.V[0], 1e-6)
}

func TestMotionRepeatAndYoyo(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(0.5)
	v.Repeat = 1
	v.RepeatDelay = 0.25
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.NotNil(t, m)
	require.InDelta(t, 1.25, MotionTotalDuration(m), 1e-9)

	steps := []struct {
		now  float64
		want float32
	}{
		{0, 0}, {0.25, 5}, {0.5, 10}, {0.75, 0}, {1.0, 5}, {1.25, 10},
	}
	for _, s := range steps {
		AnimTick(s.now)
		require.InDelta(t, s.want, o.V[0], 1e-6, "t=%v", s.now)
	}

	// yoyo: every other iteration runs backwards
	resetAnimEngine()
	o = &testTarget{}
	v = linearVars(0.5)
	v.Repeat = 1
	v.Yoyo = true
	m = Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.NotNil(t, m)
	AnimTick(0)
	AnimTick(0.75)
	require.InDelta(t, 5, o.V[0], 1e-6)
	AnimTick(0.875)
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	AnimTick(1.0)
	require.InDelta(t, 0, o.V[0], 1e-6)
}

func TestMotionProgressAndTimeScale(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	AnimTick(0)
	AnimTick(0.5)
	require.InDelta(t, 5, o.V[0], 1e-6)

	require.True(t, MotionSetProgress(m, 0.25))
	require.InDelta(t, 2.5, o.V[0], 1e-6)
	require.InDelta(t, 0.25, MotionProgress(m), 1e-6)
	require.True(t, MotionSetTotalProgress(m, 0.75))
	require.InDelta(t, 7.5, o.V[0], 1e-6)

	resetAnimEngine()
	o = &testTarget{}
	v = linearVars(1)
	m = Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.True(t, MotionSetTimeScale(m, 2))
	require.Equal(t, 2.0, MotionTimeScale(m))
	AnimTick(0)
	AnimTick(0.25)
	require.InDelta(t, 5, o.V[0], 1e-6)
	require.False(t, MotionSetTimeScale(m, math.NaN()))
	require.Equal(t, 2.0, MotionTimeScale(m))
}

func TestMotionVelocity(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	AnimTick(0)
	AnimTick(0.5)
	require.InDelta(t, 10, MotionVelocity(m, PropX), 0.1)
	require.Zero(t, MotionVelocity(m, PropY))
}

func TestMotionCompleteAndKill(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	MotionComplete(m)
	require.InDelta(t, 10, o.V[0], 1e-6)
	require.True(t, MotionPaused(m))
	require.False(t, AnimActive())

	require.True(t, MotionSeek(m, 0.5))
	require.InDelta(t, 5, o.V[0], 1e-6)
	MotionKill(m)
	require.True(t, MotionSeek(m, 0.75))
	require.InDelta(t, 5, o.V[0], 1e-6, "a killed motion stays killed")
	require.False(t, AnimActive())
}

func TestAnimKillTarget(t *testing.T) {
	resetAnimEngine()
	ox := &testTarget{}
	oy := &testTarget{}
	cls := testTargetClass()
	v1 := linearVars(1)
	m1 := Tween(cls, ox, []Track{scalarTrack(PropX, 0, 10)}, &v1)
	v2 := linearVars(1)
	m2 := Tween(cls, oy, []Track{scalarTrack(PropX, 0, 10)}, &v2)
	require.NotNil(t, m1)
	require.NotNil(t, m2)

	AnimKillTarget(ox, PropX)
	AnimTick(0)
	AnimTick(0.5)
	require.InDelta(t, 0, ox.V[0], 1e-6)
	require.InDelta(t, 5, oy.V[0], 1e-6)
	require.True(t, AnimActive())

	AnimKillTarget(oy, -1)
	require.False(t, AnimActive())
}

func TestMotionInvalidTrack(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	freed := false
	v.Data = &struct{}{}
	v.FreeData = func(any) { freed = true }
	m := Tween(testTargetClass(), o, []Track{{Prop: PropX, N: 5, NKeys: 1, Values: []float32{1, 2, 3, 4, 5}}}, &v)
	require.Nil(t, m)
	require.True(t, freed)

	v = linearVars(1)
	m = Tween(testTargetClass(), o, []Track{{Prop: PropX, N: 1, NKeys: 1, Values: []float32{float32(math.NaN())}}}, &v)
	require.Nil(t, m)
}

func TestTrackInterpolation(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	tr := Track{Prop: PropX, N: 1, NKeys: 3, Values: []float32{0, 10, 0}, Times: []float32{0, 0.25, 1}}
	m := Tween(testTargetClass(), o, []Track{tr}, &v)
	require.NotNil(t, m)
	AnimTick(0)
	AnimTick(0.5)
	require.InDelta(t, 20.0/3.0, o.V[0], 1e-5)

	// per-segment eases
	resetAnimEngine()
	o = &testTarget{}
	v = linearVars(1)
	var lin Ease
	EaseParse("linear", &lin)
	tr = Track{Prop: PropX, N: 1, NKeys: 3, Values: []float32{0, 10, 0}, Eases: []Ease{lin, lin}}
	m = Tween(testTargetClass(), o, []Track{tr}, &v)
	require.NotNil(t, m)
	AnimTick(0)
	AnimTick(0.5)
	require.InDelta(t, 10, o.V[0], 1e-6)
	AnimTick(0.75)
	require.InDelta(t, 5, o.V[0], 1e-6)
}

func TestTrackCurrentRelativeAndFrom(t *testing.T) {
	// gsap.to: from the value the target has now
	resetAnimEngine()
	o := &testTarget{V: [4]float32{5}}
	v := linearVars(1)
	tr := Track{Prop: PropX, N: 1, NKeys: 1, Values: []float32{10}}
	m := Tween(testTargetClass(), o, []Track{tr}, &v)
	require.NotNil(t, m)
	AnimTick(0)
	AnimTick(0.5)
	require.InDelta(t, 7.5, o.V[0], 1e-6)

	// relative +=5
	resetAnimEngine()
	o = &testTarget{V: [4]float32{5}}
	v = linearVars(1)
	tr = Track{Prop: PropX, N: 1, NKeys: 1, Values: []float32{5}, Rel: []int8{1}}
	m = Tween(testTargetClass(), o, []Track{tr}, &v)
	require.NotNil(t, m)
	AnimTick(0)
	AnimTick(0.5)
	require.InDelta(t, 7.5, o.V[0], 1e-6)

	// gsap.from: start at the given value, end at the current one
	resetAnimEngine()
	o = &testTarget{V: [4]float32{10}}
	v = linearVars(1)
	tr = Track{Prop: PropX, N: 1, NKeys: 1, Values: []float32{0}, From: true}
	m = Tween(testTargetClass(), o, []Track{tr}, &v)
	require.NotNil(t, m)
	AnimTick(0)
	AnimTick(0.5)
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
	m := Tween(testTargetClass(), o, []Track{tr}, &v)
	require.NotNil(t, m)
	AnimTick(0)
	AnimTick(0.5)
	require.InDelta(t, 0.5, o.V[0], 1e-6)
	require.InDelta(t, 0, o.V[1], 1e-6)
	require.InDelta(t, 0.5, o.V[2], 1e-6)
	require.InDelta(t, 1, o.V[3], 1e-6)
}

func TestReducedMotionJump(t *testing.T) {
	resetAnimEngine()
	AnimSetReducedMotion(true)
	require.True(t, AnimReducedMotion())
	ol := &testTarget{}
	of := &testTarget{}
	cls := testTargetClass()
	v := linearVars(1)
	layout := Tween(cls, ol, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.NotNil(t, layout)
	v2 := linearVars(1)
	fade := Tween(cls, of, []Track{scalarTrack(PropOpacity, 0, 1)}, &v2)
	require.NotNil(t, fade)

	AnimTick(0)
	require.InDelta(t, 0, ol.V[0], 1e-6, "the first tick only sets the clock")
	AnimTick(0.01)
	require.InDelta(t, 10, ol.V[0], 1e-6, "layout jumps to its end")
	require.InDelta(t, 0.01, of.V[0], 1e-6, "opacity still animates")
	AnimTick(0.5)
	require.InDelta(t, 0.5, of.V[0], 1e-6)
}

func TestGlobalTimeScaleAndLag(t *testing.T) {
	resetAnimEngine()
	AnimSetTimeScale(0.5)
	o := &testTarget{}
	v := linearVars(1)
	require.NotNil(t, Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v))
	AnimTick(0)
	AnimTick(1.0)
	require.InDelta(t, 5, o.V[0], 1e-6)

	resetAnimEngine()
	AnimSetLagSmoothing(0.1, 0.05)
	o = &testTarget{}
	v = linearVars(1)
	require.NotNil(t, Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v))
	AnimTick(0)
	AnimTick(1.0)
	require.InDelta(t, 0.5, o.V[0], 1e-6, "a stall counts as the adjusted step")
}

func TestHostClockAndWake(t *testing.T) {
	resetAnimEngine()
	calls := 0
	AnimSetClock(func() float64 { calls++; return 10 })
	AnimSetHostClock(true)
	require.True(t, AnimHostClock())
	o := &testTarget{}
	v := linearVars(1)
	v.Paused = true
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.NotNil(t, m)
	require.Zero(t, calls, "a host clock means the engine does not read the kit's")

	resetAnimEngine()
	calls = 0
	AnimSetClock(func() float64 { calls++; return 10 })
	woke := 0
	AnimSetWake(func(any) { woke++ }, nil)
	o = &testTarget{}
	v = linearVars(1)
	v.Paused = true
	m = Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.Equal(t, 1, calls, "a motion started while frames stopped catches up")
	require.Zero(t, woke, "a paused motion does not wake the host")
	MotionPlay(m)
	require.Equal(t, 1, woke)
}

func TestTimelinePlacement(t *testing.T) {
	resetAnimEngine()
	tv := MotionVarsDefault()
	tv.Paused = true
	tl := Timeline(&tv)
	require.NotNil(t, tl)

	cls := testTargetClass()
	mk := func(d float64) *Motion {
		v := linearVars(d)
		v.Paused = true
		return Tween(cls, &testTarget{}, []Track{scalarTrack(PropX, 0, 1)}, &v)
	}
	c1 := mk(1)
	require.Equal(t, 0.0, TimelineAdd(tl, c1, ""))
	require.InDelta(t, 1.0, MotionDuration(tl), 1e-9)

	c2 := mk(2)
	require.Equal(t, 1.5, TimelineAdd(tl, c2, "1.5"))
	require.InDelta(t, 3.5, MotionDuration(tl), 1e-9)

	c3 := mk(0.5)
	require.Equal(t, 1.5, TimelineAdd(tl, c3, "<"))

	c4 := mk(0.5)
	require.Equal(t, 2.0, TimelineAdd(tl, c4, ">"))

	c5 := mk(0.5)
	require.Equal(t, 3.5+0.5, TimelineAdd(tl, c5, "+=0.5"))
	c6 := mk(0.5)
	require.Equal(t, 4.5-0.5, TimelineAdd(tl, c6, "-=0.5"))
	c7 := mk(0.5)
	require.InDelta(t, 4.5*0.5, TimelineAdd(tl, c7, "50%"), 1e-9)

	require.Equal(t, -1.0, TimelineAdd(tl, mk(0.5), "bad label"))
}

func TestTimelineLabelsAndCall(t *testing.T) {
	resetAnimEngine()
	tv := MotionVarsDefault()
	tv.Paused = true
	tl := Timeline(&tv)
	require.Equal(t, 1.0, TimelineLabel(tl, "mid", "1"))
	require.Equal(t, 1.0, TimelineLabelTime(tl, "mid"))
	require.Equal(t, -1.0, TimelineLabelTime(tl, "none"))

	cls := testTargetClass()
	v := linearVars(0.5)
	v.Paused = true
	c := Tween(cls, &testTarget{}, []Track{scalarTrack(PropX, 0, 1)}, &v)
	require.Equal(t, 1.0, TimelineAdd(tl, c, "mid"))
	v = linearVars(0.5)
	v.Paused = true
	c = Tween(cls, &testTarget{}, []Track{scalarTrack(PropX, 0, 1)}, &v)
	require.Equal(t, 1.5, TimelineAdd(tl, c, "mid+=0.5"))

	// a fresh label is made at the end when the whole position is valid
	before := MotionDuration(tl)
	v = linearVars(0.5)
	v.Paused = true
	c = Tween(cls, &testTarget{}, []Track{scalarTrack(PropX, 0, 1)}, &v)
	require.Equal(t, before, TimelineAdd(tl, c, "later"))
	require.Equal(t, before, TimelineLabelTime(tl, "later"))

	// timelines tick their children and fire calls when the playhead crosses them
	resetAnimEngine()
	tv = MotionVarsDefault()
	tl = Timeline(&tv)
	v = linearVars(1)
	v.Paused = true
	c = Tween(cls, &testTarget{V: [4]float32{0}}, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.Equal(t, 0.0, TimelineAdd(tl, c, "0"))
	fired := 0
	TimelineCall(tl, func(m *Motion, event int, data any) { fired++ }, nil, nil, "0.5")

	AnimTick(0)
	AnimTick(0.4)
	require.Zero(t, fired)
	AnimTick(0.6)
	require.Equal(t, 1, fired)
	AnimTick(0.7)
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
		{"ease", Stagger{Each: 1, Ease: Ease{Kind: EaseKindPower, Mode: EaseIn, P: [4]float32{2}}}, []float64{0, 0.5, 2}},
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
	v.Spring = SpringDefault()
	v.Overwrite = OverwriteNone
	tr := Track{Prop: PropX, N: 1, NKeys: 2, Values: []float32{0, 10}}
	m := Tween(testTargetClass(), o, []Track{tr}, &v)
	require.NotNil(t, m)
	require.InDelta(t, SpringSettle(&v.Spring, 0, 10), MotionDuration(m), 1e-9)

	at := MotionDuration(m)
	AnimTick(0)
	AnimTick(at * 0.5)
	require.Greater(t, o.V[0], float32(0))
	AnimTick(at)
	require.InDelta(t, 10, o.V[0], 0.5)
	require.False(t, AnimActive())
}

func TestMotionOverwrite(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	cls := testTargetClass()
	interrupted := false
	v1 := linearVars(1)
	v1.Overwrite = OverwriteAuto
	v1.Events = EvMotionInterrupt
	v1.On = func(m *Motion, event int, data any) {
		if event == EvMotionInterrupt {
			interrupted = true
		}
	}
	m1 := Tween(cls, o, []Track{scalarTrack(PropX, 0, 10)}, &v1)
	require.NotNil(t, m1)

	v2 := linearVars(1)
	v2.Overwrite = OverwriteAuto
	m2 := Tween(cls, o, []Track{scalarTrack(PropX, 0, 20)}, &v2)
	require.NotNil(t, m2)

	AnimTick(0)
	AnimTick(0.5)
	require.True(t, interrupted, "the new motion interrupts the old one")
	require.InDelta(t, 10, o.V[0], 1e-6, "the newer motion drives the property")
}

func TestAnimNodeClass(t *testing.T) {
	num := NewNode("number")
	num.Value = 3
	var val [4]float32
	unit := 0
	require.Equal(t, 1, AnimNode.Get(num, PropValue, &val, &unit))
	require.Equal(t, UnitNone, unit)
	require.InDelta(t, 3, val[0], 1e-6)
	AnimNode.Set(num, PropValue, []float32{7}, 1, UnitNone)
	require.InDelta(t, 7, num.Value, 1e-6)
	require.True(t, AnimNodeHas(num, PropValue, 1))
	require.False(t, AnimNodeHas(num, PropX, 1))

	n := NewNode("column")
	n.Color = [4]float32{0.1, 0.2, 0.3, 0.4}
	require.True(t, AnimNodeHas(n, PropColor, 4))
	require.True(t, AnimNodeHas(n, PropBackgroundColor, 4))
	require.False(t, AnimNodeHas(n, PropX, 4))
	var c [4]float32
	unit = 0
	require.Equal(t, 4, AnimNode.Get(n, PropBackgroundColor, &c, &unit))
	require.Equal(t, UnitColor, unit)
	require.Equal(t, n.Color, c)
	AnimNode.Set(n, PropBackgroundColor, []float32{0.5, 0.6, 0.7, 0.8}, 4, UnitColor)
	gb, ok := GetPropColor(n, "bg")
	require.True(t, ok)
	require.Equal(t, [4]float32{0.5, 0.6, 0.7, 0.8}, gb)
}

func TestAnimExit(t *testing.T) {
	resetAnimEngine()
	o := &testTarget{}
	v := linearVars(1)
	m := Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.NotNil(t, m)
	require.True(t, AnimActive())
	AnimExit()
	require.False(t, AnimActive())
	require.False(t, AnimTick(1))
	require.Equal(t, 0.0, MotionTotalTime(m))
}

func TestContextAnimatingIncludesMotions(t *testing.T) {
	resetAnimEngine()
	AnimSetHostClock(false)
	defer AnimSetHostClock(false)
	ctx := NewContext(NewNode("column"))
	o := &testTarget{}
	v := linearVars(1)
	Tween(testTargetClass(), o, []Track{scalarTrack(PropX, 0, 10)}, &v)
	require.True(t, ctx.Animating(), "an active tween keeps the host awake")
	AnimTick(0)
	AnimTick(1)
	AnimTick(1.01)
	require.False(t, ctx.Animating())
}

func TestAnimationsOffEnablesReducedMotion(t *testing.T) {
	defer SetAnimations(true)
	AnimSetReducedMotion(false)
	SetAnimations(false)
	require.True(t, AnimReducedMotion())
	require.False(t, ImageTick())
}

func pickerRig(t *testing.T) (*Context, *Node) {
	t.Helper()
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200
	return ctx, root
}

func TestPopoverBodySurvivesClose(t *testing.T) {
	ctx, root := pickerRig(t)
	pop := NewNode("popover")
	pop.X, pop.Y, pop.W, pop.H = 0, 0, 80, 24
	body := NewNode("column")
	keep := labelNode("survives")
	body.Add(keep)
	pop.Add(body)
	root.Add(pop)
	ctx.Layout()
	require.Equal(t, 1, pop.Class.Press(pop, &InputEvent{Inside: true}))
	require.Equal(t, 1, ctx.PopupCount())

	ctx.ClosePopups()
	require.Zero(t, ctx.PopupCount())
	require.Same(t, pop, body.Parent)
	require.Contains(t, body.Kids, keep)
}
