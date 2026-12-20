// SPDX-License-Identifier: GPL-3.0-or-later

// Command xypad positions a light on a signed grid.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/xypad"
)

func main() {
	// #region xypad
	axis := xypad.Axis{Min: -1, Max: 1, Step: 0.1}
	node := xypad.New("Light", 0.4, 0.6, xypad.Opt{X: axis, Y: axis})
	// #endregion xypad
	example.Show("xypad", 300, 280, node)
}
