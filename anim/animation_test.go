// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAnimation_Setter(t *testing.T) {
	t.Run("NilClock", func(t *testing.T) {
		cleanups := 0
		v := DefaultMotionVars()

		v.Cleanup = func() { cleanups++ }

		preset := Setter(func(int) {}).To(1).Options(v)
		require.Nil(t, preset.Play(nil))
		require.Equal(t, 1, cleanups)
	})

	p := testPlayer()
	keys := []float64{0, 10, 0}
	preset := New[float64]().Keyframes(keys...).Duration(time.Second).Ease(Linear)

	keys[1] = 100

	var first, second float64

	preset.Setter(func(v float64) { first = v }).Play(p).Release()
	preset.Setter(func(v float64) { second = v }).Delay(250 * time.Millisecond).Play(p).Release()
	p.Tick(tickTime(0))
	p.Tick(tickTime(500 * time.Millisecond))
	require.InDelta(t, 10, first, 0)
	require.InDelta(t, 5, second, 0)
}

func TestAnimation_Bind(t *testing.T) {
	p := testPlayer()
	x := 2
	a := Bind(func() int { return x }, func(v int) { x = v }).To(10).Duration(time.Second).Ease(Linear)

	x = 6

	a.Play(p).Release()
	p.Tick(tickTime(0))
	p.Tick(tickTime(500 * time.Millisecond))
	require.Equal(t, 8, x)
}

func TestValue(t *testing.T) {
	type count int16

	for _, tc := range []struct {
		name           string
		from, to, want count
	}{
		{"round up", 0, 7, 4},
		{"round down", 0, -7, -4},
		{"cross zero", -2, 1, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := testPlayer()
			x := tc.from
			Value(&x).To(tc.to).Duration(time.Second).Ease(Linear).Play(p).Release()
			p.Tick(tickTime(0))
			p.Tick(tickTime(500 * time.Millisecond))
			require.Equal(t, tc.want, x)
		})
	}
}

func TestAnimation_Key(t *testing.T) {
	t.Run("ReplaceWhileSampling", func(t *testing.T) {
		p := testPlayer()
		x := 0.0
		curve := EaseFunc(func(u float32) float32 {
			if u > 0 {
				Value(&x).To(42).Duration(0).Play(p).Release()
			}

			return u
		})
		Value(&x).To(10).Ease(curve).Play(p).Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Millisecond))
		require.InDelta(t, 42, x, 0)
	})

	for _, tc := range []struct {
		name   string
		spring bool
	}{
		{"tween", false}, {"spring", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := testPlayer()
			x := 0.0
			cleanups, samples := 0, 0
			v := DefaultMotionVars()

			v.Cleanup = func() { cleanups++ }

			armed := false
			curve := EaseFunc(func(u float32) float32 {
				if armed {
					samples++

					p.CancelOwner(&x)
				}

				return u
			})
			Value(&x).To(10).Options(v).Ease(curve).Play(p.For(&x)).Release()
			p.Tick(tickTime(0))
			p.Tick(tickTime(time.Millisecond))

			armed = true

			next := Value(&x).To(20)

			if tc.spring {
				next = next.Spring(500, 25)
			}

			next.Play(p).Release()
			require.Equal(t, 1, cleanups)
			require.Equal(t, tc.spring, samples > 0)
		})
	}

	t.Run("InterruptCancelsRestart", func(t *testing.T) {
		p := testPlayer()
		x := 0
		m := Value(&x).To(1).Play(p)

		defer m.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))

		v := DefaultMotionVars()

		v.Events = EvMotionInterrupt
		v.On = func(*Motion, int) { m.Cancel() }
		Value(&x).To(2).Options(v).Play(p).Release()
		m.Restart()
		require.False(t, p.Active())
	})

	p := testPlayer()
	x := 0.0
	Value(&x).To(10).Ease(Linear).Duration(time.Second).Repeat(-1).Play(p).Release()
	p.Tick(tickTime(0))
	p.Tick(tickTime(500 * time.Millisecond))
	require.InDelta(t, 5, x, 0)

	Value(&x).To(1).Ease(Linear).Duration(time.Second).Play(p).Release()
	p.Tick(tickTime(time.Second))
	require.InDelta(t, 3, x, 0)
	p.Tick(tickTime(1500 * time.Millisecond))
	require.False(t, p.Active())
	require.InDelta(t, 1, x, 0)
}

func TestAnimation_At(t *testing.T) {
	t.Run("ReplaceInvalidPreset", func(t *testing.T) {
		x := 0.0
		p := testPlayer()
		bad := Value(&x).At(0, math.NaN()).At(1, 5).Segments(nil)
		require.Nil(t, bad.Keyframes(0, 5).Play(p))
		require.Nil(t, bad.Segments(Linear).Play(p))

		m := bad.Keyframes(0, 5).Segments(Linear).Play(p)
		require.NotNil(t, m)

		defer m.Release()

		m.SetProgress(0.5)
		require.InDelta(t, 2.5, x, 0)
	})

	t.Run("IndependentBranches", func(t *testing.T) {
		p := testPlayer()
		base := New[int]().At(0, 0).At(0.5, 2)
		a, b := base.At(1, 4), base.At(1, 8)

		var x, y int

		a.Setter(func(v int) { x = v }).Play(p).Release()
		b.Setter(func(v int) { y = v }).Play(p).Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second))
		require.Equal(t, 4, x)
		require.Equal(t, 8, y)
	})

	for _, tc := range []struct {
		name   string
		middle float64
	}{
		{"duplicate", 0},
		{"decreasing", 1.1},
		{"nonfinite", math.NaN()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := testPlayer()
			x := 7
			require.Nil(t, Value(&x).At(0, 0).At(tc.middle, 3).At(1, 0).Play(p))
			require.False(t, p.Active())
			require.Equal(t, 7, x)
		})
	}
}

func TestAnimation_Spline(t *testing.T) {
	t.Run("CrossingFloatPrecisionBoundary", func(t *testing.T) {
		const start int64 = 1<<52 - 1

		var x int64

		m := Value(&x).Keyframes(start, start+3).Ease(Linear).Spline(CatmullRom).Play(testPlayer())

		defer m.Release()

		m.SetProgress(0.5)
		require.Equal(t, start+2, x)
	})

	t.Run("LargeFloat", func(t *testing.T) {
		x := 0.0
		m := Value(&x).Keyframes(0, 1e308, 0).Ease(Linear).Spline(CatmullRom).Play(testPlayer())

		defer m.Release()

		m.SetProgress(0.25)
		require.InDelta(t, 0.5625, x/1e308, 1e-12)
	})

	t.Run("ExactIntegerKeys", func(t *testing.T) {
		const start int64 = 1<<60 + 1

		var x int64

		m := Value(&x).Keyframes(start, start+2, start+4).Ease(Linear).Spline(CatmullRom).Play(testPlayer())
		defer m.Release()

		m.Seek(0)
		require.Equal(t, start, x)
		m.SetProgress(0.25)
		require.Equal(t, start+1, x)
		m.SetProgress(0.5)
		require.Equal(t, start+2, x)
	})

	p := testPlayer()
	x := 0.0
	Value(&x).Keyframes(0, 10, 0).Ease(Linear).Spline(CatmullRom).Duration(time.Second).Play(p).Release()
	p.Tick(tickTime(0))
	p.Tick(tickTime(250 * time.Millisecond))
	require.InDelta(t, 5.625, x, 1e-10)
}

func TestAnimation_Physics(t *testing.T) {
	t.Run("ReentrantInheritance", func(t *testing.T) {
		p := testPlayer()
		x := 0.0

		var nested *Motion

		inside := false
		curve := EaseFunc(func(u float32) float32 {
			require.False(t, inside)

			if nested == nil {
				inside = true
				nested = Value(&x).To(20).Spring(500, 25).Play(p)
				inside = false
			}

			return u
		})
		Value(&x).To(10).Ease(curve).Play(p).Release()

		outer := Value(&x).To(30).Spring(500, 25).Play(p)

		defer nested.Release()

		require.Nil(t, outer)
		require.True(t, nested.Active())
	})

	t.Run("InvalidExplicitVelocity", func(t *testing.T) {
		p := testPlayer()
		x := 0.0
		Value(&x).To(100).Duration(time.Second).Ease(Linear).Play(p).Release()

		v := DefaultMotionVars()

		v.Spring.Velocity = float32(math.NaN())

		m := Value(&x).To(10).Options(v).Spring(500, 25).Play(p)

		defer m.Release()

		require.Zero(t, m.Velocity())
	})

	t.Run("OverflowingInertiaKeepsDriver", func(t *testing.T) {
		p := testPlayer()
		x := 0.0
		m := Value(&x).To(1e308).Duration(time.Second).Ease(Linear).Play(p)

		defer m.Release()

		v := DefaultMotionVars()

		v.Kind = MotionInertiaKind
		v.Inertia.TimeConstant = 2 * time.Second

		cleaned := false

		v.Cleanup = func() { cleaned = true }

		next := Value(&x).To(0).Options(v).Play(p)
		require.Nil(t, next)
		require.True(t, cleaned)
		require.True(t, m.Active())
		m.Seek(time.Nanosecond)
		require.InDelta(t, 1e299, x, 1e290)
		p.CancelKey(&x)
		require.False(t, m.Active())
	})

	t.Run("ShortDecayWithLargeVelocity", func(t *testing.T) {
		p := testPlayer()
		x := 0.0
		m := Value(&x).To(1e308).Duration(time.Second).Ease(Linear).Play(p)

		defer m.Release()

		v := DefaultMotionVars()

		v.Kind = MotionInertiaKind
		v.Inertia.Power = 2
		v.Inertia.TimeConstant = time.Millisecond

		next := Value(&x).To(0).Options(v).Play(p)
		require.NotNil(t, next)

		defer next.Release()

		require.False(t, m.Active())
		next.Seek(time.Millisecond)
		require.InEpsilon(t, 2e305*(1-1/math.E), x, 1e-12)

		retarget := Value(&x).To(0).Options(v).Play(p)
		require.NotNil(t, retarget)

		defer retarget.Release()

		retarget.SetProgress(1)
		require.InEpsilon(t, 2e305*(1+1/math.E), x, 1e-12)
	})

	t.Run("LargeTweenToInertia", func(t *testing.T) {
		p := testPlayer()
		x := 0.0
		m := Value(&x).To(1e308).Duration(time.Second / 2).Ease(Linear).Play(p)

		defer m.Release()

		m.SetTimeScale(0.5)

		v := DefaultMotionVars()

		v.Kind = MotionInertiaKind
		v.Inertia.TimeConstant = time.Second

		next := Value(&x).To(0).Options(v).Play(p)

		defer next.Release()

		require.InDelta(t, 710, next.Duration().Seconds(), 1)
	})

	for _, tc := range []struct {
		name  string
		kind  int
		scale float64
	}{
		{"FastSpring", MotionSpringKind, 2},
		{"SlowInertia", MotionInertiaKind, 0.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := testPlayer()
			x := 0.0
			Value(&x).To(100).Duration(time.Second).Ease(Linear).Play(p).Release()
			p.Tick(tickTime(0))
			p.Tick(tickTime(time.Second / 2))

			v := DefaultMotionVars()

			v.Kind, v.TimeScale = tc.kind, tc.scale

			m := Value(&x).To(200).Options(v).Play(p)

			defer m.Release()

			require.InDelta(t, 100, m.Velocity(), 0.001)
		})
	}

	t.Run("EarlyBoundCrossing", func(t *testing.T) {
		v := DefaultMotionVars()

		v.Kind = MotionInertiaKind
		v.Inertia = DefaultInertia(1e8)
		v.Inertia.TimeConstant = 1e9 * time.Second
		v.Inertia.Min, v.Inertia.Max = 0, 5

		x := 0.0
		m := Value(&x).To(0).Options(v).Play(testPlayer())

		defer m.Release()

		m.Seek(time.Nanosecond)
		require.InDelta(t, 0.1, x, 1e-8)
	})

	t.Run("ImmediateBounceVelocity", func(t *testing.T) {
		v := DefaultMotionVars()

		v.Kind = MotionInertiaKind
		v.Inertia = DefaultInertia(100)
		v.Inertia.TimeConstant = time.Millisecond
		v.Inertia.Min, v.Inertia.Max = -10, 0

		x := 0.0
		m := Value(&x).To(0).Options(v).Play(testPlayer())

		defer m.Release()

		require.InDelta(t, 100, m.Velocity(), 0.001)
	})

	t.Run("LargeFiniteInertia", func(t *testing.T) {
		v := DefaultMotionVars()

		v.Kind = MotionInertiaKind
		v.Inertia = DefaultInertia(2e38)
		v.Inertia.TimeConstant = 2 * time.Second

		x := 0.0
		m := Value(&x).To(0).Options(v).Play(testPlayer())

		defer m.Release()

		require.InDelta(t, 2e38, m.Velocity(), 1e32)
		m.Seek(time.Millisecond)
		require.InDelta(t, 2e35, x, 1e32)
	})

	t.Run("InitialVelocity", func(t *testing.T) {
		v := DefaultMotionVars()

		v.Kind = MotionInertiaKind
		v.Inertia = DefaultInertia(100)

		x := 0.0
		m := Value(&x).To(0).Options(v).Play(testPlayer())

		defer m.Release()

		require.InDelta(t, 100, m.Velocity(), 0.001)
		m.Seek(time.Millisecond)
		require.InDelta(t, 0.1, x, 0.001)
	})

	t.Run("StationaryOutsideBounds", func(t *testing.T) {
		v := DefaultMotionVars()

		v.Kind = MotionInertiaKind
		v.Inertia = DefaultInertia(0)
		v.Inertia.Min, v.Inertia.Max = 90, 110

		x := 200.0
		m := Value(&x).To(0).Options(v).Play(testPlayer())

		defer m.Release()

		m.Complete()
		require.InDelta(t, 110, x, 0)
	})

	t.Run("InertiaAtLargeOffset", func(t *testing.T) {
		v := DefaultMotionVars()

		v.Kind = MotionInertiaKind
		v.Inertia = DefaultInertia(100)

		x := 1e12
		m := Value(&x).To(0).Options(v).Play(testPlayer())

		defer m.Release()

		m.Seek(100 * time.Millisecond)
		require.InDelta(t, 32.5*(1-math.Exp(-100.0/325)), x-1e12, 0.001)
	})

	t.Run("AbsoluteInertiaBounds", func(t *testing.T) {
		v := DefaultMotionVars()

		v.Kind = MotionInertiaKind
		v.Inertia = DefaultInertia(100)
		v.Inertia.Min, v.Inertia.Max = 90, 110

		x := 100.0
		m := Value(&x).To(0).Options(v).Play(testPlayer())

		defer m.Release()

		m.Complete()
		require.InDelta(t, 110, x, 0.5)

		x = 1e12

		far := Value(&x).To(0).Options(v).Play(testPlayer())

		defer far.Release()

		far.Complete()
		require.InDelta(t, 110, x, 0.5)
	})
}

func TestAnimation_Spring(t *testing.T) {
	t.Run("UnrepresentableSpan", func(t *testing.T) {
		x := -1e308
		m := Value(&x).To(1e308).Spring(500, 25).Play(testPlayer())
		require.Nil(t, m)
		require.InDelta(t, -1e308, x, 0)
	})

	t.Run("ScaledExtremeRetarget", func(t *testing.T) {
		p := testPlayer()
		x := 0.0
		m := Value(&x).To(1e308).Spring(500, 25).Play(p)

		defer m.Release()

		m.SetTimeScale(0.1)
		m.Seek(50 * time.Millisecond)

		before := x
		next := Value(&x).To(before).Spring(500, 25).Play(p)

		defer next.Release()

		next.Seek(time.Millisecond)
		require.Greater(t, x, before)
	})

	t.Run("LargeFloatRetarget", func(t *testing.T) {
		p := testPlayer()
		x := 0.0
		m := Value(&x).To(1e40).Spring(500, 25).Play(p)

		defer m.Release()

		m.Seek(50 * time.Millisecond)

		before := x
		next := Value(&x).To(0).Spring(500, 25).Play(p)

		defer next.Release()

		require.Positive(t, next.Duration())
		require.True(t, isFinite32(next.Velocity()))
		next.Seek(time.Millisecond)
		require.Greater(t, x, before)
	})

	for _, target := range []float64{1e40, 1e308} {
		t.Run("LargeFloatDisplacement", func(t *testing.T) {
			x := 0.0
			m := Value(&x).To(target).Spring(500, 25).Play(testPlayer())

			defer m.Release()

			require.Positive(t, m.Duration())
			require.Zero(t, x)
			m.Seek(50 * time.Millisecond)
			require.Greater(t, x, 0.0)
			require.Less(t, x, target)
			m.Complete()
			require.InDelta(t, target, x, 0)
		})
	}

	t.Run("LargeInteger", func(t *testing.T) {
		p := testPlayer()

		const start int64 = 1<<60 + 1

		x := start
		m := Value(&x).To(start+100).Spring(500, 25).Play(p)

		defer m.Release()

		require.Positive(t, m.Duration())
		m.Seek(50 * time.Millisecond)
		require.Greater(t, x, start)
		require.Less(t, x, start+100)
		m.Complete()
		require.Equal(t, start+100, x)
	})

	p := testPlayer()
	x := 1e12
	m := Value(&x).To(x+1).Spring(500, 25).Play(p)

	defer m.Release()

	p.Tick(tickTime(0))
	p.Tick(tickTime(50 * time.Millisecond))
	require.Greater(t, x, 1e12)
	p.Tick(tickTime(m.Duration()))
	require.InDelta(t, 1e12+1, x, 0)
}

func TestAnimation_To(t *testing.T) {
	t.Run("RationalKeys", func(t *testing.T) {
		for _, tc := range []struct {
			from, to  float64
			end, want int64
			dur, at   time.Duration
		}{
			{4.0 / 256, 159.0 / 256, 1125899906842628, 900719925474102, time.Second + 2, time.Second/2 + 1},
			{0, 1.0 / 3, 80, 62, time.Second, 256250 * time.Microsecond},
			{3.0 / 256, 155.0 / 256, 76, 63, time.Second + 2, time.Second/2 + 1},
			{0, 1.0 / 3, 50, 5, time.Second, 30 * time.Millisecond},
			{3.0 / 256, 183.0 / 256, 18, 13, time.Second + 2, time.Second/2 + 1},
			{1.0 / 256, 255.0 / 256, 1, 1, time.Second + 2, time.Second/2 + 1},
			{1.0 / 256, 255.0 / 256, 1, 1, 10*time.Second + 2, 5*time.Second + 1},
			{0, .14, 1, 1, 100 * time.Millisecond, 7 * time.Millisecond},
			{.125, .875, 3, 1, 12, 3},
			{.125, .875, 3, 1, time.Second + 4, time.Second/4 + 1},
			{0, .100000002, 9, 8, time.Second, 83333335},
			{0, .100000004, 13, 8, 100 * time.Millisecond, 5769231},
			{.123456789, .5, 100, 100, 1 << 60, (1 << 59) - 1},
		} {
			var x int64

			a := Value(&x).At(0, 0)

			if tc.from > 0 {
				a = a.At(tc.from, 0)
			}

			m := a.At(tc.to, tc.end).At(1, tc.end).Duration(tc.dur).Ease(Linear).Play(testPlayer())
			m.Seek(tc.at)
			m.Release()
			require.Equal(t, tc.want, x, "%+v", tc)
		}
	})

	t.Run("LongDuration", func(t *testing.T) {
		const end = int64(1 << 62)

		var y int64

		a := Value(&y).Duration(1 << 55)

		for _, preset := range []Animation[int64]{a.Keyframes(0, end, end), a.At(0, 0).At(.5, end).At(1, end)} {
			m := preset.Segments(EaseOut, Linear).Play(testPlayer())
			m.Seek((1 << 54) - 1)
			m.Release()
			require.Equal(t, end, y)

			y = 0
			m = preset.Segments(Linear, EaseOut).Play(testPlayer())
			m.Seek((1 << 54) - 1)
			m.Release()
			require.Equal(t, end-256, y)

			y = 0
		}

		const dur = time.Duration(1 << 60)

		var x int64

		m := Value(&x).To(int64(dur)).Duration(dur).Ease(Linear).Play(testPlayer())

		defer m.Release()

		m.Seek(dur - 1)
		require.Equal(t, int64(dur-1), x)

		x = 0

		keys := Value(&x).At(0, 0).At(.5, int64(dur/2)).At(1, int64(dur))
		n := keys.Duration(dur).Ease(Linear).Play(testPlayer())

		defer n.Release()

		n.Seek(dur - 1)
		require.Equal(t, int64(dur-1), x)

		n.Seek(dur/2 - 1)
		require.Equal(t, int64(dur/2-1), x)
	})

	t.Run("LargeSpanBelowHalf", func(t *testing.T) {
		x := int64(1 << 60)
		m := Value(&x).To(x + 2251799813685251).Duration(time.Second).Ease(Linear).Play(testPlayer())

		defer m.Release()

		m.Seek(400 * time.Millisecond)
		require.Equal(t, int64(1153822224532321076), x)
	})
	t.Run("UnevenHalf", func(t *testing.T) {
		x := 0
		m := Value(&x).At(0, 0).At(.1, 100).At(.4, 106).At(1, 110).Duration(time.Second).Ease(Linear).Play(testPlayer())

		defer m.Release()

		m.Seek(275 * time.Millisecond)
		require.Equal(t, 104, x)
	})

	t.Run("TranslatedKeyframes", func(t *testing.T) {
		for _, start := range []int64{0, 1<<60 + 1} {
			x := start
			m := Value(&x).Keyframes(start, start+10, start+20).Duration(time.Second).Ease(Linear).Play(testPlayer())
			m.Seek(575 * time.Millisecond)
			m.Release()
			require.Equal(t, start+12, x)

			a := Value(&x).Duration(time.Second).Ease(Linear)
			for _, preset := range []Animation[int64]{a.Keyframes(start, start+25, start+50), a.At(0, start).At(.5, start+25).At(1, start+50)} {
				m = preset.Play(testPlayer())
				m.Seek(830 * time.Millisecond)
				m.Release()
				require.Equal(t, start+42, x)
			}
		}
	})

	for _, tc := range []struct {
		name           string
		from, to, want float64
		u              float32
	}{
		{"Overshoot", 1e308, 1.1e308, 1.2, 2},
		{"Undershoot", 1.1e308, 1e308, 1.2, -1},
		{"WideOvershoot", -1e308, 1e308, 1.5, 1.25},
		{"NearLimit", 0x1.0000000000003p+1023, 0x1.2aaaaaaaaaaacp+972, -math.MaxFloat64 / 1e308, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := tc.from
			curve := EaseFunc(func(float32) float32 { return tc.u })
			m := Value(&x).To(tc.to).Ease(curve).Play(testPlayer())

			defer m.Release()

			m.SetProgress(0.5)
			require.InDelta(t, tc.want, x/1e308, 1e-14)
		})
	}

	t.Run("FullSignedRange", func(t *testing.T) {
		x := int64(math.MinInt64)
		m := Value(&x).To(math.MaxInt64).Ease(Linear).Play(testPlayer())

		defer m.Release()

		m.SetProgress(0.5)
		require.Equal(t, int64(-1), x)
	})

	t.Run("DescendingHalf", func(t *testing.T) {
		p := testPlayer()
		x := 5
		Value(&x).To(0).Duration(time.Second).Ease(Linear).Play(p).Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(900 * time.Millisecond))
		require.Equal(t, 1, x)
	})

	t.Run("NearbyLargeIntegers", func(t *testing.T) {
		p := testPlayer()
		x := int64(1<<60 + 1)
		Value(&x).To(x + 2).Duration(time.Second).Ease(Linear).Play(p).Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(time.Second / 2))
		require.Equal(t, int64(1<<60+2), x)
	})

	p := testPlayer()

	var x uint64

	const end uint64 = 1<<63 + 13

	Value(&x).To(end).Duration(time.Second).Play(p).Release()
	p.Tick(tickTime(0))
	p.Tick(tickTime(time.Second))
	require.Equal(t, end, x)
}

func TestNumericTrack_Write(t *testing.T) {
	for _, name := range []string{"wiggle(4)", "slow(0.7,0.7,1)"} {
		t.Run(name, func(t *testing.T) {
			e, ok := ParseEase(name)
			require.True(t, ok)

			x := 0.0
			m := Value(&x).To(100).Duration(time.Second).Ease(e).Play(testPlayer())

			defer m.Release()

			m.Seek(999 * time.Millisecond)
			m.Seek(time.Second)
			require.Zero(t, x)
		})
	}

	t.Run("FinalSegment", func(t *testing.T) {
		x := 0
		last := EaseFunc(func(float32) float32 { return 0.25 })
		m := Value(&x).Keyframes(0, 20, 100).Segments(Linear, last).Duration(time.Second).Play(testPlayer())

		defer m.Release()

		m.Seek(time.Second)
		require.Equal(t, 40, x)
	})

	t.Run("LinearRounding", func(t *testing.T) {
		linear, ok := ParseEase("linear")
		require.True(t, ok)

		var x int64

		a := Value(&x).Duration(time.Second)
		mode := Linear
		v := DefaultMotionVars()

		v.Duration, v.Ease = time.Second, linear

		for _, preset := range []Animation[int64]{
			a.Ease(Linear), a.Ease(EaseAsIs), a.Ease(linear), a.Segments(Linear), a.Segments(linear),
			a.Options(v), a.Ease(&linear), a.Segments(&mode),
		} {
			for _, start := range []int64{10, 0, 1<<60 + 1} {
				m := preset.From(start).To(start + 5).Play(testPlayer())
				m.Seek(700 * time.Millisecond)
				m.Release()
				require.Equal(t, start+4, x)

				m = preset.From(start).To(start + 50).Play(testPlayer())
				m.Seek(290 * time.Millisecond)
				m.Release()
				require.Equal(t, start+15, x)
			}
		}
	})

	t.Run("RestartDuringEasing", func(t *testing.T) {
		p := testPlayer()
		x := 0.0

		var m *Motion

		curve := EaseFunc(func(u float32) float32 {
			if u > 0 {
				m.Restart()
			}

			return u
		})

		m = Value(&x).To(10).Duration(time.Second).Ease(curve).Play(p)

		defer m.Release()

		p.Tick(tickTime(0))
		p.Tick(tickTime(250 * time.Millisecond))
		require.Zero(t, m.TotalTime())
		require.Zero(t, x)
	})

	t.Run("ConstantFloat", func(t *testing.T) {
		p := testPlayer()
		writes := 0
		set := func(float64) { writes++ }
		Setter(set).From(1e12).To(1e12).Ease(Linear).Duration(time.Second).Play(p).Release()
		p.Tick(tickTime(0))
		p.Tick(tickTime(70 * time.Millisecond))
		p.Tick(tickTime(time.Second))
		require.Equal(t, 1, writes)
	})

	t.Run("StepsStart", func(t *testing.T) {
		e, ok := ParseEase("steps(4, start)")
		require.True(t, ok)

		x := 0.0
		m := Value(&x).To(10).Ease(e).Play(testPlayer())

		defer m.Release()

		m.Seek(0)
		require.InDelta(t, 2.5, x, 0)
	})

	p := testPlayer()
	x := 0
	m := Value(&x).Keyframes(0, 10, 0).Duration(time.Second).Play(p)

	defer m.Release()

	p.Tick(tickTime(0))
	p.Tick(tickTime(time.Second))

	x = 7

	m.Restart()
	require.Zero(t, x)

	x = 4

	m.Seek(0)
	require.Zero(t, x)
}

func TestNumericTrack_Shift(t *testing.T) {
	track := numericTrack[int64]{lo: math.MinInt64, hi: math.MaxInt64}

	for _, origin := range []int64{1 << 60, -1 << 60} {
		t.Run(strconv.FormatInt(origin, 10), func(t *testing.T) {
			delta := math.Copysign(0.5, -float64(origin))
			require.Equal(t, origin, track.shift(origin, delta))
		})
	}
}

func TestMotion_Cancel(t *testing.T) {
	t.Run("CleanupCancelsNextSibling", func(t *testing.T) {
		p := testPlayer()
		tl := p.Timeline(nil)

		defer tl.Release()

		var a, b, c int

		second := Value(&b).To(2).Play(p)

		defer second.Release()

		v := DefaultMotionVars()

		v.Cleanup = second.Cancel

		first := Value(&a).To(1).Options(v).Play(p)
		last := Value(&c).To(3).Play(p)

		defer last.Release()

		tl.Add(first, "0")
		tl.Add(second, "0")
		tl.Add(last, "0")
		first.Release()
		tl.Cancel()
		last.Complete()
		require.Zero(t, c)
	})

	p := testPlayer()

	var (
		m         *Motion
		completed bool
	)

	v := DefaultMotionVars()

	v.Events = EvMotionComplete
	v.On = func(*Motion, int) { completed = true }
	m = Setter(func(x int) {
		if x == 10 {
			m.Cancel()
		}
	}).To(10).Options(v).Play(p)

	defer m.Release()

	p.Tick(tickTime(0))
	p.Tick(tickTime(v.Duration))
	require.False(t, completed)
	require.False(t, p.Active())
}
