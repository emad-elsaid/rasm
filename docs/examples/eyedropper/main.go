// SPDX-License-Identifier: GPL-3.0-or-later

// Command eyedropper samples pixels from a painted canvas.
package main

import (
	"fmt"
	"image/color"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/eyedropper"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region eyedropper
	palette := rasm.Init(&canvas.Canvas{})
	palette.SetGeometry(rasm.Geom{Reqh: 92})

	colors := []color.NRGBA{
		{230, 51, 77, 255},
		{255, 166, 26, 255},
		{26, 204, 140, 255},
		{26, 128, 255, 255},
		{153, 77, 242, 255},
	}

	for i, fill := range colors {
		x := float32(i * 60)
		palette.AddItem(&canvas.Item{
			ID: i + 1, Type: canvas.ItemRoundrect, Radius: 6,
			Coords: []float32{x, 4, x + 56, 88}, Fill: fill,
		})
	}

	result := rasm.Init(&text.Text{String: "No pixel selected"})
	pick := rasm.Init(&button.Button{
		String: "Pick a pixel",
		OnClick: func() {
			palette.Ctx().BeginModal(rasm.Init(&eyedropper.Eyedropper{
				Pick: func(rgb [3]float32) {
					result.SetText(fmt.Sprintf("RGB: %.0f, %.0f, %.0f", rgb[0]*255, rgb[1]*255, rgb[2]*255))
				},
			}))
		},
	})
	// #endregion eyedropper
	example.Show("eyedropper", 480, 300, pick, palette, result)
}
