// SPDX-License-Identifier: GPL-3.0-or-later

// Command layout combines rows and a column in a settings panel.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region layout
	name := rasm.Init(&textfield.TextField{Text: "Cube"})
	fields := rasm.Init(
		&flex.Flex{AlignItems: flex.Center, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Name"}), name}},
	)
	fields.SetItem(name, flex.Item{Grow: 1, Shrink: 1, MinWidth: 80})

	form := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			fields,
			rasm.Init(&row.Row{
				Content: []rasm.Widget{
					rasm.Init(&button.Button{Caption: text.Text{Text: "OK"}, OnClick: func() {}}),
					rasm.Init(&button.Button{Caption: text.Text{Text: "Cancel"}, OnClick: func() {}}),
				},
			}),
		},
	})
	a := app.New()
	root := rasm.Init(
		&column.Column{
			Padding: 16,
			Content: []rasm.Widget{rasm.Init(&panel.Panel{Title: "Settings", Content: []rasm.Widget{form}})},
		},
	)
	window := a.NewWindowWith("Layout", [2]int{480, 250}, app.Opts{}, root)
	// #endregion layout
	example.Run(window)
}
