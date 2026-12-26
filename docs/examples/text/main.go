// SPDX-License-Identifier: GPL-3.0-or-later

// Command text shows a status with an icon or wrapped instructions.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region text
	node := text.New("Render complete", text.Opt{
		Icon: icons.Checkmark(),
		Bold: true,
	})
	// #endregion text
	example.Show("text", 440, 100, node)
}

func alternate() {
	// #region text-alternate
	node := text.New(
		"Choose a folder for the rendered frames, then select Render to start the animation.",
		text.Opt{Wrap: true},
	)
	// #endregion text-alternate
	example.Show("text", 360, 120, node)
}
