// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover opens display settings from a button.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region popover
	settings := rasm.Init(&popover.Popover{
		Text: "Settings",
		Icon: icons.Preferences(),
		Content: []rasm.Widget{
			rasm.Init(&checkbox.Checkbox{Label: "Wireframe", Value: 1}),
			rasm.Init(&text.Text{Text: "Viewport options"}),
		},
	})
	// #endregion popover
	example.Show("Popover", 520, 180, settings)
}

func alternate() {
	// #region popover-alternate
	display := rasm.Init(&popover.Popover{
		Text: "Display",
		Icon: icons.HideOff(),
		Content: []rasm.Widget{
			rasm.Init(&checkbox.Checkbox{Label: "Show overlays"}),
			rasm.Init(&checkbox.Checkbox{Label: "Show grid", Value: 1}),
		},
	})
	// #endregion popover-alternate
	example.Show("Display popover", 520, 180, display)
}
