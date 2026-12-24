// SPDX-License-Identifier: GPL-3.0-or-later

// Command spacer separates the ends of a row with empty space.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/separator"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region spacer
	root := row.New(
		row.Opt{Items: []flex.Item{{}, flex.Portion(1), {}}},
		label.New("Start", label.Opt{}),
		separator.New(separator.Opt{Factor: new(1.0)}),
		label.New("End", label.Opt{}),
	)
	// #endregion spacer
	example.Show("spacer", 420, 120, root)
}

func alternate() {
	// #region spacer-alternate
	root := row.New(
		row.Opt{Items: []flex.Item{{}, flex.Portion(3), {}}},
		label.New("Start", label.Opt{}),
		separator.New(separator.Opt{Factor: new(1.0)}),
		label.New("End", label.Opt{}),
	)
	// #endregion spacer-alternate
	example.Show("spacer", 420, 120, root)
}
