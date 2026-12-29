// SPDX-License-Identifier: GPL-3.0-or-later

// Command panel groups appearance settings under a panel header.
package main

import (
	"github.com/emad-elsaid/rasm"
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
	root := &panel.Panel{
		Title:   text.Text{String: "Appearance"},
		Content: []rasm.Widget{&text.Text{String: "Theme: Dark"}, &text.Text{String: "Scale: 1.0"}},
	}
	// #endregion panel
	example.Show("panel", 380, 200, root)
}

func alternate() {
	// #region panel-alternate
	root := &panel.Panel{
		Title:     text.Text{String: "Appearance"},
		Icon:      icons.Preferences(),
		Collapsed: true,
		Content:   []rasm.Widget{&text.Text{String: "Theme: Dark"}, &text.Text{String: "Scale: 1.0"}},
	}
	// #endregion panel-alternate
	example.Show("panel", 380, 200, root)
}
