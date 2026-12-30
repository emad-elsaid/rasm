// SPDX-License-Identifier: GPL-3.0-or-later

// Command grid-basic presents materials as icon and color tiles.
package main

import (
	"image/color"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/gridview"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region grid-basic
	grid := rasm.Init(&gridview.Gridview{
		Tiles: []gridview.GridItem{
			{Label: "Material", Icon: icons.Material()},
			{Label: "Red", Color: &color.NRGBA{230, 51, 51, 255}},
			{Label: "Green", Color: &color.NRGBA{51, 230, 51, 255}},
			{Label: "Blue", Color: &color.NRGBA{51, 77, 230, 255}},
		},
		Tile:        3,
		HeightUnits: 2,
	})
	// #endregion grid-basic
	example.Show("grid-basic", 380, 280, grid)
}

func alternate() {
	// #region grid-basic-alternate
	grid := rasm.Init(&gridview.Gridview{
		Tiles: []gridview.GridItem{
			{Label: "Wood", Icon: icons.Material()},
			{Label: "Gold", Color: &color.NRGBA{230, 166, 26, 255}},
			{Label: "Ocean", Color: &color.NRGBA{26, 89, 204, 255}},
			{Label: "Leaf", Color: &color.NRGBA{51, 166, 64, 255}},
		},
		Value:       2,
		Tile:        3.5,
		HeightUnits: 2.5,
	})
	// #endregion grid-basic-alternate
	example.Show("grid-basic-alternate", 400, 300, grid)
}
