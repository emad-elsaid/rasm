// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-open opens a File menu programmatically.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	uimenus "github.com/emad-elsaid/bui-go/ui/menus"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region menu-open
	items := []uimenus.MenuItem{
		{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", OnClick: func() {}},
		{Text: "Open", Icon: "FILEBROWSER", Shortcut: "Ctrl O", OnClick: func() {}},
		uimenus.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() {}},
	}
	file := uimenus.MenuButton("File", items, uimenus.MenuButtonOpts{})
	bar := uimenus.MenuBar(uimenus.MenuBarOpts{
		Right: []*kit.Node{uiwidgets.Label("ready", uiwidgets.LabelOpts{})},
	}, file)

	app := ui.NewAppWith("Menu", [2]int{620, 260}, ui.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	}, bar)
	uimenus.MenuShow(app.Ctx, nil, items, uimenus.MenuOpts{
		Title: "File",
		At:    &[2]int{16, 42},
	})
	// #endregion menu-open
	example.Run(app)
}
