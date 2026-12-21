// SPDX-License-Identifier: GPL-3.0-or-later

// Command context-menu opens actions on a right-click.
package main

import (
	"github.com/emad-elsaid/rasm"
	application "github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region context-menu
	var app *application.App

	target := label.New("Right-click here", label.Opt{})
	rasm.On(target, rasm.Handlers{
		Press: func(source rasm.Widget, _ int, button, x, y int) {
			if button == 2 {
				menu.Show(
					app.Ctx,
					source,
					[]menu.Item{
						{Text: "Inspect"},
						{Text: "Duplicate"},
					},
					menu.Opts{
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
		application.Opts{Padding: new(16)},
		target,
	)
	// #endregion context-menu
	example.Run(app)
}

func alternate() {
	// #region context-menu-alternate
	var app *application.App

	target := label.New("Right-click canvas", label.Opt{})
	rasm.On(target, rasm.Handlers{
		Press: func(source rasm.Widget, _ int, button, x, y int) {
			if button == 2 {
				menu.Show(
					app.Ctx,
					source,
					[]menu.Item{
						{Text: "Add note"},
						{Text: "Clear canvas"},
					},
					menu.Opts{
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
		application.Opts{Padding: new(16)},
		target,
	)
	// #endregion context-menu-alternate
	example.Run(app)
}
