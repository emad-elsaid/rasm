// SPDX-License-Identifier: GPL-3.0-or-later

// Command spacer separates the ends of a row with empty space.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region spacer
	root := kit.NewRow(
		kit.NewLabel("Start", kit.LabelOpts{
			Fixed: true,
		}),
		kit.NewSpacer(),
		kit.NewLabel("End", kit.LabelOpts{
			Fixed: true,
		}),
	)
	// #endregion spacer
	example.Show("spacer", 420, 120, root)
}

func alternate() {
	// #region spacer-alternate
	root := kit.NewRow(
		kit.NewLabel("Start", kit.LabelOpts{
			Fixed: true,
		}),
		kit.NewSpacer(kit.Opts{Weight: 3}),
		kit.NewLabel("End", kit.LabelOpts{
			Fixed: true,
		}),
	)
	// #endregion spacer-alternate
	example.Show("spacer", 420, 120, root)
}
