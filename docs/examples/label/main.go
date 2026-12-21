// SPDX-License-Identifier: GPL-3.0-or-later

// Command label shows status text with an icon or centered alignment.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/label"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region label
	node := label.New("Render complete", label.Opt{
		Icon: icons.Checkmark(),
		Bold: true,
	})
	// #endregion label
	example.Show("label", 440, 100, node)
}

func alternate() {
	// #region label-alternate
	node := label.New("Centered status", label.Opt{
		Align: rasm.AlignCenter,
		Color: &rasm.Color{0.7, 0.8, 1, 1},
	})
	// #endregion label-alternate
	example.Show("label", 440, 100, node)
}
