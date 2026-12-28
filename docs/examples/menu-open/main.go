// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-open opens a File menu programmatically.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubar"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region menu-open
	items := []menu.Item{
		{Text: "New", Icon: icons.FileNew(), Shortcut: "Ctrl N", OnClick: func() {}},
		{Text: "Open", Icon: icons.Filebrowser(), Shortcut: "Ctrl O", OnClick: func() {}},
		menu.Separator(),
		{Text: "Quit", Icon: icons.X(), OnClick: func() {}},
	}
	file := &menubutton.Menubutton{Caption: text.Text{Text: "File"}, Items: items}
	bar := &menubar.Menubar{Right: []rasm.Widget{&text.Text{Text: "ready"}}, Content: []rasm.Widget{file}}

	a := app.New()
	window := a.NewWindowWith(
		"Menu",
		[2]int{620, 260},
		app.Opts{},
		&column.Column{Padding: 16, Content: []rasm.Widget{bar}},
	)
	popup := menu.Menu{
		Title: "File",
		Items: items,
	}
	popup.OpenAt(window.Ctx, nil, 16, 42)
	// #endregion menu-open
	example.Run(window)
}
