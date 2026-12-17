// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-data compares tree, list and grid views.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiviews "github.com/emad-elsaid/bui-go/ui/views"
)

func main() {
	// #region tour-data
	root := uiviews.NewTreeItem("Scene", uiviews.TreeItemOpts{Icon: "SCENE_DATA"},
		uiviews.NewTreeItem("Cube", uiviews.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Toggles: map[string]bool{"hide": true},
		}),
		uiviews.NewTreeItem("Camera", uiviews.TreeItemOpts{Icon: "CAMERA_DATA"}),
	)
	tree := uiviews.TreeView([]*uiviews.TreeItem{root}, uiviews.TreeViewOpts{
		Rows:    5,
		Columns: []string{"hide", "render"},
	})
	list := uiviews.ListView([]string{"Cube", "Camera", "Light", "Mesh"}, 0, uiviews.ListViewOpts{
		Rows:  5,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA"},
	})
	grid := uiviews.GridView([]uiviews.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: &ui.Color{0.9, 0.2, 0.2, 1}},
		{Label: "Green", Color: &ui.Color{0.2, 0.9, 0.2, 1}},
	}, 0, uiviews.GridViewOpts{Tile: 3, Rows: 2})
	row := ui.Row(ui.Panel("List", list),
		ui.Panel("Outliner", tree),
		ui.Panel("Tiles", grid),
	)
	// #endregion tour-data
	example.Show("tour-data", 900, 340, row)
}
