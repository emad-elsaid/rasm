// SPDX-License-Identifier: GPL-3.0-or-later

// Command reorderable evaluates a modifier stack in display order.
package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/reorderable"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region reorderable
	result := rasm.Init(&text.Text{})

	var (
		stack         *reorderable.Reorderable
		scale, offset *number.Number
	)

	update := func() {
		x := 10.0

		for _, child := range stack.ChildBases() {
			switch child.Widget() {
			case scale:
				x *= scale.Value
			case offset:
				x += offset.Value
			}
		}

		result.SetText(fmt.Sprintf("Input: 10     Output: %.2f", x))
	}

	changed := func(float64) { update() }

	scale = rasm.Init(&number.Number{Label: text.Text{String: "Scale"}, Value: 2, OnChange: changed})
	offset = rasm.Init(&number.Number{Label: text.Text{String: "Offset"}, Value: 3, OnChange: changed})
	stack = rasm.Init(
		&reorderable.Reorderable{OnMove: func(int, int) { update() }, Content: []rasm.Widget{scale, offset}},
	)

	update()

	root := rasm.Init(&column.Column{Content: []rasm.Widget{stack, result}})
	// #endregion reorderable
	example.Show("reorderable", 400, 180, root)
}
