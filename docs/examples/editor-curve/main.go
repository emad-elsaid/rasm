// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uieditors "github.com/emad-elsaid/bui-go/ui/editors"
)

func main() {
	// #region editor-curve
	curve := uieditors.CurveMapping([]uieditors.CurvePoint{
		{X: 0, Y: 0},
		{X: 0.35, Y: 0.6},
		{X: 1, Y: 1},
	}, uieditors.CurveMappingOpts{
		Channels: []string{"C", "R", "G", "B"},
		Height:   new(8.0),
	})
	// #endregion editor-curve
	example.Show("editor-curve", 440, 340, curve)
}
