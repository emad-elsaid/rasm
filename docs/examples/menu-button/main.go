// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-button opens commands and submenus from a button.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region menu-button
	button := menus.NewMenuButton(
		"Edit",
		[]menus.MenuItem{
			{
				Text:     "Undo",
				Shortcut: "Ctrl Z",
				OnClick:  func() { println("Undo selected") },
			},
			{Text: "Redo", Disabled: true},
		},
		menus.MenuButtonOpts{Icon: "MENU"},
	)
	// #endregion menu-button
	example.Show("Menu button", 420, 120, button)
}

func alternate() {
	// #region menu-button-alternate
	button := menus.NewMenuButton(
		"File",
		[]menus.MenuItem{
			{Text: "Open", Shortcut: "Ctrl O"},
			{
				Text: "Export",
				Sub: []menus.MenuItem{
					{Text: "PNG"},
					{Text: "SVG"},
				},
			},
		},
		menus.MenuButtonOpts{Icon: "FILE"},
	)
	// #endregion menu-button-alternate
	example.Show("Menu button alternate", 420, 120, button)
}
