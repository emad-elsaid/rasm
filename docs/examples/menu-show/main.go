// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-show opens a menu at fixed coordinates or beside a label.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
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
		label.New("Menu is open", label.Opt{}),
	)
	menu.MenuShow(
		app.Ctx,
		nil,
		[]menu.MenuItem{
			{Text: "First"},
			menu.MenuSeparator(),
			{Text: "Second"},
		},
		menu.MenuOpts{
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
	owner := label.New("Open commands", label.Opt{})
	app := app.NewAppWith(
		"Anchored menu",
		[2]int{520, 260},
		app.AppOpts{Padding: new(16)},
		owner,
	)
	menu.MenuShow(
		app.Ctx,
		owner,
		[]menu.MenuItem{{
			Text: "Share",
			Sub: []menu.MenuItem{
				{Text: "Copy link"},
				{Text: "Send by email"},
			},
		}},
		menu.MenuOpts{
			Title: "Document",
			OnPick: func(text string) {
				println("Selected:", text)
			},
		},
	)
	// #endregion menu-show-alternate
	example.Run(app)
}
