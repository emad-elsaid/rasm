// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-form combines text, numeric and choice fields in a form.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region tour-form
	form := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&row.Row{
				Items: []flex.Item{{}},
				Content: []rasm.Widget{
					rasm.Init(&text.Text{Text: "Name"}),
					rasm.Init(&textfield.TextField{Text: "Cube"}),
				},
			}),
			rasm.Init(&row.Row{
				Content: []rasm.Widget{
					rasm.Init(&number.Number{Label: text.Text{Text: "Count"}, Value: 42, Integer: true}),
					rasm.Init(&dropdown.Dropdown{Label: "Mode", Items: []string{"Add", "Multiply"}, Initial: "Add"}),
				},
			}),
			rasm.Init(&row.Row{
				Content: []rasm.Widget{
					rasm.Init(&button.Button{Caption: text.Text{Text: "OK"}, OnClick: func() {}}),
					rasm.Init(&button.Button{Caption: text.Text{Text: "Cancel"}, OnClick: func() {}}),
				},
			}),
		},
	})
	// #endregion tour-form
	example.Show("tour-form", 520, 230, form)
}
