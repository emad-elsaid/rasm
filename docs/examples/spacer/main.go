// SPDX-License-Identifier: GPL-3.0-or-later

// Command spacer separates the ends of a row with empty space.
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
	// #region spacer
	root := ui.Row(
		uiwidgets.Label("Start", uiwidgets.LabelOpts{
			Fixed: true,
		}),
		uiwidgets.Spacer(),
		uiwidgets.Label("End", uiwidgets.LabelOpts{
			Fixed: true,
		}),
	)
	// #endregion spacer
	example.Show("spacer", 420, 120, root)
}

func alternate() {
	// #region spacer-alternate
	root := ui.Row(
		uiwidgets.Label("Start", uiwidgets.LabelOpts{
			Fixed: true,
		}),
		uiwidgets.Spacer(ui.Opts{Weight: 3}),
		uiwidgets.Label("End", uiwidgets.LabelOpts{
			Fixed: true,
		}),
	)
	// #endregion spacer-alternate
	example.Show("spacer", 420, 120, root)
}
