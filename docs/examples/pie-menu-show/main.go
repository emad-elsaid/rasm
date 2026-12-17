// SPDX-License-Identifier: GPL-3.0-or-later

// Command pie-menu-show arranges tool choices around a radial menu.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	uimenus "github.com/emad-elsaid/bui-go/ui/menus"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region pie-menu-show
	app := ui.NewAppWith(
		"Pie menu",
		[2]int{520, 320},
		ui.AppOpts{Padding: new(16)},
		uiwidgets.Label("Radial mode menu", uiwidgets.LabelOpts{}),
	)
	uimenus.PieMenuShow(
		app.Ctx,
		[]uimenus.MenuItem{
			{Text: "Move"},
			{Text: "Rotate"},
			{Text: "Scale"},
			{Text: "View"},
		},
		"Tool",
		260,
		160,
	)
	// #endregion pie-menu-show
	example.Run(app)
}

func alternate() {
	// #region pie-menu-show-alternate
	app := ui.NewAppWith(
		"Selection pie",
		[2]int{520, 320},
		ui.AppOpts{Padding: new(16)},
		uiwidgets.Label("Choose a selection mode", uiwidgets.LabelOpts{}),
	)
	uimenus.PieMenuShow(
		app.Ctx,
		[]uimenus.MenuItem{
			{Text: "Select all"},
			{Text: "Invert"},
			{Text: "None"},
			{Text: "By type"},
		},
		"Selection",
		kit.PlaceNone,
		kit.PlaceNone,
	)
	// #endregion pie-menu-show-alternate
	example.Run(app)
}
