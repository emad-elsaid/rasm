// SPDX-License-Identifier: GPL-3.0-or-later

package sidetabs

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "Scene", Page: rasm.Init(&text.Text{String: "Scene"})}}})
	})
}

func BenchmarkSidetabs_SyncButtons(b *testing.B) {
	for _, size := range []int{256, 1024, 4096} {
		for _, tc := range []struct {
			name     string
			from, to int
		}{
			{"append", -1, -1},
			{"prepend", -1, 0},
			{"first-to-last", 0, size - 1},
			{"last-to-first", size - 1, 0},
		} {
			b.Run(fmt.Sprintf("%s/%d", tc.name, size), func(b *testing.B) {
				n := rasm.Init(&Sidetabs{Tabs: make([]SideTab, size)})

				var page rasm.Widget

				if tc.from < 0 {
					page = rasm.Init(&text.Text{String: "new"})
				} else {
					page = n.Pages()[tc.from]
				}

				for b.Loop() {
					n.AddAt(page, tc.to)
					n.syncButtons()

					b.StopTimer()

					if tc.from < 0 {
						n.Remove(page)
					} else {
						n.Move(page, tc.from)
					}

					n.syncButtons()
					b.StartTimer()
				}
			})
		}
	}
}
