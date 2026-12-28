// SPDX-License-Identifier: GPL-3.0-or-later

// Command value-strip adjusts brightness on a vertical gradient.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/hsvcontrol"
	"github.com/emad-elsaid/rasm/widgets/row"
)

func main() {
	// #region value-strip
	color := example.NewHSV(0.08, 0.9, 0.7)
	strip := rasm.Init(&hsvcontrol.HSVControl{Picker: color, Mode: hsvcontrol.ValueStrip})
	strip.SetGeometry(rasm.Geom{Reqw: 40, Reqh: 180})

	values := color.Readout(strip)
	content := rasm.Init(&row.Row{Items: []flex.Item{{}}, Content: []rasm.Widget{strip, values}})
	// #endregion value-strip
	example.Show("value-strip", 480, 300, content)
}
