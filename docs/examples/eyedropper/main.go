// SPDX-License-Identifier: GPL-3.0-or-later

// Command eyedropper samples pixels from a painted canvas.
package main

import (
	"fmt"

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

	colors := [][4]float32{
		{0.9, 0.2, 0.3, 1},
		{1, 0.65, 0.1, 1},
		{0.1, 0.8, 0.55, 1},
		{0.1, 0.5, 1, 1},
		{0.6, 0.3, 0.95, 1},
	}

	for i, color := range colors {
		x := float32(i * 60)
		palette.AddItem(&canvas.Item{
			ID: i + 1, Type: canvas.ItemRoundrect, Radius: 6,
			Coords: []float32{x, 4, x + 56, 88}, Fill: color,
		})
	}

	result := rasm.Init(&text.Text{Text: "No pixel selected"})
	pick := rasm.Init(&button.Button{
		Caption: text.Text{Text: "Pick a pixel"},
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
