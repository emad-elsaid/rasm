// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uieditors "github.com/emad-elsaid/bui-go/ui/editors"
)

func main() {
	// #region editor-normal-ball
	ball := uieditors.NormalBall("", [3]float64{-0.35, 0.45, 0.82}, uieditors.NormalBallOpts{
		Size: new(5.0),
	})
	panel := ui.Panel("Normal Ball", ball)
	// #endregion editor-normal-ball
	example.Show("editor-normal-ball", 300, 300, panel)
}
