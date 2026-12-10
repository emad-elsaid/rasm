// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-split
	left := ui.Panel("Left", ui.PanelOpts{},
		ui.Label("Left pane", ui.LabelOpts{}),
	)
	right := ui.Panel("Right", ui.PanelOpts{},
		ui.Label("Right pane", ui.LabelOpts{}),
	)
	split := ui.Split(left, right, ui.Ptr(0.4), ui.StackOpts{})
	// #endregion tour-split
	example.Show("tour-split", 700, 260, split)
}
