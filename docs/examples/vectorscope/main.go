// SPDX-License-Identifier: GPL-3.0-or-later

// Command vectorscope measures a synthetic color sweep.
package main

import (
	"image"
	"image/color"
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/vectorscope"
)

func main() {
	// #region vectorscope
	frame := image.NewRGBA(image.Rect(0, 0, 720, 120))

	for x := range 720 {
		hue := float64(x) * math.Pi / 360
		for y := range 120 {
			gain := float64(y) * (0.72 + 0.28*math.Cos(3*hue))
			channel := func(phase float64) uint8 {
				return uint8(128 + gain*math.Cos(hue+phase))
			}
			frame.SetRGBA(x, y, color.RGBA{channel(0), channel(2 * math.Pi / 3), channel(-2 * math.Pi / 3), 255})
		}
	}

	scope := rasm.Init(&vectorscope.Vectorscope{Input: frame, SkinToneLine: true})
	// #endregion vectorscope
	example.Show("vectorscope", 360, 340, scope)
}
