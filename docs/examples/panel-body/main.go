// SPDX-License-Identifier: GPL-3.0-or-later

// Command panel-body demonstrates Panel Body.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/panelbody"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region panel-body
	body := rasm.Init(&panelbody.PanelBody{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{String: "Output settings"}),
			rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Transparent"}}),
		},
	})
	// #endregion panel-body
	example.Show("panel-body", 480, 300, body)
}
