// SPDX-License-Identifier: GPL-3.0-or-later

// Command hotkey-field captures a keyboard shortcut.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region hotkey-field
	node := hotkey.New("Search", "Ctrl+F", hotkey.Opt{})
	// #endregion hotkey-field
	example.Show("hotkey-field", 440, 100, node)
}

func alternate() {
	// #region hotkey-field-alternate
	node := hotkey.New(
		"Command", "Ctrl+Shift+P",
		hotkey.Opt{Placeholder: "Press a shortcut"},
	)
	// #endregion hotkey-field-alternate
	example.Show("hotkey-field", 440, 100, node)
}
