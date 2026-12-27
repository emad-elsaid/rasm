// SPDX-License-Identifier: GPL-3.0-or-later

// Command text-field edits an object name with placeholder text.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region text-field
	node := rasm.Init(&textfield.TextField{Label: "Name", Text: "Cube", Placeholder: "Object name"})
	// #endregion text-field
	example.Show("text-field", 440, 100, node)
}

func alternate() {
	// #region text-field-alternate
	node := rasm.Init(
		&textfield.TextField{Label: "Object name", Placeholder: "Type a name…", Icon: icons.ObjectData(), Live: true},
	)
	// #endregion text-field-alternate
	example.Show("text-field", 440, 100, node)
}
