// SPDX-License-Identifier: GPL-3.0-or-later

// Command icon-button uses an icon as the entire button face.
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
	// #region icon-button
	node := uiwidgets.IconButton("TRASH", uiwidgets.IconButtonOpts{
		Emboss: true,
	})
	// #endregion icon-button
	example.Show("icon-button", 440, 100, node)
}

func alternate() {
	// #region icon-button-alternate
	node := uiwidgets.IconButton("PREFERENCES", uiwidgets.IconButtonOpts{})
	// #endregion icon-button-alternate
	example.Show("icon-button", 440, 100, node)
}
