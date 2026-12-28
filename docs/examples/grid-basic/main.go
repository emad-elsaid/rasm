// SPDX-License-Identifier: GPL-3.0-or-later

// Command grid-basic presents materials as icon and color tiles.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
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
			{Label: "Red", Color: &colors.Color{0.9, 0.2, 0.2, 1}},
			{Label: "Green", Color: &colors.Color{0.2, 0.9, 0.2, 1}},
			{Label: "Blue", Color: &colors.Color{0.2, 0.3, 0.9, 1}},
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
			{Label: "Gold", Color: &colors.Color{0.9, 0.65, 0.1, 1}},
			{Label: "Ocean", Color: &colors.Color{0.1, 0.35, 0.8, 1}},
			{Label: "Leaf", Color: &colors.Color{0.2, 0.65, 0.25, 1}},
		},
		Value:       2,
		Tile:        3.5,
		HeightUnits: 2.5,
	})
	// #endregion grid-basic-alternate
	example.Show("grid-basic-alternate", 400, 300, grid)
}
