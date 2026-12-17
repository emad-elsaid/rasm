// SPDX-License-Identifier: GPL-3.0-or-later

// Command text-area edits multiline scene notes.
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
	// #region text-area
	node := text.NewTextArea("Notes for this scene")
	// #endregion text-area
	example.Show("text-area", 440, 100, node)
}

func alternate() {
	// #region text-area-alternate
	node := text.NewTextArea(
		"Rendered with a larger editor.",
		text.TextAreaOpts{Rows: 6},
	)
	// #endregion text-area-alternate
	example.Show("text-area", 440, 150, node)
}
