// SPDX-License-Identifier: GPL-3.0-or-later

// Command button pairs Run and Stop labels with icons on raised and flat buttons.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region button
	node := button.New("Run", button.Opt{
		Icon:    icons.Play(),
		Tooltip: tooltip.Text("Run the current task"),
	})
	// #endregion button
	example.Show("button", 440, 100, node)
}

func alternate() {
	// #region button-alternate
	node := button.New("Stop", button.Opt{
		Icon: icons.Pause(),
		Flat: true,
	})
	// #endregion button-alternate
	example.Show("button", 440, 100, node)
}
