// SPDX-License-Identifier: GPL-3.0-or-later

// Command number-slider adjusts opacity or an angle with a slider.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/number"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region number-slider
	node := number.NewNumberSlider("Opacity", 0.72)
	// #endregion number-slider
	example.Show("number-slider", 440, 100, node)
}

func alternate() {
	// #region number-slider-alternate
	node := number.NewNumberSlider(
		"Angle",
		-15,
		number.NumberOpts{
			Min:    new(-180.0),
			Max:    new(180.0),
			Step:   new(5.0),
			Suffix: "°",
		},
	)
	// #endregion number-slider-alternate
	example.Show("number-slider", 440, 100, node)
}
