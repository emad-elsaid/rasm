// SPDX-License-Identifier: GPL-3.0-or-later

// Command icon-button uses an icon as the entire button face.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region icon-button
	node := rasm.Init(&button.Button{Icon: icons.Trash()})
	// #endregion icon-button
	example.Show("icon-button", 440, 100, node)
}

func alternate() {
	// #region icon-button-alternate
	node := rasm.Init(&button.Button{Icon: icons.Preferences(), Flat: true})
	// #endregion icon-button-alternate
	example.Show("icon-button", 440, 100, node)
}
