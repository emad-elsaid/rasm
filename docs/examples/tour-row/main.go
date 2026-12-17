// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-row places a button and boolean controls in one row.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region tour-row
	row := kit.NewRow(controls.NewButton("Save", controls.ButtonOpts{
		Fixed:   true,
		OnClick: func() {},
	}),
		controls.NewCheckbox("Visible", true, controls.CheckOpts{}),
		controls.NewToggle("Enabled", true, controls.CheckOpts{}),
	)
	// #endregion tour-row
	example.Show("tour-row", 500, 100, row)
}
