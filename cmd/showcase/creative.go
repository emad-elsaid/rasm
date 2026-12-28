// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/reorderable"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func modifierStack() rasm.Widget {
	result := rasm.Init(&text.Text{})

	var (
		stack         *reorderable.Reorderable
		scale, offset *number.Number
	)

	update := func() {
		v := 10.0

		for child := range stack.Children() {
			if child == scale {
				v *= scale.Value
			} else {
				v += offset.Value
			}
		}

		result.SetText(fmt.Sprintf("Input: 10     Output: %.2f", v))
	}
	changed := func(float64) { update() }

	scale = rasm.Init(&number.Number{Label: text.Text{String: "Scale"}, Value: 2, OnChange: changed})
	offset = rasm.Init(&number.Number{Label: text.Text{String: "Offset"}, Value: 3, OnChange: changed})
	stack = rasm.Init(
		&reorderable.Reorderable{OnMove: func(int, int) { update() }, Content: []rasm.Widget{scale, offset}},
	)

	update()

	return drow(stack, result)
}
