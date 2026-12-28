// SPDX-License-Identifier: GPL-3.0-or-later

package flex

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	content := func() *text.Text { return rasm.Init(&text.Text{Text: "Scene"}) }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Flex{Content: []rasm.Widget{content(), content()}})
	})
}

func BenchmarkLayout_Measure(b *testing.B) {
	for _, rows := range []int{30, 3000} {
		b.Run("status_edit/rows="+strconv.Itoa(rows), func(b *testing.B) {
			table := rasm.Init(&Flex{
				Direction: Column, Spacing: NoGap, DefaultItem: Item{Basis: 44},
				Items: []Item{{Basis: 40}}, Content: []rasm.Widget{&text.Text{Text: "Orders"}},
			})

			var status *text.Text

			for i := range rows {
				label := &text.Text{Text: "Pending"}
				table.Add(&Flex{AlignItems: Center, Content: []rasm.Widget{
					&text.Text{Text: "#" + strconv.Itoa(10000+i)},
					&text.Text{Text: "Ada Lovelace"}, label, &text.Text{Text: "$42.50"},
				}})

				if i == 5 {
					status = label
				}
			}

			ctx := rasm.NewContext(table)
			defer ctx.Free()

			ctx.Configure(1280, 800)
			b.ReportAllocs()

			values := [...]string{"Paid", "Pending"}
			i := 0

			for b.Loop() {
				status.SetText(values[i%2])
				ctx.Layout()

				i++
			}
		})
	}
}
