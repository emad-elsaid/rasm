// SPDX-License-Identifier: GPL-3.0-or-later

// Command pie-menu-show arranges tool choices around a radial menu.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region pie-menu-show
	app := app.NewAppWith(
		"Pie menu",
		[2]int{520, 320},
		app.AppOpts{Padding: new(16)},
		kit.NewLabel("Radial mode menu", kit.LabelOpts{}),
	)
	menus.PieMenuShow(
		app.Ctx,
		[]menus.MenuItem{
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
	app := app.NewAppWith(
		"Selection pie",
		[2]int{520, 320},
		app.AppOpts{Padding: new(16)},
		kit.NewLabel("Choose a selection mode", kit.LabelOpts{}),
	)
	menus.PieMenuShow(
		app.Ctx,
		[]menus.MenuItem{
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
