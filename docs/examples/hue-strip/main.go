// SPDX-License-Identifier: GPL-3.0-or-later

// Command hue-strip selects a hue on a horizontal gradient.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/hsvcontrol"
)

func main() {
	// #region hue-strip
	color := example.NewHSV(0.35, 1, 1)
	strip := rasm.Init(&hsvcontrol.HSVControl{Picker: color, Mode: hsvcontrol.HueStrip})
	strip.SetGeometry(rasm.Geom{Reqh: 40})

	values := color.Readout(strip)
	// #endregion hue-strip
	example.Show("hue-strip", 480, 140, strip, values)
}
