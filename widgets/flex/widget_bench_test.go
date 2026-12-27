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
	content := func() *text.Text { return text.New("Scene", text.Opt{}) }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return New(Opt{}, content(), content())
	})
}

func BenchmarkLayout_Measure(b *testing.B) {
	for _, rows := range []int{30, 3000} {
		b.Run("status_edit/rows="+strconv.Itoa(rows), func(b *testing.B) {
			table := New(Opt{
				Direction: Column, Gap: new(0), DefaultItem: Item{Basis: new(float32(44))},
				Items: []Item{{Basis: new(float32(40))}},
			}, text.New("Orders", text.Opt{}))

			var status *text.Text

			for i := range rows {
				label := text.New("Pending", text.Opt{})
				table.Add(New(Opt{AlignItems: Center},
					text.New("#"+strconv.Itoa(10000+i), text.Opt{}),
					text.New("Ada Lovelace", text.Opt{}), label,
					text.New("$42.50", text.Opt{})))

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
