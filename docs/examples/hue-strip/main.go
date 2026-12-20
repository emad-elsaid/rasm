// SPDX-License-Identifier: GPL-3.0-or-later

// Command hue-strip selects a hue on a horizontal gradient.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/huestrip"
)

func main() {
	// #region hue-strip
	color := example.NewHSV(0.35, 1, 1)
	strip := huestrip.New(color)
	strip.SetGeometry(kit.Geom{Reqh: 40})
	values := color.Readout(strip)
	// #endregion hue-strip
	example.Show("hue-strip", 480, 140, strip, values)
}
