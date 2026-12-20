// SPDX-License-Identifier: GPL-3.0-or-later

// Command eyedropper samples pixels from a painted canvas.
package main

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/canvas"
	"github.com/emad-elsaid/bui-go/kit/widgets/eyedropper"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
)

func main() {
	// #region eyedropper
	palette := canvas.New(canvas.Opt{})
	palette.SetGeometry(kit.Geom{Reqh: 92})
	colors := [][4]float32{
		{0.9, 0.2, 0.3, 1},
		{1, 0.65, 0.1, 1},
		{0.1, 0.8, 0.55, 1},
		{0.1, 0.5, 1, 1},
		{0.6, 0.3, 0.95, 1},
	}

	for i, color := range colors {
		x := float32(i * 60)
		palette.AddItem(&canvas.CanvasItem{
			ID: i + 1, Type: canvas.ItemRoundrect, Radius: 6,
			Coords: []float32{x, 4, x + 56, 88}, Fill: color,
		})
	}
	result := label.New("No pixel selected", label.Opt{})
	pick := button.New("Pick a pixel", button.Opt{OnClick: func() {
		palette.Ctx().BeginModal(eyedropper.New(func(rgb [3]float32) {
			result.SetText(fmt.Sprintf("RGB: %.0f, %.0f, %.0f", rgb[0]*255, rgb[1]*255, rgb[2]*255))
		}))
	}})
	// #endregion eyedropper
	example.Show("eyedropper", 480, 300, pick, palette, result)
}
