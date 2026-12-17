// SPDX-License-Identifier: GPL-3.0-or-later

// Command box groups labels in a themed box with adjustable insets.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/box"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region box
	root := box.New(
		box.Opt{},
		label.New("Grouped content",
			label.Opt{Bold: true}),
		label.New("Box uses the theme background.", label.Opt{}),
	)
	// #endregion box
	example.Show("box", 360, 150, root)
}

func alternate() {
	// #region box-alternate
	root := box.New(
		box.Opt{Padding: 20, Spacing: new(12)},
		label.New("Grouped content",
			label.Opt{Bold: true}),
		label.New("More inset and space.", label.Opt{}),
	)
	// #endregion box-alternate
	example.Show("box", 360, 150, root)
}
