// SPDX-License-Identifier: GPL-3.0-or-later

package tabs

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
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
		return rasm.Init(&Tabs{Tabs: []Tab{{Title: "Scene", Page: rasm.Init(&text.Text{Text: "Scene"})}}})
	})
}
