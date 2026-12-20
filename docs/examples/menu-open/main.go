// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-open opens a File menu programmatically.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubar"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
)

func main() {
	// #region menu-open
	items := []menu.MenuItem{
		{Text: "New", Icon: icons.FileNew, Shortcut: "Ctrl N", OnClick: func() {}},
		{Text: "Open", Icon: icons.Filebrowser, Shortcut: "Ctrl O", OnClick: func() {}},
		menu.MenuSeparator(),
		{Text: "Quit", Icon: icons.X, OnClick: func() {}},
	}
	file := menubutton.New("File", items, menubutton.Opt{})
	bar := menubar.New(menubar.Opt{
		Right: []rasm.Widget{label.New("ready", label.Opt{})},
	}, file)

	app := app.NewAppWith("Menu", [2]int{620, 260}, app.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	}, bar)
	menu.MenuShow(app.Ctx, nil, items, menu.MenuOpts{
		Title: "File",
		At:    &[2]int{16, 42},
	})
	// #endregion menu-open
	example.Run(app)
}
