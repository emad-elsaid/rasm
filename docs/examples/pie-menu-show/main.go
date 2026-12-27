// SPDX-License-Identifier: GPL-3.0-or-later

// Command pie-menu-show arranges tool choices around a radial menu.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/pie"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region pie-menu-show
	a := app.New()
	window := a.NewWindowWith(
		"Pie menu",
		[2]int{520, 320},
		app.Opts{},
		rasm.Init(&column.Column{Padding: 16, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Radial mode menu"})}}),
	)
	pie.Show(
		window.Ctx,
		[]menu.Item{
			{Text: "Move"},
			{Text: "Rotate"},
			{Text: "Scale"},
			{Text: "View"},
		},
		"Tool",
		260,
		160,
	)
	// #endregion pie-menu-show
	example.Run(window)
}

func alternate() {
	// #region pie-menu-show-alternate
	a := app.New()
	window := a.NewWindowWith(
		"Selection pie",
		[2]int{520, 320},
		app.Opts{},
		rasm.Init(
			&column.Column{Padding: 16, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Choose a selection mode"})}},
		),
	)
	pie.Show(
		window.Ctx,
		[]menu.Item{
			{Text: "Select all"},
			{Text: "Invert"},
			{Text: "None"},
			{Text: "By type"},
		},
		"Selection",
		rasm.PlaceNone,
		rasm.PlaceNone,
	)
	// #endregion pie-menu-show-alternate
	example.Run(window)
}
