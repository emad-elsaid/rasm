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
