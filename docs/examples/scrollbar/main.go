// SPDX-License-Identifier: GPL-3.0-or-later

// Command scrollbar shows a default scrollbar and a horizontal visible range.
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
	// #region scrollbar
	node := uiwidgets.Scrollbar()
	// #endregion scrollbar
	example.Show("scrollbar", 440, 100, node)
}

func alternate() {
	// #region scrollbar-alternate
	node := uiwidgets.Scrollbar(uiwidgets.ScrollbarOpts{
		Horizontal: true,
		First:      0.2,
		Last:       0.65,
	})
	// #endregion scrollbar-alternate
	example.Show("scrollbar", 440, 100, node)
}
