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
		return New(1000, func(int) rasm.Widget { return rasm.Init(&text.Text{Text: "Scene"}) }, Opt{})
	})
}

func BenchmarkVirtualList_Prepend(b *testing.B) {
	for _, stride := range []int{1, 101} {
		for _, size := range []int{64, 4096, 65536} {
			b.Run(fmt.Sprintf("stride=%d/history=%d", stride, size), func(b *testing.B) {
				var built, measured int

				rd := rasm.NewRenderer()
				v := New(size*stride+8, rows(func(int) int {
					built++

					return 20
				}, &measured), Opt{Estimate: 16})
				v.ScrollToItem(size * stride)
				rasm.Arrange(v, 0, 0, 200, 160, rd)

				for i := range size {
					v.heights.set(i*stride, 20)
				}

				built, measured = 0, 0

				b.ReportAllocs()

				for b.Loop() {
					v.Prepend(10)
					rasm.Arrange(v, 0, 0, 200, 160, rd)
				}

				b.ReportMetric(float64(built)/float64(b.N), "builds/op")
				b.ReportMetric(float64(measured)/float64(b.N), "measures/op")
			})
		}
	}
}
