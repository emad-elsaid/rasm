// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover opens display settings from a button.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region popover
	settings := menus.NewPopoverButton(
		"Settings",
		menus.PopoverOpts{Icon: "PREFERENCES"},
		controls.NewCheckbox(
			"Wireframe",
			true,
			controls.CheckOpts{},
		),
		kit.NewLabel("Viewport options", kit.LabelOpts{}),
	)
	// #endregion popover
	example.Show("Popover", 520, 180, settings)
}

func alternate() {
	// #region popover-alternate
	display := menus.NewPopoverButton(
		"Display",
		menus.PopoverOpts{Icon: "HIDE_OFF"},
		controls.NewCheckbox(
			"Show overlays",
			false,
			controls.CheckOpts{},
		),
		controls.NewCheckbox(
			"Show grid",
			true,
			controls.CheckOpts{},
		),
	)
	// #endregion popover-alternate
	example.Show("Display popover", 520, 180, display)
}
