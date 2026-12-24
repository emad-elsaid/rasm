// SPDX-License-Identifier: GPL-3.0-or-later

// Command flex wraps buttons and shares spare width on each line.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

func main() {
	// #region flex
	root := flex.New(flex.Opt{
		Wrap:         flex.Wrap,
		Gap:          new(8),
		AlignContent: flex.Start,
		DefaultItem:  flex.Item{Basis: new(float32(120)), Grow: 1},
	},
		button.New("Select", button.Opt{}),
		button.New("Move", button.Opt{}),
		button.New("Rotate", button.Opt{}),
		button.New("Scale", button.Opt{}),
		button.New("Measure", button.Opt{}),
	)
	// #endregion flex
	example.Show("Flex", 440, 140, root)
}
