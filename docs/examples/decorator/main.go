// SPDX-License-Identifier: GPL-3.0-or-later

// Command decorator shows the two states of a boolean decorator.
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
	// #region decorator
	node := uiwidgets.Decorator(false, uiwidgets.CheckOpts{})
	// #endregion decorator
	example.Show("decorator", 440, 100, node)
}

func alternate() {
	// #region decorator-alternate
	node := uiwidgets.Decorator(true, uiwidgets.CheckOpts{})
	// #endregion decorator-alternate
	example.Show("decorator", 440, 100, node)
}
