// SPDX-License-Identifier: GPL-3.0-or-later

// Command number-slider adjusts opacity or an angle with a slider.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region number-slider
	node := slider.New("Opacity", 0.72, slider.Opt{})
	// #endregion number-slider
	example.Show("number-slider", 440, 100, node)
}

func alternate() {
	// #region number-slider-alternate
	node := slider.New(
		"Angle",
		-15,
		slider.Opt{
			Min:    new(-180.0),
			Max:    new(180.0),
			Step:   new(5.0),
			Suffix: "°",
		},
	)
	// #endregion number-slider-alternate
	example.Show("number-slider", 440, 100, node)
}
