// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-split puts two panels in a split layout.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region tour-split
	left := ui.Panel("Left", uiwidgets.Label("Left pane", uiwidgets.LabelOpts{}))
	right := ui.Panel("Right", uiwidgets.Label("Right pane", uiwidgets.LabelOpts{}))
	split := ui.Split(left, right, ui.SplitOpts{Factor: new(0.4)})
	// #endregion tour-split
	example.Show("tour-split", 700, 260, split)
}
