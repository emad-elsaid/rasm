// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-button opens commands and submenus from a button.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region menu-button
	button := &menubutton.Menubutton{
		Caption: text.Text{Text: "Edit", Icon: icons.MenuPanel()},
		Items: []menu.Item{
			{
				Text:     "Undo",
				Shortcut: "Ctrl Z",
				OnClick:  func() { println("Undo selected") },
			},
			{Text: "Redo", Disabled: true},
		},
	}
	// #endregion menu-button
	example.Show("Menu button", 420, 120, button)
}

func alternate() {
	// #region menu-button-alternate
	button := &menubutton.Menubutton{
		Caption: text.Text{Text: "File", Icon: icons.File()},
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
	}
	// #endregion menu-button-alternate
	example.Show("Menu button alternate", 420, 120, button)
}
