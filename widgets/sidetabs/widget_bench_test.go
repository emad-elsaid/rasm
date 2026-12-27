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
		return New([]SideTab{{Title: "Scene", Page: text.New("Scene", text.Opt{})}}, Opt{})
	})
}

func BenchmarkSidetabs_SyncButtons(b *testing.B) {
	for _, size := range []int{256, 1024, 4096} {
		for _, tc := range []struct {
			name  string
			index int
		}{{"append", -1}, {"prepend", 0}} {
			b.Run(fmt.Sprintf("%s/%d", tc.name, size), func(b *testing.B) {
				n := New(make([]SideTab, size), Opt{})
				page := text.New("new", text.Opt{})

				for b.Loop() {
					n.AddAt(page, tc.index)
					n.syncButtons()

					b.StopTimer()
					n.Remove(page)
					n.syncButtons()
					b.StartTimer()
				}
			})
		}
	}
}
