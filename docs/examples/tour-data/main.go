// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-data compares tree, list and grid views.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/lists"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region tour-data
	root := lists.NewTreeItemWith("Scene", lists.TreeItemOpts{Icon: "SCENE_DATA"},
		lists.NewTreeItemWith("Cube", lists.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Toggles: map[string]bool{"hide": true},
		}),
		lists.NewTreeItemWith("Camera", lists.TreeItemOpts{Icon: "CAMERA_DATA"}),
	)
	tree := lists.NewTreeView([]*lists.TreeItem{root}, lists.TreeViewOpts{
		Rows:    5,
		Columns: []string{"hide", "render"},
	})
	list := lists.NewListView([]string{"Cube", "Camera", "Light", "Mesh"}, 0, lists.ListViewOpts{
		Rows:  5,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA"},
	})
	grid := lists.NewGridView([]lists.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: &kit.Color{0.9, 0.2, 0.2, 1}},
		{Label: "Green", Color: &kit.Color{0.2, 0.9, 0.2, 1}},
	}, 0, lists.GridViewOpts{Tile: 3, Rows: 2})
	row := kit.NewRow(panel.NewPanel("List", list),
		panel.NewPanel("Outliner", tree),
		panel.NewPanel("Tiles", grid),
	)
	// #endregion tour-data
	example.Show("tour-data", 900, 340, row)
}
