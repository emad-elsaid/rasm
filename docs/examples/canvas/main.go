// SPDX-License-Identifier: GPL-3.0-or-later

// Command canvas draws shapes and text from a canvas display list.
package main

import (
	"image/color"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/canvas"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region canvas
	drawing := rasm.Init(&canvas.Canvas{})
	drawing.SetHeight(8)
	drawing.AddItem(&canvas.Item{
		ID: 1, Type: canvas.ItemRoundrect,
		Coords: []float32{12, 10, 300, 78},
		Radius: 8, Fill: color.NRGBA{56, 92, 143, 255},
	})
	drawing.AddItem(&canvas.Item{
		ID: 2, Type: canvas.ItemText, Text: "Canvas display list",
		Coords: []float32{28, 34}, Size: 18,
		Fill:   color.NRGBA{255, 255, 255, 255},
		Anchor: rasm.AnchorN | rasm.AnchorW,
	})

	root := drawing
	// #endregion canvas
	example.Show("canvas", 520, 180, root)
}

func alternate() {
	// #region canvas-alternate
	drawing := rasm.Init(&canvas.Canvas{})
	drawing.SetHeight(8)
	drawing.AddItem(&canvas.Item{
		ID: 1, Type: canvas.ItemRoundrect,
		Coords: []float32{12, 10, 360, 92},
		Radius: 20, Fill: color.NRGBA{31, 122, 82, 255},
	})
	drawing.AddItem(&canvas.Item{
		ID: 2, Type: canvas.ItemText, Text: "Configured canvas",
		Coords: []float32{32, 40}, Size: 24,
		Fill:   color.NRGBA{255, 235, 166, 255},
		Anchor: rasm.AnchorN | rasm.AnchorW,
	})

	root := drawing
	// #endregion canvas-alternate
	example.Show("canvas", 520, 180, root)
}
