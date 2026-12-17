// SPDX-License-Identifier: GPL-3.0-or-later

// Command toggle switches snapping on and off with an icon.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region toggle
	node := controls.NewToggle("Snap", false, controls.CheckOpts{
		Icon: "SNAP_ON",
	})
	// #endregion toggle
	example.Show("toggle", 440, 100, node)
}

func alternate() {
	// #region toggle-alternate
	node := controls.NewToggle("Snap", true, controls.CheckOpts{
		Icon:   "SNAP_OFF",
		IconOn: "SNAP_ON",
		Flat:   true,
	})
	// #endregion toggle-alternate
	example.Show("toggle", 440, 100, node)
}
