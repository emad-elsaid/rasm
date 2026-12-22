// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/reorderable"
)

func modifierStack() rasm.Widget {
	result := label.New("", label.Opt{})

	var (
		stack         *reorderable.Reorderable
		scale, offset *number.Number
	)

	update := func() {
		v := 10.0

		for _, child := range stack.Kids {
			if child.Widget == scale {
				v *= scale.Value
			} else {
				v += offset.Value
			}
		}

		result.SetText(fmt.Sprintf("Input: 10     Output: %.2f", v))
	}
	opt := number.Opt{OnChange: func(float64) { update() }}

	scale = number.New("Scale", 2, opt)
	offset = number.New("Offset", 3, opt)
	stack = reorderable.New(reorderable.Opt{OnMove: func(int, int) { update() }}, scale, offset)

	update()

	return drow(stack, result)
}
