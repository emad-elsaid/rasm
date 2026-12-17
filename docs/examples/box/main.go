// SPDX-License-Identifier: GPL-3.0-or-later

// Command box groups labels in a themed box with adjustable insets.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region box
	root := kit.NewBox(
		kit.NewLabel("Grouped content",
			kit.LabelOpts{Bold: true}),
		kit.NewLabel("Box uses the theme background.",
			kit.LabelOpts{}),
	)
	// #endregion box
	example.Show("box", 360, 150, root)
}

func alternate() {
	// #region box-alternate
	root := kit.NewBoxWith(
		kit.StackOpts{Padding: 20, Spacing: new(12)},
		kit.NewLabel("Grouped content",
			kit.LabelOpts{Bold: true}),
		kit.NewLabel("More inset and space.",
			kit.LabelOpts{}),
	)
	// #endregion box-alternate
	example.Show("box", 360, 150, root)
}
