// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uieditors "github.com/emad-elsaid/bui-go/ui/editors"
)

func main() {
	// #region editor-color-ramp
	ramp := uieditors.ColorRamp([]uieditors.ColorStop{
		{Pos: 0, Color: ui.Color{0.05, 0.05, 0.05, 1}},
		{Pos: 0.5, Color: ui.Color{0.2, 0.5, 0.9, 1}},
		{Pos: 1, Color: ui.Color{1, 0.9, 0.7, 1}},
	}, uieditors.ColorRampOpts{})
	// #endregion editor-color-ramp
	example.Show("editor-color-ramp", 440, 200, ramp)
}
