// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-color-ramp shows how interpolation changes a color ramp.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/colorramp"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region editor-color-ramp
	ramp := rasm.Init(&colorramp.ColorRamp{
		Initial: []colorramp.ColorStop{
			{Pos: 0, Color: colors.Color{0.05, 0.05, 0.05, 1}},
			{Pos: 0.5, Color: colors.Color{0.2, 0.5, 0.9, 1}},
			{Pos: 1, Color: colors.Color{1, 0.9, 0.7, 1}},
		},
	})
	// #endregion editor-color-ramp
	example.Show("editor-color-ramp", 440, 200, ramp)
}

func alternate() {
	// #region editor-color-ramp-alternate
	ramp := rasm.Init(&colorramp.ColorRamp{
		Initial: []colorramp.ColorStop{
			{Pos: 0, Color: colors.Color{0.9, 0.1, 0.1, 1}},
			{Pos: 0.5, Color: colors.Color{0.1, 0.8, 0.2, 1}},
			{Pos: 1, Color: colors.Color{0.1, 0.2, 0.9, 1}},
		},
		InitialInterpolation: "Constant",
	})
	// #endregion editor-color-ramp-alternate
	example.Show("editor-color-ramp", 440, 200, ramp)
}
