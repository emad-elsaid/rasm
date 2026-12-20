// SPDX-License-Identifier: GPL-3.0-or-later

// Command text-area compares compact and default multiline fields.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region text-area
	node := textarea.New("Leave the parcel at reception.\nCall when you arrive.", textarea.Opt{Rows: 3})
	// #endregion text-area
	example.Show("text-area", 440, 120, node)
}

func alternate() {
	// #region text-area-alternate
	node := textarea.New(
		"Shot list\n\n1. Wide shot of the station\n2. Train arriving\n3. Close-up of the clock\n4. Doors opening",
		textarea.Opt{},
	)
	// #endregion text-area-alternate
	example.Show("text-area", 440, 240, node)
}
