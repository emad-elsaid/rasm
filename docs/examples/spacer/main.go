// SPDX-License-Identifier: GPL-3.0-or-later

// Command spacer separates the ends of a row with empty space.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region spacer
	root := rasm.Init(&row.Row{
		Items: []flex.Item{{}, flex.Portion(1), {}},
		Content: []rasm.Widget{
			rasm.Init(&text.Text{String: "Start"}),
			rasm.Init(&separator.Separator{Factor: 1.0}),
			rasm.Init(&text.Text{String: "End"}),
		},
	})
	// #endregion spacer
	example.Show("spacer", 420, 120, root)
}

func alternate() {
	// #region spacer-alternate
	root := rasm.Init(&row.Row{
		Items: []flex.Item{{}, flex.Portion(3), {}},
		Content: []rasm.Widget{
			rasm.Init(&text.Text{String: "Start"}),
			rasm.Init(&separator.Separator{Factor: 1.0}),
			rasm.Init(&text.Text{String: "End"}),
		},
	})
	// #endregion spacer-alternate
	example.Show("spacer", 420, 120, root)
}
