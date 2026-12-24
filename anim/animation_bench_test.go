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
