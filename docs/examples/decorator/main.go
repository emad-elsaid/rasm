// SPDX-License-Identifier: GPL-3.0-or-later

// Command decorator shows the two states of a boolean decorator.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/decorator"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region decorator
	node := decorator.New(false, decorator.Opt{})
	// #endregion decorator
	example.Show("decorator", 440, 100, node)
}

func alternate() {
	// #region decorator-alternate
	node := decorator.New(true, decorator.Opt{})
	// #endregion decorator-alternate
	example.Show("decorator", 440, 100, node)
}
