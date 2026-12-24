// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-show opens a menu at fixed coordinates or beside a label.
package main

import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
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
		column.New(column.Opt{Padding: 16}, label.New("Menu is open", label.Opt{})),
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
	owner := label.New("Open commands", label.Opt{})
	a := app.New()
	window := a.NewWindowWith(
		"Anchored menu",
		[2]int{520, 260},
		app.Opts{},
		column.New(column.Opt{Padding: 16}, owner),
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
