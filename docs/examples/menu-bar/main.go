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
	file := rasm.Init(&menubutton.Menubutton{Text: "File", Items: []menu.Item{{Text: "New"}, {Text: "Open"}}})
	status := rasm.Init(&text.Text{Text: "Ready"})
	bar := rasm.Init(&menubar.Menubar{Right: []rasm.Widget{status}, Content: []rasm.Widget{file}})
	// #endregion menu-bar
	example.Show("Menu bar", 620, 120, bar)
}

func alternate() {
	// #region menu-bar-alternate
	file := rasm.Init(&menubutton.Menubutton{Text: "File", Items: []menu.Item{{Text: "New"}, {Text: "Open"}}})
	edit := rasm.Init(&menubutton.Menubutton{
		Text: "Edit",
		Items: []menu.Item{{
			Text:    "Undo",
			OnClick: func() { println("Undo selected") },
		}},
	})
	status := rasm.Init(&text.Text{Text: "Unsaved changes"})
	bar := rasm.Init(&menubar.Menubar{Right: []rasm.Widget{status}, Content: []rasm.Widget{file, edit}})
	// #endregion menu-bar-alternate
	example.Show("Menu bar alternate", 620, 120, bar)
}
