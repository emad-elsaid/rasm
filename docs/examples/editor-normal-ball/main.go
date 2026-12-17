// SPDX-License-Identifier: GPL-3.0-or-later

// Command editor-normal-ball edits a direction with a normal ball.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region editor-normal-ball
	ball := coloreditors.NewNormalBall(
		"Direction", [3]float64{-0.35, 0.45, 0.82},
		coloreditors.NormalBallOpts{},
	)
	panel := panel.NewPanel("Normal Ball", ball)
	// #endregion editor-normal-ball
	example.Show("editor-normal-ball", 300, 300, panel)
}

func alternate() {
	// #region editor-normal-ball-alternate
	ball := coloreditors.NewNormalBall(
		"Large direction", [3]float64{0.7, -0.2, 0.68},
		coloreditors.NormalBallOpts{Size: new(6.0)},
	)
	panel := panel.NewPanel("Large Normal Ball", ball)
	// #endregion editor-normal-ball-alternate
	example.Show("editor-normal-ball", 340, 340, panel)
}
