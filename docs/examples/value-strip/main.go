// SPDX-License-Identifier: GPL-3.0-or-later

// Command value-strip adjusts brightness on a vertical gradient.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/valuestrip"
)

func main() {
	// #region value-strip
	color := example.NewHSV(0.08, 0.9, 0.7)
	strip := valuestrip.New(color)
	strip.SetGeometry(kit.Geom{Reqw: 40, Reqh: 180})
	strip.SetWeight(0)
	values := color.Readout(strip)
	content := row.New(row.Opt{}, strip, values)
	// #endregion value-strip
	example.Show("value-strip", 480, 300, content)
}
