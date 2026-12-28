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
	content := func() *text.Text { return rasm.Init(&text.Text{String: "Scene"}) }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Flex{Content: []rasm.Widget{content(), content()}})
	})
}

func BenchmarkLayout_SetItem(b *testing.B) {
	f := rasm.Init(&Flex{Direction: Column, Spacing: NoGap})

	for range 3000 {
		f.Add(&text.Text{String: "Row"})
	}

	ctx := rasm.NewContext(f)
	defer ctx.Free()

	ctx.Configure(1280, 800)
	b.ReportAllocs()

	for b.Loop() {
		for i, child := range f.ChildBases() {
			f.SetItem(child, Item{Basis: float32(20 + i%3)})
		}

		f.Move(f.Child(0), -1)
		ctx.Layout()
	}
}

func BenchmarkLayout_Arrange(b *testing.B) {
	b.Run("explicit_rows", func(b *testing.B) {
		table := rasm.Init(&Flex{Direction: Column, Spacing: NoGap})

		for range 3000 {
			table.Add(&Flex{
				Spacing: NoGap,
				Items: []Item{
					{Widget: &text.Text{String: "Order"}, Basis: 120},
					{Widget: &text.Text{String: "Customer"}, Grow: 1},
					{Widget: &text.Text{String: "Paid"}, Basis: 100},
					{Widget: &text.Text{String: "$42.50"}, AutoStart: true},
				},
			})
		}

		ctx := rasm.NewContext(table)
		defer ctx.Free()

		ctx.Configure(1280, 800)
		b.ReportAllocs()

		for b.Loop() {
			ctx.MeasureReset()
			ctx.Layout()
		}
	})
}

func BenchmarkLayout_Measure(b *testing.B) {
	for _, rows := range []int{30, 3000} {
		b.Run("status_edit/rows="+strconv.Itoa(rows), func(b *testing.B) {
			table := rasm.Init(&Flex{
				Direction: Column, Spacing: NoGap, DefaultItem: Item{Basis: 44},
				Items: []Item{{Basis: 40}}, Content: []rasm.Widget{&text.Text{String: "Orders"}},
			})

			var status *text.Text

			for i := range rows {
				label := &text.Text{String: "Pending"}
				table.Add(&Flex{AlignItems: Center, Content: []rasm.Widget{
					&text.Text{String: "#" + strconv.Itoa(10000+i)},
					&text.Text{String: "Ada Lovelace"}, label, &text.Text{String: "$42.50"},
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
