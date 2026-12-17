// SPDX-License-Identifier: GPL-3.0-or-later

// Command hotkey-field captures a keyboard shortcut.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/text"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region hotkey-field
	node := text.NewHotkeyField("Search", "Ctrl+F")
	// #endregion hotkey-field
	example.Show("hotkey-field", 440, 100, node)
}

func alternate() {
	// #region hotkey-field-alternate
	node := text.NewHotkeyField(
		"Command", "Ctrl+Shift+P",
		text.TextOpts{Placeholder: "Press a shortcut"},
	)
	// #endregion hotkey-field-alternate
	example.Show("hotkey-field", 440, 100, node)
}
