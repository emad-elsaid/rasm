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

				n := New(pages, Opt{})
				n.SetItems(titles)

				for i := range extra {
					extra[i] = text.New("", text.Opt{})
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
			n := New(nil, Opt{})
			n.SetItems(titles)

			for range titles {
				n.Add(text.New("", text.Opt{}))
			}

			n.Pages()
		}
	})

	coretest.MeasureWidget(b, func() rasm.Widget {
		return New([]Tab{{Title: "Scene", Page: text.New("Scene", text.Opt{})}}, Opt{})
	})
}
