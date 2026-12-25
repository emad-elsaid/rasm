// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"strconv"
	"testing"
	"time"
)

func BenchmarkAnimation_At(b *testing.B) {
	for _, n := range []int{32, 128, 512} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				a := New[float32]()
				for i := range n {
					a = a.At(float64(i)/float64(n-1), float32(i))
				}
			}
		})
	}
}

func BenchmarkAnimation_Play(b *testing.B) {
	b.Run("TimedReplay", func(b *testing.B) {
		p := NewPlayer()
		a := Setter(func(float32) {})

		for i := range 512 {
			a = a.At(float64(i)/511, float32(i))
		}

		for b.Loop() {
			m := a.Play(p)
			m.Cancel()
			m.Release()
		}
	})

	benchmarkPlayback(b)
	b.Run("ReplaceTimeline", benchmarkReplacement)
	b.Run("Startup", benchmarkStartup)
}

func benchmarkPlayback(b *testing.B) {
	b.Helper()

	for _, kind := range []string{"Tween", "Velocity", "Spring", "Inertia"} {
		b.Run(kind, func(b *testing.B) {
			p := NewPlayer()
			v := DefaultMotionVars()

			v.Repeat = -1
			v.Duration = time.Second

			switch kind {
			case "Spring":
				v.Kind = MotionSpringKind
				v.Spring.Stiffness, v.Spring.Damping = 500, 25
			case "Inertia":
				v.Kind = MotionInertiaKind
				v.Inertia = DefaultInertia(100)
			}

			preset := New[float32]().Keyframes(0, 100).Options(v)
			if kind == "Velocity" {
				m := preset.Setter(func(float32) {}).Play(p)
				defer m.Release()

				m.SetProgress(0.25)

				for b.Loop() {
					m.Velocity()
				}

				return
			}

			var values [1000]float32

			for i := range values {
				preset.Setter(func(x float32) { values[i] = x }).Key(&values[i]).Play(p.For(&values[i])).Release()
			}

			p.Tick(0)

			now := time.Millisecond
			p.Tick(now)

			for b.Loop() {
				now += time.Millisecond
				p.Tick(now)
			}
		})
	}
}

func benchmarkStartup(b *testing.B) {
	p := NewPlayer()
	preset := New[float32]().Keyframes(0, 100).Duration(time.Second).Repeat(-1)

	var (
		x   float32
		now time.Duration
	)

	set := func(v float32) { x = v }

	p.Tick(0)
	b.ReportAllocs()

	for b.Loop() {
		m := preset.Setter(set).Key(&x).Play(p.For(&x))

		now += time.Millisecond
		p.Tick(now)
		m.Cancel()
		m.Release()
	}
}

func benchmarkReplacement(b *testing.B) {
	preset := New[float32]().Keyframes(0, 100).Duration(time.Second).Repeat(-1)

	var values [1000]float32

	for b.Loop() {
		b.StopTimer()

		p := NewPlayer()
		tl := p.Timeline(nil)
		start := func(i int) *Motion {
			return preset.Setter(func(x float32) { values[i] = x }).Key(&values[i]).Play(p.For(&values[i]))
		}

		for i := range values {
			m := start(i)
			tl.Add(m, "0")
			m.Release()
		}

		p.Tick(0)
		p.Tick(time.Millisecond)
		b.StartTimer()

		for i := range values {
			start(i).Release()
		}

		b.StopTimer()
		tl.Release()
		b.StartTimer()
	}
}
