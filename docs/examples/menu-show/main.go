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
		&column.Column{Padding: 16, Content: []rasm.Widget{&text.Text{String: "Menu is open"}}},
	)
	popup := menu.Menu{
		Title: "Actions",
		Items: []menu.Item{
			{Text: "First"},
			menu.Separator(),
			{Text: "Second"},
		},
		OnPick: func(text string) {
			println("Selected:", text)
		},
	}
	popup.OpenAt(window.Ctx, nil, 20, 48)
	// #endregion menu-show
	example.Run(window)
}

func alternate() {
	// #region menu-show-alternate
	owner := &text.Text{String: "Open commands"}
	a := app.New()
	window := a.NewWindowWith(
		"Anchored menu",
		[2]int{520, 260},
		app.Opts{},
		&column.Column{Padding: 16, Content: []rasm.Widget{owner}},
	)
	popup := menu.Menu{
		Title: "Document",
		Items: []menu.Item{{
			Text: "Share",
			Sub: []menu.Item{
				{Text: "Copy link"},
				{Text: "Send by email"},
			},
		}},
		OnPick: func(text string) {
			println("Selected:", text)
		},
	}
	popup.Open(window.Ctx, owner)
	// #endregion menu-show-alternate
	example.Run(window)
}
