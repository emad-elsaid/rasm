// SPDX-License-Identifier: GPL-3.0-or-later

// Command checkbox presents shadow settings as checkboxes.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region checkbox
	node := controls.NewCheckbox("Enable shadows", true, controls.CheckOpts{})
	// #endregion checkbox
	example.Show("checkbox", 440, 100, node)
}

func alternate() {
	// #region checkbox-alternate
	node := controls.NewCheckbox("Enable shadows", false, controls.CheckOpts{
		Desc: "Use soft shadows",
	})
	// #endregion checkbox-alternate
	example.Show("checkbox", 440, 100, node)
}
