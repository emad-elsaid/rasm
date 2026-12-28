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
	name := &textfield.TextField{Text: "Cube"}
	fields := &flex.Flex{
		AlignItems: flex.Center,
		Items: []flex.Item{
			{Widget: &text.Text{Text: "Name"}},
			{Widget: name, Grow: 1, Shrink: 1, MinWidth: 80},
		},
	}

	form := &column.Column{
		Content: []rasm.Widget{
			fields,
			&row.Row{
				Content: []rasm.Widget{
					&button.Button{Caption: text.Text{Text: "OK"}},
					&button.Button{Caption: text.Text{Text: "Cancel"}},
				},
			},
		},
	}
	a := app.New()
	root := &column.Column{
		Padding: 16,
		Content: []rasm.Widget{
			&panel.Panel{Title: text.Text{Text: "Settings"}, Content: []rasm.Widget{form}},
		},
	}

	window := a.NewWindowWith("Layout", [2]int{480, 250}, app.Opts{}, root)
	// #endregion layout
	example.Run(window)
}
