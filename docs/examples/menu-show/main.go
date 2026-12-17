// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-show opens a menu at fixed coordinates or beside a label.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region menu-show
	app := app.NewAppWith(
		"MenuShow",
		[2]int{520, 260},
		app.AppOpts{Padding: new(16)},
		kit.NewLabel("Menu is open", kit.LabelOpts{}),
	)
	menus.MenuShow(
		app.Ctx,
		nil,
		[]menus.MenuItem{
			{Text: "First"},
			menus.MenuSeparator(),
			{Text: "Second"},
		},
		menus.MenuOpts{
			Title: "Actions",
			At:    &[2]int{20, 48},
			OnPick: func(text string) {
				println("Selected:", text)
			},
		},
	)
	// #endregion menu-show
	example.Run(app)
}

func alternate() {
	// #region menu-show-alternate
	owner := kit.NewLabel("Open commands", kit.LabelOpts{})
	app := app.NewAppWith(
		"Anchored menu",
		[2]int{520, 260},
		app.AppOpts{Padding: new(16)},
		owner,
	)
	menus.MenuShow(
		app.Ctx,
		owner,
		[]menus.MenuItem{{
			Text: "Share",
			Sub: []menus.MenuItem{
				{Text: "Copy link"},
				{Text: "Send by email"},
			},
		}},
		menus.MenuOpts{
			Title: "Document",
			OnPick: func(text string) {
				println("Selected:", text)
			},
		},
	)
	// #endregion menu-show-alternate
	example.Run(app)
}
