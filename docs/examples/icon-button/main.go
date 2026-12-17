// SPDX-License-Identifier: GPL-3.0-or-later

// Command icon-button uses an icon as the entire button face.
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
	// #region icon-button
	node := controls.NewIconButton("TRASH", controls.IconButtonOpts{
		Emboss: true,
	})
	// #endregion icon-button
	example.Show("icon-button", 440, 100, node)
}

func alternate() {
	// #region icon-button-alternate
	node := controls.NewIconButton("PREFERENCES", controls.IconButtonOpts{})
	// #endregion icon-button-alternate
	example.Show("icon-button", 440, 100, node)
}
