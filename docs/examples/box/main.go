// SPDX-License-Identifier: GPL-3.0-or-later

// Command box groups labels in a themed box with adjustable insets.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region box
	root := rasm.Init(&box.Box{
		Content: []rasm.Widget{
			text.New("Grouped content",
				text.Opt{Bold: true}),
			text.New("Box uses the theme background.", text.Opt{}),
		},
	})
	// #endregion box
	example.Show("box", 360, 150, root)
}

func alternate() {
	// #region box-alternate
	root := rasm.Init(&box.Box{
		Padding: 20,
		Spacing: 12,
		Content: []rasm.Widget{
			text.New("Grouped content",
				text.Opt{Bold: true}),
			text.New("More inset and space.", text.Opt{}),
		},
	})
	// #endregion box-alternate
	example.Show("box", 360, 150, root)
}
