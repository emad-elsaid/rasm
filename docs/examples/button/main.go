// SPDX-License-Identifier: GPL-3.0-or-later

// Command button pairs Run and Stop labels with icons on raised and flat buttons.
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
	// #region button
	node := controls.NewButton("Run", controls.ButtonOpts{
		Icon: "PLAY",
	})
	// #endregion button
	example.Show("button", 440, 100, node)
}

func alternate() {
	// #region button-alternate
	node := controls.NewButton("Stop", controls.ButtonOpts{
		Icon: "PAUSE",
		Flat: true,
	})
	// #endregion button-alternate
	example.Show("button", 440, 100, node)
}
