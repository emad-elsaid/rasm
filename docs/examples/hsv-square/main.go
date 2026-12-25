// SPDX-License-Identifier: GPL-3.0-or-later

// Command hsv-square edits saturation and brightness at a fixed hue.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/hsvcontrol"
	"github.com/emad-elsaid/rasm/widgets/row"
)

func main() {
	// #region hsv-square
	color := example.NewHSV(0.6, 0.75, 0.85)
	square := hsvcontrol.New(color, hsvcontrol.Opt{Mode: hsvcontrol.Square})
	square.SetGeometry(rasm.Geom{Reqw: 180, Reqh: 180})

	values := color.Readout(square)
	content := row.New(row.Opt{Items: []flex.Item{{}}}, square, values)
	// #endregion hsv-square
	example.Show("hsv-square", 480, 300, content)
}
