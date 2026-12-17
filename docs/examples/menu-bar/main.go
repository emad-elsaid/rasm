// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-bar groups file and edit commands in a menu bar.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region menu-bar
	file := menus.NewMenuButton(
		"File",
		[]menus.MenuItem{{Text: "New"}, {Text: "Open"}},
		menus.MenuButtonOpts{},
	)
	status := kit.NewLabel("Ready", kit.LabelOpts{})
	bar := menus.NewMenuBar(
		menus.MenuBarOpts{Right: []kit.Widget{status}},
		file,
	)
	// #endregion menu-bar
	example.Show("Menu bar", 620, 120, bar)
}

func alternate() {
	// #region menu-bar-alternate
	file := menus.NewMenuButton(
		"File",
		[]menus.MenuItem{{Text: "New"}, {Text: "Open"}},
		menus.MenuButtonOpts{},
	)
	edit := menus.NewMenuButton(
		"Edit",
		[]menus.MenuItem{{
			Text:    "Undo",
			OnClick: func() { println("Undo selected") },
		}},
		menus.MenuButtonOpts{},
	)
	status := kit.NewLabel("Unsaved changes", kit.LabelOpts{})
	bar := menus.NewMenuBar(
		menus.MenuBarOpts{Right: []kit.Widget{status}},
		file,
		edit,
	)
	// #endregion menu-bar-alternate
	example.Show("Menu bar alternate", 620, 120, bar)
}
