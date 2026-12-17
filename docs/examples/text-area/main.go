// SPDX-License-Identifier: GPL-3.0-or-later

// Command text-area edits multiline scene notes.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region text-area
	node := textarea.New("Notes for this scene", textarea.Opt{})
	// #endregion text-area
	example.Show("text-area", 440, 100, node)
}

func alternate() {
	// #region text-area-alternate
	node := textarea.New(
		"Rendered with a larger editor.",
		textarea.Opt{Rows: 6},
	)
	// #endregion text-area-alternate
	example.Show("text-area", 440, 150, node)
}
