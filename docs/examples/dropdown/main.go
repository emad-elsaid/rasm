// SPDX-License-Identifier: GPL-3.0-or-later

// Command dropdown selects an interaction mode from a list.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region dropdown
	node := menus.NewDropdown(
		"Mode", []string{"Object", "Edit", "Sculpt"}, "Object",
	)
	// #endregion dropdown
	example.Show("dropdown", 440, 100, node)
}

func alternate() {
	// #region dropdown-alternate
	node := menus.NewDropdown(
		"Mode", []string{"Object", "Edit", "Sculpt"}, "Sculpt",
		menus.DropdownOpts{
			Icons: []string{
				"OBJECT_DATA",
				"EDITMODE_HLT",
				"SCULPTMODE_HLT",
			},
		},
	)
	// #endregion dropdown-alternate
	example.Show("dropdown", 440, 100, node)
}
