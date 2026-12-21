// SPDX-License-Identifier: GPL-3.0-or-later

// Command dropdown selects an interaction mode from a list.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region dropdown
	node := dropdown.New(
		"Mode", []string{"Object", "Edit", "Sculpt"}, "Object", dropdown.Opt{},
	)
	// #endregion dropdown
	example.Show("dropdown", 440, 100, node)
}

func alternate() {
	// #region dropdown-alternate
	node := dropdown.New(
		"Mode", []string{"Object", "Edit", "Sculpt"}, "Sculpt",
		dropdown.Opt{
			Icons: []icons.Icon{
				icons.ObjectData(),
				icons.EditmodeHlt(),
				icons.SculptmodeHlt(),
			},
		},
	)
	// #endregion dropdown-alternate
	example.Show("dropdown", 440, 100, node)
}
