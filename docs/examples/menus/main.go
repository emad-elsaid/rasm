// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	uimenus "github.com/emad-elsaid/bui-go/ui/menus"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region menus
	file := uimenus.MenuButton("File", []uimenus.MenuItem{
		{Text: "New", Icon: "FILE_NEW", Shortcut: "Ctrl N", OnClick: func() {}},
		{Text: "Open", Icon: "FILEBROWSER", Shortcut: "Ctrl O", OnClick: func() {}},
		uimenus.MenuSeparator(),
		{Text: "Quit", Icon: "X", OnClick: func() {}},
	}, uimenus.MenuButtonOpts{})

	bar := uimenus.MenuBar(uimenus.MenuBarOpts{
		Right: []*kit.Node{
			uiwidgets.Label("ready", uiwidgets.LabelOpts{}),
		},
	}, file)
	// #endregion menus
	example.Show("menus", 620, 140, bar)
}
