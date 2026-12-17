// SPDX-License-Identifier: GPL-3.0-or-later

// Command context-menu opens actions on a right-click.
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
	// #region context-menu
	var app *ui.App
	target := uiwidgets.Label("Right-click here", uiwidgets.LabelOpts{})
	ui.On(target, ui.Handlers{
		Press: func(n *kit.Node, _ int, button, x, y int) {
			if button == 2 {
				uimenus.MenuShow(
					app.Ctx,
					n,
					[]uimenus.MenuItem{
						{Text: "Inspect"},
						{Text: "Duplicate"},
					},
					uimenus.MenuOpts{
						Title: "Object",
						At:    &[2]int{x, y},
					},
				)
			}
		},
	})
	app = ui.NewAppWith(
		"Context menu",
		[2]int{520, 220},
		ui.AppOpts{Padding: new(16)},
		target,
	)
	// #endregion context-menu
	example.Run(app)
}

func alternate() {
	// #region context-menu-alternate
	var app *ui.App
	target := uiwidgets.Label("Right-click canvas", uiwidgets.LabelOpts{})
	ui.On(target, ui.Handlers{
		Press: func(n *kit.Node, _ int, button, x, y int) {
			if button == 2 {
				uimenus.MenuShow(
					app.Ctx,
					n,
					[]uimenus.MenuItem{
						{Text: "Add note"},
						{Text: "Clear canvas"},
					},
					uimenus.MenuOpts{
						Title: "Canvas",
						At:    &[2]int{x, y},
						OnPick: func(text string) {
							println("Canvas action:", text)
						},
					},
				)
			}
		},
	})
	app = ui.NewAppWith(
		"Canvas context menu",
		[2]int{520, 220},
		ui.AppOpts{Padding: new(16)},
		target,
	)
	// #endregion context-menu-alternate
	example.Run(app)
}
