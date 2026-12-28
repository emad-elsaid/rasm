// SPDX-License-Identifier: GPL-3.0-or-later

// Command xypad positions a light on a signed grid.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/xypad"
)

func main() {
	// #region xypad
	axis := xypad.Axis{Min: -1, Max: 1, Step: 0.1}
	node := &xypad.XYPad{Label: text.Text{String: "Light"}, XValue: 0.4, YValue: 0.6, Horizontal: axis, Vertical: axis}
	// #endregion xypad
	example.Show("xypad", 300, 280, node)
}
