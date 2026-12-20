// SPDX-License-Identifier: GPL-3.0-or-later

// Command reorderable evaluates a modifier stack in display order.
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/reorderable"
)

func main() {
	// #region reorderable
	result := label.New("", label.Opt{})
	var stack *reorderable.Reorderable
	var scale, offset *number.Number
	update := func() {
		x := 10.0

		for _, child := range stack.Kids {
			switch child.Widget {
			case scale:
				x *= scale.Value
			case offset:
				x += offset.Value
			}
		}
		result.SetText(fmt.Sprintf("Input: 10     Output: %.2f", x))
	}

	opts := number.Opt{OnChange: func(float64) { update() }}
	scale = number.New("Scale", 2, opts)
	offset = number.New("Offset", 3, opts)
	stack = reorderable.New(reorderable.Opt{
		OnMove: func(int, int) { update() },
	}, scale, offset)
	update()
	root := column.New(column.Opt{}, stack, result)
	// #endregion reorderable
	example.Show("reorderable", 400, 180, root)
}
