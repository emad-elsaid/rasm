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
	settings := &popover.Popover{
		Caption: text.Text{Text: "Settings", Icon: icons.Preferences()},
		Content: []rasm.Widget{
			&checkbox.Checkbox{Label: text.Text{Text: "Wireframe"}, Value: 1},
			&text.Text{Text: "Viewport options"},
		},
	}
	// #endregion popover
	example.Show("Popover", 520, 180, settings)
}

func alternate() {
	// #region popover-alternate
	display := &popover.Popover{
		Caption: text.Text{Text: "Display", Icon: icons.HideOff()},
		Content: []rasm.Widget{
			&checkbox.Checkbox{Label: text.Text{Text: "Show overlays"}},
			&checkbox.Checkbox{Label: text.Text{Text: "Show grid"}, Value: 1},
		},
	}
	// #endregion popover-alternate
	example.Show("Display popover", 520, 180, display)
}
