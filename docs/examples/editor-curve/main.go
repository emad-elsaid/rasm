// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-curve plots editable curves with optional channel labels.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/templates"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region editor-curve
	curve := templates.NewCurveMapping([]templates.CurvePoint{
		{X: 0, Y: 0},
		{X: 0.35, Y: 0.6},
		{X: 1, Y: 1},
	}, templates.CurveMappingOpts{})
	// #endregion editor-curve
	example.Show("editor-curve", 440, 340, curve)
}

func alternate() {
	// #region editor-curve-alternate
	curve := templates.NewCurveMapping([]templates.CurvePoint{
		{X: 0, Y: 0},
		{X: 0.35, Y: 0.6},
		{X: 1, Y: 1},
	}, templates.CurveMappingOpts{
		Channels: []string{"C", "R", "G", "B"},
		Height:   new(8.0),
	})
	// #endregion editor-curve-alternate
	example.Show("editor-curve", 440, 340, curve)
}
