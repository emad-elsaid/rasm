// SPDX-License-Identifier: GPL-3.0-or-later

// Command text shows a status with an icon or wrapped instructions.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region text
	node := image.IconLabel(icons.Checkmark(), &text.Text{String: "Render complete", Bold: true})
	// #endregion text
	example.Show("text", 440, 100, node)
}

func alternate() {
	// #region text-alternate
	node := rasm.Init(&text.Text{
		String: "Choose a folder for the rendered frames, then select Render to start the animation.",
		Wrap:   true,
	})
	// #endregion text-alternate
	example.Show("text", 360, 120, node)
}
