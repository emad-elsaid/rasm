// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region split
	left := ui.Column(uiwidgets.Label("Left pane", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("Drag the divider", uiwidgets.LabelOpts{}),
	)
	right := ui.Column(uiwidgets.Label("Right pane", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("The split factor is 0.35", uiwidgets.LabelOpts{}),
	)
	split := ui.Split(left, right, ui.SplitOpts{Factor: new(0.35)})
	// #endregion split
	example.Show("split", 560, 240, split)
}
