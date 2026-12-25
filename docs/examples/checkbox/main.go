// SPDX-License-Identifier: GPL-3.0-or-later

// Command checkbox presents shadow settings as checkboxes.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region checkbox
	node := checkbox.New("Enable shadows", true, checkbox.Opt{})
	// #endregion checkbox
	example.Show("checkbox", 440, 100, node)
}

func alternate() {
	// #region checkbox-alternate
	node := checkbox.New("Enable shadows", false, checkbox.Opt{
		Tooltip: tooltip.Text("Use soft shadows"),
	})
	// #endregion checkbox-alternate
	example.Show("checkbox", 440, 100, node)
}
