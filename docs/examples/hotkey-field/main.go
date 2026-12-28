// SPDX-License-Identifier: GPL-3.0-or-later

// Command hotkey-field captures a keyboard shortcut.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region hotkey-field
	node := rasm.Init(&hotkey.Hotkey{Label: "Search", Text: "Ctrl+F"})
	// #endregion hotkey-field
	example.Show("hotkey-field", 440, 100, node)
}

func alternate() {
	// #region hotkey-field-alternate
	node := rasm.Init(&hotkey.Hotkey{Label: "Command", Text: "Ctrl+Shift+P", Placeholder: "Press a shortcut"})
	// #endregion hotkey-field-alternate
	example.Show("hotkey-field", 440, 100, node)
}
