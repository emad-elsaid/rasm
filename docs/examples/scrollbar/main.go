// SPDX-License-Identifier: GPL-3.0-or-later

// Command scrollbar shows how a scrollbar moves a visible range.
package main

import (
	"fmt"
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region scrollbar
	const total, visible = 20, 5

	var lines [visible]*text.Text

	items := rasm.Init(&column.Column{})

	for i := range lines {
		lines[i] = text.New("", text.Opt{})
		items.Add(lines[i])
	}

	bar := rasm.Init(&scrollbar.Scrollbar{})
	first := 0
	show := func(start int) {
		first = min(max(start, 0), total-visible)
		bar.SetFirst(float64(first) / total)
		bar.SetLast(float64(first+visible) / total)

		for i, line := range lines {
			line.SetText(fmt.Sprintf("Item %02d of %d", first+i+1, total))
		}
	}
	show(0)
	rasm.On(bar, rasm.Handlers{Scroll: func(_ rasm.Widget, mode int, amount float64) {
		if mode == 0 {
			show(int(math.Round(amount * total)))

			return
		}

		show(first + int(amount))
	}})

	node := rasm.Init(&row.Row{Items: []flex.Item{flex.Portion(1), {}}, Content: []rasm.Widget{items, bar}})
	// #endregion scrollbar
	example.Show("scrollbar", 440, 200, node)
}

func alternate() {
	// #region scrollbar-alternate
	node := rasm.Init(&scrollbar.Scrollbar{Horizontal: true, Value: 0.2, Factor: 0.65})
	rasm.On(node, rasm.Handlers{Scroll: func(_ rasm.Widget, mode int, amount float64) {
		if mode != 0 {
			amount = node.Value + amount*0.05
		}

		first := min(max(amount, 0), 0.55)
		node.SetFirst(first)
		node.SetLast(first + 0.45)
	}})
	// #endregion scrollbar-alternate
	example.Show("scrollbar", 440, 100, node)
}
