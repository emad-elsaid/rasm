// SPDX-License-Identifier: GPL-3.0-or-later

// Command decorator shows the two states of a boolean decorator.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region decorator
	node := controls.NewDecorator(false, controls.CheckOpts{})
	// #endregion decorator
	example.Show("decorator", 440, 100, node)
}

func alternate() {
	// #region decorator-alternate
	node := controls.NewDecorator(true, controls.CheckOpts{})
	// #endregion decorator-alternate
	example.Show("decorator", 440, 100, node)
}
