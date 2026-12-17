// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-open opens a File menu programmatically.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubar"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
)

func main() {
	// #region menu-open
	items := []menu.MenuItem{
		{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", OnClick: func() {}},
		{Text: "Open", Icon: "FILEBROWSER", Shortcut: "Ctrl O", OnClick: func() {}},
		menu.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() {}},
	}
	file := menubutton.New("File", items, menubutton.Opt{})
	bar := menubar.New(menubar.Opt{
		Right: []kit.Widget{label.New("ready", label.Opt{})},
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
