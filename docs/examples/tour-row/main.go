// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-row places a button and boolean controls in one row.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

func main() {
	// #region tour-row
	actions := rasm.Init(&row.Row{
		Items: []flex.Item{{}},
		Content: []rasm.Widget{
			rasm.Init(&button.Button{Caption: text.Text{Text: "Save"}, OnClick: func() {}}),
			rasm.Init(&checkbox.Checkbox{Label: text.Text{Text: "Visible"}, Value: 1}),
			rasm.Init(&toggle.Toggle{Label: text.Text{Text: "Enabled"}, Value: 1}),
		},
	})
	// #endregion tour-row
	example.Show("tour-row", 500, 100, actions)
}
