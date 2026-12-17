// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-color-ramp shows how interpolation changes a color ramp.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/templates"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region editor-color-ramp
	ramp := templates.NewColorRamp([]templates.ColorStop{
		{Pos: 0, Color: kit.Color{0.05, 0.05, 0.05, 1}},
		{Pos: 0.5, Color: kit.Color{0.2, 0.5, 0.9, 1}},
		{Pos: 1, Color: kit.Color{1, 0.9, 0.7, 1}},
	}, templates.ColorRampOpts{})
	// #endregion editor-color-ramp
	example.Show("editor-color-ramp", 440, 200, ramp)
}

func alternate() {
	// #region editor-color-ramp-alternate
	ramp := templates.NewColorRamp([]templates.ColorStop{
		{Pos: 0, Color: kit.Color{0.9, 0.1, 0.1, 1}},
		{Pos: 0.5, Color: kit.Color{0.1, 0.8, 0.2, 1}},
		{Pos: 1, Color: kit.Color{0.1, 0.2, 0.9, 1}},
	}, templates.ColorRampOpts{
		Interpolation: "Constant",
	})
	// #endregion editor-color-ramp-alternate
	example.Show("editor-color-ramp", 440, 200, ramp)
}
