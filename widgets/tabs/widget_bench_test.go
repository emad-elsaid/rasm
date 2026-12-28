// SPDX-License-Identifier: GPL-3.0-or-later

package tabs

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	for _, size := range []int{1024, 4096, 8192} {
		b.Run("append reserved/"+strconv.Itoa(size), func(b *testing.B) {
			pages := make([]Tab, size)
			titles := make([]string, 2*size)
			extra := make([]*text.Text, size)

			for b.Loop() {
				b.StopTimer()

				n := rasm.Init(&Tabs{Tabs: pages})
				n.SetItems(titles)

				for i := range extra {
					extra[i] = rasm.Init(&text.Text{})
				}

				b.StartTimer()

				for _, page := range extra {
					n.Add(page)
				}
			}
		})
	}

	b.Run("reserved titles", func(b *testing.B) {
		titles := make([]string, 2048)

		for b.Loop() {
			n := rasm.Init(&Tabs{})
			n.SetItems(titles)

			for range titles {
				n.Add(rasm.Init(&text.Text{}))
			}

			n.Pages()
		}
	})

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Tabs{Tabs: []Tab{{Title: "Scene", Page: rasm.Init(&text.Text{String: "Scene"})}}})
	})
}
