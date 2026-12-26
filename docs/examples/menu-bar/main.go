// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-bar groups file and edit commands in a menu bar.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubar"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region menu-bar
	file := menubutton.New(
		"File",
		[]menu.Item{{Text: "New"}, {Text: "Open"}},
		menubutton.Opt{},
	)
	status := text.New("Ready", text.Opt{})
	bar := menubar.New(
		menubar.Opt{Right: []rasm.Widget{status}},
		file,
	)
	// #endregion menu-bar
	example.Show("Menu bar", 620, 120, bar)
}

func alternate() {
	// #region menu-bar-alternate
	file := menubutton.New(
		"File",
		[]menu.Item{{Text: "New"}, {Text: "Open"}},
		menubutton.Opt{},
	)
	edit := menubutton.New(
		"Edit",
		[]menu.Item{{
			Text:    "Undo",
			OnClick: func() { println("Undo selected") },
		}},
		menubutton.Opt{},
	)
	status := text.New("Unsaved changes", text.Opt{})
	bar := menubar.New(
		menubar.Opt{Right: []rasm.Widget{status}},
		file,
		edit,
	)
	// #endregion menu-bar-alternate
	example.Show("Menu bar alternate", 620, 120, bar)
}
