// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-button opens commands and submenus from a button.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uimenus "github.com/emad-elsaid/bui-go/ui/menus"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region menu-button
	button := uimenus.MenuButton(
		"Edit",
		[]uimenus.MenuItem{
			{
				Text:     "Undo",
				Shortcut: "Ctrl Z",
				OnClick:  func() { println("Undo selected") },
			},
			{Text: "Redo", Disabled: true},
		},
		uimenus.MenuButtonOpts{Icon: "MENU"},
	)
	// #endregion menu-button
	example.Show("Menu button", 420, 120, button)
}

func alternate() {
	// #region menu-button-alternate
	button := uimenus.MenuButton(
		"File",
		[]uimenus.MenuItem{
			{Text: "Open", Shortcut: "Ctrl O"},
			{
				Text: "Export",
				Sub: []uimenus.MenuItem{
					{Text: "PNG"},
					{Text: "SVG"},
				},
			},
		},
		uimenus.MenuButtonOpts{Icon: "FILE"},
	)
	// #endregion menu-button-alternate
	example.Show("Menu button alternate", 420, 120, button)
}
