// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-row places a button and boolean controls in one row.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region tour-row
	row := ui.Row(uiwidgets.Button("Save", uiwidgets.ButtonOpts{
		Fixed:   true,
		OnClick: func() {},
	}),
		uiwidgets.Checkbox("Visible", true, uiwidgets.CheckOpts{}),
		uiwidgets.Toggle("Enabled", true, uiwidgets.CheckOpts{}),
	)
	// #endregion tour-row
	example.Show("tour-row", 500, 100, row)
}
