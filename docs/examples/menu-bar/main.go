// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-bar groups file and edit commands in a menu bar.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubar"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region menu-bar
	file := menubutton.New(
		"File",
		[]menu.MenuItem{{Text: "New"}, {Text: "Open"}},
		menubutton.Opt{},
	)
	status := label.New("Ready", label.Opt{})
	bar := menubar.New(
		menubar.Opt{Right: []kit.Widget{status}},
		file,
	)
	// #endregion menu-bar
	example.Show("Menu bar", 620, 120, bar)
}

func alternate() {
	// #region menu-bar-alternate
	file := menubutton.New(
		"File",
		[]menu.MenuItem{{Text: "New"}, {Text: "Open"}},
		menubutton.Opt{},
	)
	edit := menubutton.New(
		"Edit",
		[]menu.MenuItem{{
			Text:    "Undo",
			OnClick: func() { println("Undo selected") },
		}},
		menubutton.Opt{},
	)
	status := label.New("Unsaved changes", label.Opt{})
	bar := menubar.New(
		menubar.Opt{Right: []kit.Widget{status}},
		file,
		edit,
	)
	// #endregion menu-bar-alternate
	example.Show("Menu bar alternate", 620, 120, bar)
}
