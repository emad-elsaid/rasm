// SPDX-License-Identifier: GPL-3.0-or-later

// Command grid-basic presents materials as icon and color tiles.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/lists"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region grid-basic
	grid := lists.NewGridView([]lists.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: &kit.Color{0.9, 0.2, 0.2, 1}},
		{Label: "Green", Color: &kit.Color{0.2, 0.9, 0.2, 1}},
		{Label: "Blue", Color: &kit.Color{0.2, 0.3, 0.9, 1}},
	}, 0, lists.GridViewOpts{Tile: 3, Rows: 2})
	// #endregion grid-basic
	example.Show("grid-basic", 380, 280, grid)
}

func alternate() {
	// #region grid-basic-alternate
	grid := lists.NewGridView([]lists.GridItem{
		{Label: "Wood", Icon: "MATERIAL"},
		{Label: "Gold", Color: &kit.Color{0.9, 0.65, 0.1, 1}},
		{Label: "Ocean", Color: &kit.Color{0.1, 0.35, 0.8, 1}},
		{Label: "Leaf", Color: &kit.Color{0.2, 0.65, 0.25, 1}},
	}, 2, lists.GridViewOpts{Tile: 3.5, Rows: 2.5})
	// #endregion grid-basic-alternate
	example.Show("grid-basic-alternate", 400, 300, grid)
}
