// SPDX-License-Identifier: GPL-3.0-or-later

// Command panel groups appearance settings under a panel header.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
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
		label.New("Theme: Dark", label.Opt{}),
		label.New("Scale: 1.0", label.Opt{}),
	)
	// #endregion panel
	example.Show("panel", 380, 200, root)
}

func alternate() {
	// #region panel-alternate
	root := panel.New(
		"Appearance",
		panel.Opt{Icon: "PREFERENCES", Collapsed: true},
		label.New("Theme: Dark", label.Opt{}),
		label.New("Scale: 1.0", label.Opt{}),
	)
	// #endregion panel-alternate
	example.Show("panel", 380, 200, root)
}
