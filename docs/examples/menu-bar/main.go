// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-bar groups file and edit commands in a menu bar.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	uimenus "github.com/emad-elsaid/bui-go/ui/menus"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region menu-bar
	file := uimenus.MenuButton(
		"File",
		[]uimenus.MenuItem{{Text: "New"}, {Text: "Open"}},
		uimenus.MenuButtonOpts{},
	)
	status := uiwidgets.Label("Ready", uiwidgets.LabelOpts{})
	bar := uimenus.MenuBar(
		uimenus.MenuBarOpts{Right: []*kit.Node{status}},
		file,
	)
	// #endregion menu-bar
	example.Show("Menu bar", 620, 120, bar)
}

func alternate() {
	// #region menu-bar-alternate
	file := uimenus.MenuButton(
		"File",
		[]uimenus.MenuItem{{Text: "New"}, {Text: "Open"}},
		uimenus.MenuButtonOpts{},
	)
	edit := uimenus.MenuButton(
		"Edit",
		[]uimenus.MenuItem{{
			Text:    "Undo",
			OnClick: func() { println("Undo selected") },
		}},
		uimenus.MenuButtonOpts{},
	)
	status := uiwidgets.Label("Unsaved changes", uiwidgets.LabelOpts{})
	bar := uimenus.MenuBar(
		uimenus.MenuBarOpts{Right: []*kit.Node{status}},
		file,
		edit,
	)
	// #endregion menu-bar-alternate
	example.Show("Menu bar alternate", 620, 120, bar)
}
