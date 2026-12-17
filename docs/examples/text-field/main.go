// SPDX-License-Identifier: GPL-3.0-or-later

// Command text-field edits an object name with placeholder text.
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
	// #region text-field
	node := text.NewTextField(
		"Name", "Cube",
		text.TextOpts{Placeholder: "Object name"},
	)
	// #endregion text-field
	example.Show("text-field", 440, 100, node)
}

func alternate() {
	// #region text-field-alternate
	node := text.NewTextField(
		"Object name", "",
		text.TextOpts{
			Placeholder: "Type a name…",
			Icon:        "OBJECT_DATA",
			Live:        true,
		},
	)
	// #endregion text-field-alternate
	example.Show("text-field", 440, 100, node)
}
