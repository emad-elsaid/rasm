// SPDX-License-Identifier: GPL-3.0-or-later

// Command text-area edits multiline scene notes.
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
	// #region text-area
	node := uiwidgets.TextArea("Notes for this scene")
	// #endregion text-area
	example.Show("text-area", 440, 100, node)
}

func alternate() {
	// #region text-area-alternate
	node := uiwidgets.TextArea(
		"Rendered with a larger editor.",
		uiwidgets.TextAreaOpts{Rows: 6},
	)
	// #endregion text-area-alternate
	example.Show("text-area", 440, 150, node)
}
