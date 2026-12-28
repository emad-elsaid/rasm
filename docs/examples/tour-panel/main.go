// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-panel wraps an object form in a panel.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func main() {
	// #region tour-panel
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
					rasm.Init(&button.Button{Caption: text.Text{Text: "OK"}, OnClick: func() {}}),
					rasm.Init(&button.Button{Caption: text.Text{Text: "Cancel"}, OnClick: func() {}}),
				},
			}),
		},
	})
	object := rasm.Init(&panel.Panel{
		Title:   text.Text{Text: "Object"},
		Content: []rasm.Widget{form, rasm.Init(&progress.Progress{Factor: 0.6, Caption: text.Text{Text: "60%"}})},
	})
	// #endregion tour-panel
	example.Show("tour-panel", 520, 300, object)
}
