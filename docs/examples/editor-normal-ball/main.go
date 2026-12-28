// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-normal-ball edits a direction with a normal ball.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/normal"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region editor-normal-ball
	ball := rasm.Init(&normal.Normal{Label: "Direction", Direction: [3]float64{-0.35, 0.45, 0.82}})
	controls := rasm.Init(&panel.Panel{Title: text.Text{String: "Normal Ball"}, Content: []rasm.Widget{ball}})
	// #endregion editor-normal-ball
	example.Show("editor-normal-ball", 300, 300, controls)
}

func alternate() {
	// #region editor-normal-ball-alternate
	ball := rasm.Init(
		&normal.Normal{Label: "Large direction", Direction: [3]float64{0.7, -0.2, 0.68}, HeightUnits: 6.0},
	)
	controls := rasm.Init(&panel.Panel{Title: text.Text{String: "Large Normal Ball"}, Content: []rasm.Widget{ball}})
	// #endregion editor-normal-ball-alternate
	example.Show("editor-normal-ball", 340, 340, controls)
}
