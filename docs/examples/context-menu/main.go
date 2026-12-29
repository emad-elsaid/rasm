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
		example.Run(alternate())

		return
	}

	example.Run(object())
}

func object() *app.Window {
	// #region context-menu
	target := &text.Text{String: "Right-click here", Events: true}
	window := app.New().NewWindowWith(
		"Context menu",
		[2]int{520, 220},
		app.Opts{},
		&column.Column{Padding: 16, Content: []rasm.Widget{target}},
	)

	rasm.On(target, rasm.Handlers{
		Press: func(source rasm.Widget, _ int, button, x, y int) {
			if button == 3 {
				popup := menu.Menu{
					Title: "Object",
					Items: []menu.Item{
						{Text: "Inspect"},
						{Text: "Duplicate"},
					},
				}
				popup.OpenAt(window.Ctx, source, target.Box().X+x, target.Box().Y+y)
			}
		},
	})

	// #endregion context-menu
	return window
}

func alternate() *app.Window {
	// #region context-menu-alternate
	target := &text.Text{String: "Right-click canvas", Events: true}
	window := app.New().NewWindowWith(
		"Canvas context menu",
		[2]int{520, 220},
		app.Opts{},
		&column.Column{Padding: 16, Content: []rasm.Widget{target}},
	)

	rasm.On(target, rasm.Handlers{
		Press: func(source rasm.Widget, _ int, button, x, y int) {
			if button == 3 {
				popup := menu.Menu{
					Title: "Canvas",
					Items: []menu.Item{
						{Text: "Add note"},
						{Text: "Clear canvas"},
					},
					OnPick: func(text string) {
						println("Canvas action:", text)
					},
				}
				popup.OpenAt(window.Ctx, source, target.Box().X+x, target.Box().Y+y)
			}
		},
	})

	// #endregion context-menu-alternate
	return window
}
