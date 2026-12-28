// SPDX-License-Identifier: GPL-3.0-or-later

// Command row shares horizontal space between a name and a value.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region row
	root := rasm.Init(
		&row.Row{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Name"}), rasm.Init(&text.Text{String: "Value"})}},
	)
	// #endregion row
	example.Show("row", 420, 120, root)
}

func alternate() {
	// #region row-alternate
	root := rasm.Init(&row.Row{
		Items:   []flex.Item{{}},
		Spacing: 16,
		Padding: 8,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{String: "Name"}),
			rasm.Init(&text.Text{String: "Value fills the remaining width"}),
		},
	})
	// #endregion row-alternate
	example.Show("row", 420, 120, root)
}
