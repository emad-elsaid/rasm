// SPDX-License-Identifier: GPL-3.0-or-later

// Command separator divides two sections of a column.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region separator
	root := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{String: "Section one"}),
			rasm.Init(&separator.Separator{Line: true}),
			rasm.Init(&text.Text{String: "Section two"}),
		},
	})
	// #endregion separator
	example.Show("separator", 360, 160, root)
}

func alternate() {
	// #region separator-alternate
	factor := 1.5
	root := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{String: "Section one"}),
			rasm.Init(&separator.Separator{Factor: factor}),
			rasm.Init(&text.Text{String: "Section two"}),
		},
	})
	// #endregion separator-alternate
	example.Show("separator", 360, 160, root)
}
