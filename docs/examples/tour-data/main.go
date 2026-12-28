// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-data compares tree, list and grid views.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/gridview"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tree"
)

func main() {
	// #region tour-data
	root := &tree.Node{
		Label: "Scene", Icon: icons.SceneData(),
		Children: []*tree.Node{
			{Label: "Cube", Icon: icons.MeshCube(), Toggles: map[string]bool{"hide": true}},
			{Label: "Camera", Icon: icons.CameraData()},
		},
	}
	hierarchy := rasm.Init(&tree.Tree{Roots: []*tree.Node{root}, Rows: 5, Columns: []string{"hide", "render"}})
	objects := rasm.Init(&list.List{
		Items:     []string{"Cube", "Camera", "Light", "Mesh"},
		Rows:      5,
		ItemIcons: []icons.Icon{icons.MeshCube(), icons.CameraData(), icons.Light(), icons.MeshData()},
	})
	grid := rasm.Init(&gridview.Gridview{
		Tiles: []gridview.GridItem{
			{Label: "Material", Icon: icons.Material()},
			{Label: "Red", Color: &colors.Color{0.9, 0.2, 0.2, 1}},
			{Label: "Green", Color: &colors.Color{0.2, 0.9, 0.2, 1}},
		},
		Tile:        3,
		HeightUnits: 2,
	})
	views := rasm.Init(&row.Row{
		Content: []rasm.Widget{
			rasm.Init(&panel.Panel{Title: text.Text{String: "List"}, Content: []rasm.Widget{objects}}),
			rasm.Init(&panel.Panel{Title: text.Text{String: "Outliner"}, Content: []rasm.Widget{hierarchy}}),
			rasm.Init(&panel.Panel{Title: text.Text{String: "Tiles"}, Content: []rasm.Widget{grid}}),
		},
	})
	// #endregion tour-data
	example.Show("tour-data", 900, 340, views)
}
