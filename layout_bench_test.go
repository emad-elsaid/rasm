// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
)

func BenchmarkContext_Layout(b *testing.B) {
	b.Run("edit", func(b *testing.B) {
		ctx := rasm.NewContext(resizeTree("column"))
		defer ctx.Free()

		ctx.Configure(240, 240)

		label := rasm.As[*text.Text](ctx.Root().Child(0))
		next := "Edit"

		for b.Loop() {
			previous := label.String
			label.SetText(next)
			ctx.Layout()

			next = previous
		}
	})

	for _, name := range []string{"column", "flex", "table", "grid", "scroll", "list"} {
		b.Run(name, func(b *testing.B) {
			ctx := rasm.NewContext(resizeTree(name))
			defer ctx.Free()

			ctx.Configure(480, 240)
			ctx.Configure(240, 240)
			ctx.Configure(480, 240)

			width := 240

			b.ReportAllocs()

			for b.Loop() {
				ctx.Configure(width, 240)

				if ctx.LayoutDirty {
					b.Fatal("layout did not settle")
				}

				width = 720 - width
			}
		})
	}
}

func resizeTree(name string) rasm.Widget {
	row := func(i int) rasm.Widget {
		return &text.Text{String: strings.Repeat("Open recent files. ", 1+i%4), Wrap: true}
	}

	if name == "list" {
		return rasm.Init(&virtuallist.VirtualList{Count: 1_000_000, Build: row})
	}

	children := make([]rasm.Widget, 24)
	for i := range children {
		children[i] = row(i)
	}

	switch name {
	case "column":
		return rasm.Init(&column.Column{Content: children})
	case "table":
		for i, first := range children {
			children[i] = &flex.Flex{
				Spacing: flex.NoGap, Content: []rasm.Widget{first, row(i + 1), row(i + 2)},
				Items: []flex.Item{{Basis: 65}, {Basis: 72}, flex.Portion(1)},
			}
		}

		return rasm.Init(&column.Column{Spacing: flex.NoGap, DefaultItem: flex.Item{Basis: 48}, Content: children})
	case "grid":
		return rasm.Init(&grid.Grid{Columns: 3, Content: children})
	case "flex":
		return rasm.Init(&flex.Flex{
			Spacing: flex.NoGap, Content: children[:2],
			Items: []flex.Item{
				{Basis: 180, MinWidth: 140, Grow: 1, Shrink: 1},
				{Basis: 120, Grow: 1, Shrink: 1},
			},
		})
	case "scroll":
		return rasm.Init(&scroll.Scroll{Height: 240, Content: &flex.Flex{
			Wrap: flex.Wrap, DefaultItem: flex.Item{Basis: 105}, Content: children,
		}})
	}

	panic(name)
}
