// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiviews "github.com/emad-elsaid/bui-go/ui/views"
)

func main() {
	// #region grid-basic
	grid := uiviews.GridView([]uiviews.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: &ui.Color{0.9, 0.2, 0.2, 1}},
		{Label: "Green", Color: &ui.Color{0.2, 0.9, 0.2, 1}},
		{Label: "Blue", Color: &ui.Color{0.2, 0.3, 0.9, 1}},
	}, 0, uiviews.GridViewOpts{Tile: 3, Rows: 2})
	// #endregion grid-basic
	example.Show("grid-basic", 380, 280, grid)
}
