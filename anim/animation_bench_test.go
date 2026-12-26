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
	b.Run("Startup", benchmarkStartup)
	b.Run("NestedReverse", func(b *testing.B) {
		p := NewPlayer()
		outer, inner := p.Timeline(nil), p.Timeline(nil)

		defer outer.Release()
		defer inner.Release()

		v := DefaultMotionVars()

		v.Reversed, v.Repeat = true, -1

		child := Setter(func(float32) {}).To(1).Options(v).Play(p)
		inner.Add(child, "0")
		child.Release()
		outer.Add(inner, "0")
		p.Tick(tickTime(0))

		var now time.Duration

		for b.Loop() {
			now += time.Millisecond
			p.Tick(tickTime(now))
		}
	})

	for _, kind := range []string{"Tween", "Inertia", "InitialInertia", "ExplicitInertia", "Spring", "Reinsert"} {
		for _, n := range []int{500, 1000, 2000} {
			b.Run("ReplaceTimeline/"+kind+"/"+strconv.Itoa(n), func(b *testing.B) {
				benchmarkReplacement(b, kind, n)
			})
		}
	}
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

			p.Tick(tickTime(0))

			now := time.Millisecond
			p.Tick(tickTime(now))

			for b.Loop() {
				now += time.Millisecond
				p.Tick(tickTime(now))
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

	p.Tick(tickTime(0))

	play := func(a Animation[float32]) {
		m := a.Play(p.For(&x))

		now += time.Millisecond
		p.Tick(tickTime(now))
		m.Cancel()
		m.Release()
	}

	b.Run("Preset", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			play(preset.Setter(set).Key(&x))
		}
	})
	b.Run("Fresh", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			play(Value(&x).To(100).Duration(time.Second).Repeat(-1))
		}
	})
}

func benchmarkReplacement(b *testing.B, kind string, n int) {
	b.Helper()

	values := make([]float32, n)
	v := DefaultMotionVars()

	v.Duration, v.Repeat = time.Second, -1

	switch kind {
	case "Inertia", "InitialInertia", "ExplicitInertia":
		v.Kind = MotionInertiaKind
		if kind == "ExplicitInertia" {
			v.Inertia.Velocity = 100
		}
	case "Spring":
		v.Kind = MotionSpringKind
	}

	for b.Loop() {
		b.StopTimer()

		p := NewPlayer()
		tl := p.Timeline(nil)

		clear(values)

		for i := range values {
			m := Value(&values[i]).To(100).Duration(time.Second).Repeat(-1).Play(p)
			tl.Add(m, "0")
			m.Release()
		}

		p.Tick(tickTime(0))

		if kind != "InitialInertia" {
			p.Tick(tickTime(time.Millisecond))
		}

		b.StartTimer()

		for i := range values {
			m := Value(&values[i]).To(100).Options(v).Play(p)
			if kind == "Reinsert" {
				tl.Add(m, "0")
			}

			m.Release()
		}

		b.StopTimer()
		tl.Release()
		b.StartTimer()
	}
}
