// SPDX-License-Identifier: GPL-3.0-or-later

// Command spacer separates the ends of a row with empty space.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region spacer
	root := row.New(
		row.Opt{},
		label.New("Start", label.Opt{
			Fixed: true,
		}),
		separator.New(separator.Opt{Factor: new(1.0)}),
		label.New("End", label.Opt{
			Fixed: true,
		}),
	)
	// #endregion spacer
	example.Show("spacer", 420, 120, root)
}

func alternate() {
	// #region spacer-alternate
	root := row.New(
		row.Opt{},
		label.New("Start", label.Opt{
			Fixed: true,
		}),
		separator.New(separator.Opt{Factor: new(1.0), Weight: 3}),
		label.New("End", label.Opt{
			Fixed: true,
		}),
	)
	// #endregion spacer-alternate
	example.Show("spacer", 420, 120, root)
}
