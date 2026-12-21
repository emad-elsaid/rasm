// SPDX-License-Identifier: GPL-3.0-or-later

// Command menu-show opens a menu at fixed coordinates or beside a label.
package main

import (
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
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
		app.Opts{Padding: new(16)},
		label.New("Menu is open", label.Opt{}),
	)
	menu.Show(
		app.Ctx,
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
	example.Run(app)
}

func alternate() {
	// #region menu-show-alternate
	owner := label.New("Open commands", label.Opt{})
	app := app.NewAppWith(
		"Anchored menu",
		[2]int{520, 260},
		app.Opts{Padding: new(16)},
		owner,
	)
	menu.Show(
		app.Ctx,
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
	example.Run(app)
}
