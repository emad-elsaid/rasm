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
	file := &menubutton.Menubutton{Caption: text.Text{Text: "File"}, Items: []menu.Item{{Text: "New"}, {Text: "Open"}}}

	status := &text.Text{Text: "Ready"}
	bar := &menubar.Menubar{Right: []rasm.Widget{status}, Content: []rasm.Widget{file}}
	// #endregion menu-bar
	example.Show("Menu bar", 620, 120, bar)
}

func alternate() {
	// #region menu-bar-alternate
	file := &menubutton.Menubutton{Caption: text.Text{Text: "File"}, Items: []menu.Item{{Text: "New"}, {Text: "Open"}}}

	edit := &menubutton.Menubutton{
		Caption: text.Text{Text: "Edit"},
		Items: []menu.Item{{
			Text:    "Undo",
			OnClick: func() { println("Undo selected") },
		}},
	}
	status := &text.Text{Text: "Unsaved changes"}
	bar := &menubar.Menubar{Right: []rasm.Widget{status}, Content: []rasm.Widget{file, edit}}
	// #endregion menu-bar-alternate
	example.Show("Menu bar alternate", 620, 120, bar)
}
