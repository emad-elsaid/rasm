// SPDX-License-Identifier: GPL-3.0-or-later

// Command panel groups appearance settings under a panel header.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region panel
	root := panel.New(
		"Appearance",
		panel.Opt{},
		text.New("Theme: Dark", text.Opt{}),
		text.New("Scale: 1.0", text.Opt{}),
	)
	// #endregion panel
	example.Show("panel", 380, 200, root)
}

func alternate() {
	// #region panel-alternate
	root := panel.New(
		"Appearance",
		panel.Opt{Icon: icons.Preferences(), Collapsed: true},
		text.New("Theme: Dark", text.Opt{}),
		text.New("Scale: 1.0", text.Opt{}),
	)
	// #endregion panel-alternate
	example.Show("panel", 380, 200, root)
}
