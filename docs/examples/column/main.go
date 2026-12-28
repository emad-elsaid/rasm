// SPDX-License-Identifier: GPL-3.0-or-later

// Command column stacks controls vertically with configurable spacing.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region column
	root := rasm.Init(
		&column.Column{
			Content: []rasm.Widget{rasm.Init(&text.Text{String: "First"}), rasm.Init(&text.Text{String: "Second"})},
		},
	)
	// #endregion column
	example.Show("column", 360, 160, root)
}

func alternate() {
	// #region column-alternate
	root := rasm.Init(&column.Column{
		Spacing: 16,
		Padding: 12,
		Content: []rasm.Widget{rasm.Init(&text.Text{String: "First"}), rasm.Init(&text.Text{String: "Second"})},
	})
	// #endregion column-alternate
	example.Show("column", 360, 160, root)
}
