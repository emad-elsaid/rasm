// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-data
	root := ui.NewTreeItem("Scene", ui.TreeItemOpts{Icon: "SCENE_DATA"},
		ui.NewTreeItem("Cube", ui.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Toggles: map[string]bool{"hide": true},
		}),
		ui.NewTreeItem("Camera", ui.TreeItemOpts{Icon: "CAMERA_DATA"}),
	)
	tree := ui.TreeView([]*ui.TreeItem{root}, ui.TreeViewOpts{
		Rows:    5,
		Columns: []string{"hide", "render"},
	})
	list := ui.ListView([]string{"Cube", "Camera", "Light", "Mesh"}, 0, ui.ListViewOpts{
		Rows:  5,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA"},
	})
	grid := ui.GridView([]ui.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: &ui.Color{0.9, 0.2, 0.2, 1}},
		{Label: "Green", Color: &ui.Color{0.2, 0.9, 0.2, 1}},
	}, 0, ui.GridViewOpts{Tile: 3, Rows: 2})
	row := ui.Row(ui.StackOpts{},
		ui.Panel("List", ui.PanelOpts{}, list),
		ui.Panel("Outliner", ui.PanelOpts{}, tree),
		ui.Panel("Tiles", ui.PanelOpts{}, grid),
	)
	// #endregion tour-data
	example.Show("tour-data", 900, 340, row)
}
