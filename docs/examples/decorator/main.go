// SPDX-License-Identifier: GPL-3.0-or-later

// Command decorator shows the two states of a boolean decorator.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/decorator"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region decorator
	node := rasm.Init(&decorator.Decorator{})
	// #endregion decorator
	example.Show("decorator", 440, 100, node)
}

func alternate() {
	// #region decorator-alternate
	node := rasm.Init(&decorator.Decorator{Value: 1})
	// #endregion decorator-alternate
	example.Show("decorator", 440, 100, node)
}
