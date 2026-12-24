// SPDX-License-Identifier: GPL-3.0-or-later

// Command flex wraps groups of lighting controls and shares spare width on each line.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/slider"
)

func main() {
	// #region flex
	light := func(name string, power float64) *box.Box {
		return box.New(box.Opt{Padding: 12, Spacing: new(8)},
			label.New(name, label.Opt{Bold: true}),
			slider.New("Power", power, slider.Opt{Precision: new(2)}),
			checkbox.New("Shadows", power > 0.5, checkbox.Opt{}),
		)
	}

	root := flex.New(flex.Opt{
		Wrap:         flex.Wrap,
		Gap:          new(8),
		AlignContent: flex.Start,
		DefaultItem:  flex.Item{Basis: new(float32(160)), Grow: 1},
	},
		light("Key light", 0.9),
		light("Fill light", 0.35),
		light("Rim light", 0.65),
		light("Background", 0.25),
		light("Ambient", 0.5),
	)
	// #endregion flex
	example.Show("Flex", 600, 270, root)
}
