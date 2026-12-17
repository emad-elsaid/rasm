// SPDX-License-Identifier: GPL-3.0-or-later

// Command checkbox presents shadow settings as checkboxes.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region checkbox
	node := uiwidgets.Checkbox("Enable shadows", true, uiwidgets.CheckOpts{})
	// #endregion checkbox
	example.Show("checkbox", 440, 100, node)
}

func alternate() {
	// #region checkbox-alternate
	node := uiwidgets.Checkbox("Enable shadows", false, uiwidgets.CheckOpts{
		Desc: "Use soft shadows",
	})
	// #endregion checkbox-alternate
	example.Show("checkbox", 440, 100, node)
}
