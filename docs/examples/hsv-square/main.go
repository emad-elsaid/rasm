// SPDX-License-Identifier: GPL-3.0-or-later

// Command hsv-square edits saturation and brightness at a fixed hue.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/hsvsquare"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
)

func main() {
	// #region hsv-square
	color := example.NewHSV(0.6, 0.75, 0.85)
	square := hsvsquare.New(color)
	square.SetGeometry(kit.Geom{Reqw: 180, Reqh: 180})
	square.SetWeight(0)
	values := color.Readout(square)
	content := row.New(row.Opt{}, square, values)
	// #endregion hsv-square
	example.Show("hsv-square", 480, 300, content)
}
