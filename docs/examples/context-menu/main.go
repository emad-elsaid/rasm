// SPDX-License-Identifier: GPL-3.0-or-later

// Command context-menu opens actions on a right-click.
package main

import (
	application "github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region context-menu
	var app *application.App
	target := kit.NewLabel("Right-click here", kit.LabelOpts{})
	kit.On(target, kit.Handlers{
		Press: func(source kit.Widget, _ int, button, x, y int) {
			if button == 2 {
				menus.MenuShow(
					app.Ctx,
					source,
					[]menus.MenuItem{
						{Text: "Inspect"},
						{Text: "Duplicate"},
					},
					menus.MenuOpts{
						Title: "Object",
						At:    &[2]int{x, y},
					},
				)
			}
		},
	})
	app = application.NewAppWith(
		"Context menu",
		[2]int{520, 220},
		application.AppOpts{Padding: new(16)},
		target,
	)
	// #endregion context-menu
	example.Run(app)
}

func alternate() {
	// #region context-menu-alternate
	var app *application.App
	target := kit.NewLabel("Right-click canvas", kit.LabelOpts{})
	kit.On(target, kit.Handlers{
		Press: func(source kit.Widget, _ int, button, x, y int) {
			if button == 2 {
				menus.MenuShow(
					app.Ctx,
					source,
					[]menus.MenuItem{
						{Text: "Add note"},
						{Text: "Clear canvas"},
					},
					menus.MenuOpts{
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
	app = application.NewAppWith(
		"Canvas context menu",
		[2]int{520, 220},
		application.AppOpts{Padding: new(16)},
		target,
	)
	// #endregion context-menu-alternate
	example.Run(app)
}
