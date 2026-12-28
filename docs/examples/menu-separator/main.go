// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-separator divides related menu commands into groups.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region menu-separator
	items := []menu.Item{
		{Text: "New", OnClick: func() { println("New file") }},
		{Text: "Open", OnClick: func() { println("Open file") }},
		menu.Separator(),
		{Text: "Quit", OnClick: func() { println("Quit") }},
	}
	button := rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "File"}, Items: items})
	// #endregion menu-separator
	example.Show("Menu separator", 400, 140, button)
}

func alternate() {
	// #region menu-separator-alternate
	items := []menu.Item{
		{Text: "Cut", Shortcut: "Ctrl X"},
		{Text: "Copy", Shortcut: "Ctrl C"},
		menu.Separator(),
		{Text: "Select all", Shortcut: "Ctrl A"},
	}
	button := rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "Edit"}, Items: items})
	// #endregion menu-separator-alternate
	example.Show("Edit menu separator", 400, 140, button)
}
