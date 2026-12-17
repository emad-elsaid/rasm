// SPDX-License-Identifier: GPL-3.0-or-later

// Command popover opens display settings from a button.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/popover"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region popover
	settings := popover.New(
		"Settings",
		popover.Opt{Icon: "PREFERENCES"},
		checkbox.New(
			"Wireframe",
			true,
			checkbox.Opt{},
		),
		label.New("Viewport options", label.Opt{}),
	)
	// #endregion popover
	example.Show("Popover", 520, 180, settings)
}

func alternate() {
	// #region popover-alternate
	display := popover.New(
		"Display",
		popover.Opt{Icon: "HIDE_OFF"},
		checkbox.New(
			"Show overlays",
			false,
			checkbox.Opt{},
		),
		checkbox.New(
			"Show grid",
			true,
			checkbox.Opt{},
		),
	)
	// #endregion popover-alternate
	example.Show("Display popover", 520, 180, display)
}
