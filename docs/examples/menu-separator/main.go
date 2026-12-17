// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-separator divides related menu commands into groups.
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
	// #region menu-separator
	items := []uimenus.MenuItem{
		{Text: "New", OnClick: func() { println("New file") }},
		{Text: "Open", OnClick: func() { println("Open file") }},
		uimenus.MenuSeparator(),
		{Text: "Quit", OnClick: func() { println("Quit") }},
	}
	button := uimenus.MenuButton("File", items, uimenus.MenuButtonOpts{})
	// #endregion menu-separator
	example.Show("Menu separator", 400, 140, button)
}

func alternate() {
	// #region menu-separator-alternate
	items := []uimenus.MenuItem{
		{Text: "Cut", Shortcut: "Ctrl X"},
		{Text: "Copy", Shortcut: "Ctrl C"},
		uimenus.MenuSeparator(),
		{Text: "Select all", Shortcut: "Ctrl A"},
	}
	button := uimenus.MenuButton(
		"Edit",
		items,
		uimenus.MenuButtonOpts{},
	)
	// #endregion menu-separator-alternate
	example.Show("Edit menu separator", 400, 140, button)
}
