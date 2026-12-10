// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region layout-column-row
	column := ui.Column(ui.StackOpts{Padding: 12, Spacing: ui.Ptr(8)},
		ui.Row(ui.StackOpts{},
			ui.Label("Left", ui.LabelOpts{Opts: ui.Opts{Fixed: true}}),
			ui.Label("Right", ui.LabelOpts{}),
		),
		ui.Row(ui.StackOpts{},
			ui.Button("OK", ui.ButtonOpts{OnClick: func() {}}),
			ui.Button("Cancel", ui.ButtonOpts{OnClick: func() {}}),
		),
	)
	// #endregion layout-column-row
	example.Show("layout-column-row", 480, 180, column)
}
