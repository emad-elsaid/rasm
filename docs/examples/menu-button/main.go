// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-button opens commands and submenus from a button.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region menu-button
	button := rasm.Init(&menubutton.Menubutton{
		Text: "Edit",
		Items: []menu.Item{
			{
				Text:     "Undo",
				Shortcut: "Ctrl Z",
				OnClick:  func() { println("Undo selected") },
			},
			{Text: "Redo", Disabled: true},
		},
		Icon: icons.MenuPanel(),
	})
	// #endregion menu-button
	example.Show("Menu button", 420, 120, button)
}

func alternate() {
	// #region menu-button-alternate
	button := rasm.Init(&menubutton.Menubutton{
		Text: "File",
		Items: []menu.Item{
			{Text: "Open", Shortcut: "Ctrl O"},
			{
				Text: "Export",
				Sub: []menu.Item{
					{Text: "PNG"},
					{Text: "SVG"},
				},
			},
		},
		Icon: icons.File(),
	})
	// #endregion menu-button-alternate
	example.Show("Menu button alternate", 420, 120, button)
}
