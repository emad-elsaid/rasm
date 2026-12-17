// SPDX-License-Identifier: GPL-3.0-or-later

// Command label shows status text with an icon or centered alignment.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui/core"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region label
	node := uiwidgets.Label("Render complete", uiwidgets.LabelOpts{
		Icon: "CHECKMARK",
		Bold: true,
	})
	// #endregion label
	example.Show("label", 440, 100, node)
}

func alternate() {
	// #region label-alternate
	node := uiwidgets.Label("Centered status", uiwidgets.LabelOpts{
		Align: core.AlignCenter,
		Color: &core.Color{0.7, 0.8, 1, 1},
	})
	// #endregion label-alternate
	example.Show("label", 440, 100, node)
}
