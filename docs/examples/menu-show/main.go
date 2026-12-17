// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-show opens a menu at fixed coordinates or beside a label.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uimenus "github.com/emad-elsaid/bui-go/ui/menus"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region menu-show
	app := ui.NewAppWith(
		"MenuShow",
		[2]int{520, 260},
		ui.AppOpts{Padding: new(16)},
		uiwidgets.Label("Menu is open", uiwidgets.LabelOpts{}),
	)
	uimenus.MenuShow(
		app.Ctx,
		nil,
		[]uimenus.MenuItem{
			{Text: "First"},
			uimenus.MenuSeparator(),
			{Text: "Second"},
		},
		uimenus.MenuOpts{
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
	owner := uiwidgets.Label("Open commands", uiwidgets.LabelOpts{})
	app := ui.NewAppWith(
		"Anchored menu",
		[2]int{520, 260},
		ui.AppOpts{Padding: new(16)},
		owner,
	)
	uimenus.MenuShow(
		app.Ctx,
		owner,
		[]uimenus.MenuItem{{
			Text: "Share",
			Sub: []uimenus.MenuItem{
				{Text: "Copy link"},
				{Text: "Send by email"},
			},
		}},
		uimenus.MenuOpts{
			Title: "Document",
			OnPick: func(text string) {
				println("Selected:", text)
			},
		},
	)
	// #endregion menu-show-alternate
	example.Run(app)
}
