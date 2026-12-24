// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAnimation_Setter(t *testing.T) {
	p := testPlayer()
	keys := []float64{0, 10, 0}
	preset := New[float64]().Keyframes(keys...).Duration(time.Second).Ease(Linear)

	keys[1] = 100

	var first, second float64

	preset.Setter(func(v float64) { first = v }).Play(p).Release()
	preset.Setter(func(v float64) { second = v }).Delay(250 * time.Millisecond).Play(p).Release()
	p.Tick(0)
	p.Tick(500 * time.Millisecond)
	require.InDelta(t, 10, first, 0)
	require.InDelta(t, 5, second, 0)
}

func TestAnimation_Bind(t *testing.T) {
	p := testPlayer()
	x := 2
	a := Bind(func() int { return x }, func(v int) { x = v }).To(10).Duration(time.Second).Ease(Linear)

	x = 6

	a.Play(p).Release()
	p.Tick(0)
	p.Tick(500 * time.Millisecond)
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
			p.Tick(0)
			p.Tick(500 * time.Millisecond)
			require.Equal(t, tc.want, x)
		})
	}
}

func TestAnimation_Key(t *testing.T) {
	t.Run("InterruptCancelsRestart", func(t *testing.T) {
		p := testPlayer()
		x := 0
		m := Value(&x).To(1).Play(p)

		defer m.Release()

		p.Tick(0)
		p.Tick(time.Second)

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
	p.Tick(0)
	p.Tick(500 * time.Millisecond)
	require.InDelta(t, 5, x, 0)

	Value(&x).To(1).Ease(Linear).Duration(time.Second).Play(p).Release()
	p.Tick(time.Second)
	require.InDelta(t, 3, x, 0)
	p.Tick(1500 * time.Millisecond)
	require.False(t, p.Active())
	require.InDelta(t, 1, x, 0)
}

func TestAnimation_At(t *testing.T) {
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
	p := testPlayer()
	x := 0.0
	Value(&x).Keyframes(0, 10, 0).Ease(Linear).Spline(CatmullRom).Duration(time.Second).Play(p).Release()
	p.Tick(0)
	p.Tick(250 * time.Millisecond)
	require.InDelta(t, 5.625, x, 1e-10)
}

func TestAnimation_Spring(t *testing.T) {
	p := testPlayer()
	x := 1e12
	m := Value(&x).To(x+1).Spring(500, 25).Play(p)

	defer m.Release()

	p.Tick(0)
	p.Tick(50 * time.Millisecond)
	require.Greater(t, x, 1e12)
	p.Tick(m.Duration())
	require.InDelta(t, 1e12+1, x, 0)
}

func TestAnimation_To(t *testing.T) {
	t.Run("DescendingHalf", func(t *testing.T) {
		p := testPlayer()
		x := 5
		Value(&x).To(0).Duration(time.Second).Ease(Linear).Play(p).Release()
		p.Tick(0)
		p.Tick(900 * time.Millisecond)
		require.Equal(t, 1, x)
	})

	t.Run("NearbyLargeIntegers", func(t *testing.T) {
		p := testPlayer()
		x := int64(1<<60 + 1)
		Value(&x).To(x + 2).Duration(time.Second).Ease(Linear).Play(p).Release()
		p.Tick(0)
		p.Tick(time.Second / 2)
		require.Equal(t, int64(1<<60+2), x)
	})

	p := testPlayer()

	var x uint64

	const end uint64 = 1<<63 + 13

	Value(&x).To(end).Duration(time.Second).Play(p).Release()
	p.Tick(0)
	p.Tick(time.Second)
	require.Equal(t, end, x)
}

func TestAnimation_Writer(t *testing.T) {
	p := testPlayer()
	x := 0
	m := Value(&x).Keyframes(0, 10, 0).Duration(time.Second).Play(p)

	defer m.Release()

	p.Tick(0)
	p.Tick(time.Second)

	x = 7

	m.Restart()
	require.Zero(t, x)

	x = 4

	m.Seek(0)
	require.Zero(t, x)
}

func TestMotion_Cancel(t *testing.T) {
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

	p.Tick(0)
	p.Tick(v.Duration)
	require.False(t, completed)
	require.False(t, p.Active())
}
