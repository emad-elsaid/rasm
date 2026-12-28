// SPDX-License-Identifier: GPL-3.0-or-later

// Command number-slider adjusts opacity or an angle with a slider.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/slider"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region number-slider
	node := rasm.Init(&slider.Slider{Label: "Opacity", Value: 0.72})
	// #endregion number-slider
	example.Show("number-slider", 440, 100, node)
}

func alternate() {
	// #region number-slider-alternate
	node := rasm.Init(&slider.Slider{
		Label:  "Angle",
		Value:  -15,
		Vmin:   -180.0,
		HasMin: true,
		Vmax:   180.0,
		HasMax: true,
		Step:   5.0,
		Suffix: "°",
	})
	// #endregion number-slider-alternate
	example.Show("number-slider", 440, 100, node)
}
