// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-show opens a menu at fixed coordinates or beside a label.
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

	// #region menu-show
	a := app.New()
	window := a.NewWindowWith(
		"MenuShow",
		[2]int{520, 260},
		app.Opts{},
		rasm.Init(&column.Column{Padding: 16, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Menu is open"})}}),
	)
	menu.Show(
		window.Ctx,
		nil,
		[]menu.Item{
			{Text: "First"},
			menu.Separator(),
			{Text: "Second"},
		},
		menu.Opts{
			Title: "Actions",
			At:    &[2]int{20, 48},
			OnPick: func(text string) {
				println("Selected:", text)
			},
		},
	)
	// #endregion menu-show
	example.Run(window)
}

func alternate() {
	// #region menu-show-alternate
	owner := rasm.Init(&text.Text{Text: "Open commands"})
	a := app.New()
	window := a.NewWindowWith(
		"Anchored menu",
		[2]int{520, 260},
		app.Opts{},
		rasm.Init(&column.Column{Padding: 16, Content: []rasm.Widget{owner}}),
	)
	menu.Show(
		window.Ctx,
		owner,
		[]menu.Item{{
			Text: "Share",
			Sub: []menu.Item{
				{Text: "Copy link"},
				{Text: "Send by email"},
			},
		}},
		menu.Opts{
			Title: "Document",
			OnPick: func(text string) {
				println("Selected:", text)
			},
		},
	)
	// #endregion menu-show-alternate
	example.Run(window)
}
