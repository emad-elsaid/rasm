// SPDX-License-Identifier: GPL-3.0-or-later

// Command context-menu opens actions on a right-click.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region context-menu
	var window *app.Window

	target := rasm.Init(&text.Text{Text: "Right-click here"})
	rasm.On(target, rasm.Handlers{
		Press: func(source rasm.Widget, _ int, button, x, y int) {
			if button == 2 {
				menu.Show(
					window.Ctx,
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

	window = app.New().NewWindowWith(
		"Context menu",
		[2]int{520, 220},
		app.Opts{},
		rasm.Init(&column.Column{Padding: 16, Content: []rasm.Widget{target}}),
	)
	// #endregion context-menu
	example.Run(window)
}

func alternate() {
	// #region context-menu-alternate
	var window *app.Window

	target := rasm.Init(&text.Text{Text: "Right-click canvas"})
	rasm.On(target, rasm.Handlers{
		Press: func(source rasm.Widget, _ int, button, x, y int) {
			if button == 2 {
				menu.Show(
					window.Ctx,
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

	window = app.New().NewWindowWith(
		"Canvas context menu",
		[2]int{520, 220},
		app.Opts{},
		rasm.Init(&column.Column{Padding: 16, Content: []rasm.Widget{target}}),
	)
	// #endregion context-menu-alternate
	example.Run(window)
}
