// SPDX-License-Identifier: GPL-3.0-or-later

// Command pie-menu-show arranges tool choices around a radial menu.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/pie"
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
		label.New("Radial mode menu", label.Opt{}),
	)
	pie.PieMenuShow(
		app.Ctx,
		[]menu.MenuItem{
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
		label.New("Choose a selection mode", label.Opt{}),
	)
	pie.PieMenuShow(
		app.Ctx,
		[]menu.MenuItem{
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
