// SPDX-License-Identifier: GPL-3.0-or-later

// Command label shows status text with an icon or centered alignment.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region label
	node := label.New("Render complete", label.Opt{
		Icon: "CHECKMARK",
		Bold: true,
	})
	// #endregion label
	example.Show("label", 440, 100, node)
}

func alternate() {
	// #region label-alternate
	node := label.New("Centered status", label.Opt{
		Align: kit.AlignCenter,
		Color: &kit.Color{0.7, 0.8, 1, 1},
	})
	// #endregion label-alternate
	example.Show("label", 440, 100, node)
}
