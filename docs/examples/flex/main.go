// SPDX-License-Identifier: GPL-3.0-or-later

// Command flex wraps groups of lighting controls and shares spare width on each line.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region flex
	light := func(name string, power float64) *box.Box {
		return rasm.Init(&box.Box{
			Padding: 12,
			Spacing: 8,
			Content: []rasm.Widget{
				rasm.Init(&text.Text{String: name, Bold: true}),
				rasm.Init(&slider.Slider{Label: text.Text{String: "Power"}, Value: power, Precision: 2}),
				rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Shadows"}, Value: checkbox.State(power > 0.5)}),
			},
		})
	}

	root := rasm.Init(&flex.Flex{
		Wrap:         flex.Wrap,
		Spacing:      8,
		AlignContent: flex.Start,
		DefaultItem:  flex.Item{Basis: 160, Grow: 1},
		Content: []rasm.Widget{
			light("Key light", 0.9),
			light("Fill light", 0.35),
			light("Rim light", 0.65),
			light("Background", 0.25),
			light("Ambient", 0.5),
		},
	})
	// #endregion flex
	example.Show("Flex", 600, 270, root)
}
