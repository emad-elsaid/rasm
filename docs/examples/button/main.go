// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()
		return
	}
	// #region button
	node := uiwidgets.Button("Run", uiwidgets.ButtonOpts{
		Icon: "PLAY",
	})
	// #endregion button
	example.Show("button", 440, 100, node)
}

func alternate() {
	// #region button-alternate
	node := uiwidgets.Button("Stop", uiwidgets.ButtonOpts{
		Icon: "PAUSE",
		Flat: true,
	})
	// #endregion button-alternate
	example.Show("button", 440, 100, node)
}
