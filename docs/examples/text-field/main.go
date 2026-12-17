// SPDX-License-Identifier: GPL-3.0-or-later

// Command text-field edits an object name with placeholder text.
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
	// #region text-field
	node := uiwidgets.TextField(
		"Name", "Cube",
		uiwidgets.TextOpts{Placeholder: "Object name"},
	)
	// #endregion text-field
	example.Show("text-field", 440, 100, node)
}

func alternate() {
	// #region text-field-alternate
	node := uiwidgets.TextField(
		"Object name", "",
		uiwidgets.TextOpts{
			Placeholder: "Type a name…",
			Icon:        "OBJECT_DATA",
			Live:        true,
		},
	)
	// #endregion text-field-alternate
	example.Show("text-field", 440, 100, node)
}
