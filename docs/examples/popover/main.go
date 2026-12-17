// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover opens display settings from a button.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uipopover "github.com/emad-elsaid/bui-go/ui/popover"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region popover
	settings := uipopover.Popover(
		"Settings",
		uipopover.PopoverOpts{Icon: "PREFERENCES"},
		uiwidgets.Checkbox(
			"Wireframe",
			true,
			uiwidgets.CheckOpts{},
		),
		uiwidgets.Label("Viewport options", uiwidgets.LabelOpts{}),
	)
	// #endregion popover
	example.Show("Popover", 520, 180, settings)
}

func alternate() {
	// #region popover-alternate
	display := uipopover.Popover(
		"Display",
		uipopover.PopoverOpts{Icon: "HIDE_OFF"},
		uiwidgets.Checkbox(
			"Show overlays",
			false,
			uiwidgets.CheckOpts{},
		),
		uiwidgets.Checkbox(
			"Show grid",
			true,
			uiwidgets.CheckOpts{},
		),
	)
	// #endregion popover-alternate
	example.Show("Display popover", 520, 180, display)
}
