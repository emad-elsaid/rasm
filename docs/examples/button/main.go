// SPDX-License-Identifier: GPL-3.0-or-later

// Command button pairs Run and Stop labels with icons on raised and flat buttons.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region button
	node := rasm.Init(&button.Button{
		Caption: text.Text{Text: "Run"},
		Icon:    icons.Play(),
		Tooltip: tooltip.Text("Run the current task"),
	})
	// #endregion button
	example.Show("button", 440, 100, node)
}

func alternate() {
	// #region button-alternate
	node := rasm.Init(&button.Button{Caption: text.Text{Text: "Stop"}, Icon: icons.Pause(), Flat: true})
	// #endregion button-alternate
	example.Show("button", 440, 100, node)
}
