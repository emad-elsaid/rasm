// SPDX-License-Identifier: GPL-3.0-or-later

// Command hsv-circle selects hue and saturation on a wheel.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/hsvcontrol"
	"github.com/emad-elsaid/rasm/widgets/row"
)

func main() {
	// #region hsv-circle
	color := example.NewHSV(0.6, 0.75, 1)
	wheel := rasm.Init(&hsvcontrol.HSVControl{Picker: color, Mode: hsvcontrol.Circle})
	wheel.SetGeometry(rasm.Geom{Reqw: 180, Reqh: 180})

	values := color.Readout(wheel)
	content := rasm.Init(&row.Row{Items: []flex.Item{{}}, Content: []rasm.Widget{wheel, values}})
	// #endregion hsv-circle
	example.Show("hsv-circle", 480, 300, content)
}
