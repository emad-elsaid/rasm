// SPDX-License-Identifier: GPL-3.0-or-later

// Command canvas draws shapes and text from a canvas display list.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region canvas
	canvas := uiwidgets.Canvas(ui.Opts{})
	canvas.SetHeight(8)
	kit.CanvasAddItem(canvas, &kit.CanvasItem{
		ID: 1, Type: kit.ItemRoundrect,
		Coords: []float32{12, 10, 300, 78},
		Radius: 8, Fill: [4]float32{0.22, 0.36, 0.56, 1},
	})
	kit.CanvasAddItem(canvas, &kit.CanvasItem{
		ID: 2, Type: kit.ItemText, Text: "Canvas display list",
		Coords: []float32{28, 34}, Size: 18,
		Fill:   [4]float32{1, 1, 1, 1},
		Anchor: kit.AnchorN | kit.AnchorW,
	})
	root := canvas
	// #endregion canvas
	example.Show("canvas", 520, 180, root)
}

func alternate() {
	// #region canvas-alternate
	canvas := uiwidgets.Canvas(ui.Opts{})
	canvas.SetHeight(8)
	kit.CanvasAddItem(canvas, &kit.CanvasItem{
		ID: 1, Type: kit.ItemRoundrect,
		Coords: []float32{12, 10, 360, 92},
		Radius: 20, Fill: [4]float32{0.12, 0.48, 0.32, 1},
	})
	kit.CanvasAddItem(canvas, &kit.CanvasItem{
		ID: 2, Type: kit.ItemText, Text: "Configured canvas",
		Coords: []float32{32, 40}, Size: 24,
		Fill:   [4]float32{1, 0.92, 0.65, 1},
		Anchor: kit.AnchorN | kit.AnchorW,
	})
	root := canvas
	// #endregion canvas-alternate
	example.Show("canvas", 520, 180, root)
}
