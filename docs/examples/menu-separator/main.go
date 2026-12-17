// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-separator divides related menu commands into groups.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region menu-separator
	items := []menu.MenuItem{
		{Text: "New", OnClick: func() { println("New file") }},
		{Text: "Open", OnClick: func() { println("Open file") }},
		menu.MenuSeparator(),
		{Text: "Quit", OnClick: func() { println("Quit") }},
	}
	button := menubutton.New("File", items, menubutton.Opt{})
	// #endregion menu-separator
	example.Show("Menu separator", 400, 140, button)
}

func alternate() {
	// #region menu-separator-alternate
	items := []menu.MenuItem{
		{Text: "Cut", Shortcut: "Ctrl X"},
		{Text: "Copy", Shortcut: "Ctrl C"},
		menu.MenuSeparator(),
		{Text: "Select all", Shortcut: "Ctrl A"},
	}
	button := menubutton.New(
		"Edit",
		items,
		menubutton.Opt{},
	)
	// #endregion menu-separator-alternate
	example.Show("Edit menu separator", 400, 140, button)
}
