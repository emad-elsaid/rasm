// SPDX-License-Identifier: GPL-3.0-or-later

// Command split divides available width between two panes by ratio.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region split
	left := ui.Column(
		uiwidgets.Label("Left pane",
			uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("40% of available width",
			uiwidgets.LabelOpts{}),
	)
	right := ui.Column(
		uiwidgets.Label("Right pane",
			uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("60% of available width",
			uiwidgets.LabelOpts{}),
	)
	root := ui.Split(left, right)
	// #endregion split
	example.Show("split", 560, 240, root)
}

func alternate() {
	// #region split-alternate
	left := ui.Column(
		uiwidgets.Label("Wide left pane",
			uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("65% of available width",
			uiwidgets.LabelOpts{}),
	)
	right := ui.Column(
		uiwidgets.Label("Right pane",
			uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Label("35% of available width",
			uiwidgets.LabelOpts{}),
	)
	root := ui.Split(left, right, ui.SplitOpts{Factor: new(0.65)})
	// #endregion split-alternate
	example.Show("split", 560, 240, root)
}
