// SPDX-License-Identifier: GPL-3.0-or-later

package virtuallist

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(
			&VirtualList{Count: 1000, Build: func(int) rasm.Widget { return rasm.Init(&text.Text{String: "Scene"}) }},
		)
	})
}

func BenchmarkVirtualList_Arrange(b *testing.B) {
	for _, count := range []int{100, 1_000_000} {
		for _, step := range []int{0, 1, count * 9 / 10} {
			b.Run(fmt.Sprintf("rows=%d/step=%d", count, step), func(b *testing.B) {
				var built, measured, visited int

				v := rasm.Init(&VirtualList{
					Count: count,
					Build: rows(func(i int) int {
						built++

						return 20 + i%2*10
					}, &measured),
					Estimate: 25,
				})
				rd := rasm.NewRenderer()
				rasm.Layout(v, rd, rasm.Tight(200, 100)).At(rd, 0, 0)

				built, measured = 0, 0

				first := step

				b.ReportAllocs()

				for b.Loop() {
					if step > 0 {
						v.ScrollToItem(first)

						first = step - first
					}

					rasm.Layout(v, rd, rasm.Tight(200, 100)).At(rd, 0, 0)

					for i := range v.ChildCount() {
						if v.Child(i) != nil {
							visited++
						}
					}
				}

				b.ReportMetric(float64(built)/float64(b.N), "builds/op")
				b.ReportMetric(float64(measured)/float64(b.N), "measures/op")
				b.ReportMetric(float64(visited)/float64(b.N), "visits/op")
			})
		}
	}
}

func BenchmarkVirtualList_Prepend(b *testing.B) {
	for _, stride := range []int{1, 101} {
		for _, size := range []int{64, 4096, 65536} {
			b.Run(fmt.Sprintf("stride=%d/history=%d", stride, size), func(b *testing.B) {
				var built, measured int

				rd := rasm.NewRenderer()
				v := rasm.Init(&VirtualList{
					Count: size*stride + 8,
					Build: rows(func(int) int {
						built++

						return 20
					}, &measured),
					Estimate: 16,
				})
				v.ScrollToItem(size * stride)
				rasm.Layout(v, rd, rasm.Tight(200, 160)).At(rd, 0, 0)

				for i := range size {
					v.heights.set(i*stride, 20)
				}

				built, measured = 0, 0

				b.ReportAllocs()

				for b.Loop() {
					v.Prepend(10)
					rasm.Layout(v, rd, rasm.Tight(200, 160)).At(rd, 0, 0)
				}

				b.ReportMetric(float64(built)/float64(b.N), "builds/op")
				b.ReportMetric(float64(measured)/float64(b.N), "measures/op")
			})
		}
	}
}
