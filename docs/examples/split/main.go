// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region split
	left := ui.Column(ui.StackOpts{},
		ui.Label("Left pane", ui.LabelOpts{Bold: true}),
		ui.Label("Drag the divider", ui.LabelOpts{}),
	)
	right := ui.Column(ui.StackOpts{},
		ui.Label("Right pane", ui.LabelOpts{Bold: true}),
		ui.Label("The split factor is 0.35", ui.LabelOpts{}),
	)
	split := ui.Split(left, right, ui.Ptr(0.35), ui.StackOpts{})
	// #endregion split
	example.Show("split", 560, 240, split)
}
