// SPDX-License-Identifier: GPL-3.0-or-later

// Command toggle switches snapping on and off with an icon.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region toggle
	node := &toggle.Toggle{Label: text.Text{String: "Snap"}, Icon: icons.SnapOn()}
	// #endregion toggle
	example.Show("toggle", 440, 100, node)
}

func alternate() {
	// #region toggle-alternate
	node := &toggle.Toggle{
		Label:  text.Text{String: "Snap"},
		Icon:   icons.SnapOff(),
		Value:  1,
		IconOn: icons.SnapOn(),
		Flat:   true,
	}
	// #endregion toggle-alternate
	example.Show("toggle", 440, 100, node)
}
