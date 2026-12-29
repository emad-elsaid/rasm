// SPDX-License-Identifier: GPL-3.0-or-later

// Command tooltip displays a tooltip.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

func main() {
	// #region tooltip
	node := rasm.Init(&button.Button{
		String: "Save",
		Tooltip: rasm.Init(&column.Column{
			Content: []rasm.Widget{
				image.IconLabel(icons.Info(), &text.Text{String: "Save document", Bold: true}),
				rasm.Init(&text.Text{String: "Ctrl+S", Muted: true}),
			},
		}),
	})
	preview := rasm.Init(&tooltip.Tooltip{Content: tooltip.Text("Save the current document\nCtrl+S")})
	// #endregion tooltip
	example.Show("tooltip", 440, 180, node, preview)
}
