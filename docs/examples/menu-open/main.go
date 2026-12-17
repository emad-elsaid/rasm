// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-open opens a File menu programmatically.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
)

func main() {
	// #region menu-open
	items := []menus.MenuItem{
		{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", OnClick: func() {}},
		{Text: "Open", Icon: "FILEBROWSER", Shortcut: "Ctrl O", OnClick: func() {}},
		menus.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() {}},
	}
	file := menus.NewMenuButton("File", items, menus.MenuButtonOpts{})
	bar := menus.NewMenuBar(menus.MenuBarOpts{
		Right: []kit.Widget{kit.NewLabel("ready", kit.LabelOpts{})},
	}, file)

	app := app.NewAppWith("Menu", [2]int{620, 260}, app.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	}, bar)
	menus.MenuShow(app.Ctx, nil, items, menus.MenuOpts{
		Title: "File",
		At:    &[2]int{16, 42},
	})
	// #endregion menu-open
	example.Run(app)
}
