// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiviews "github.com/emad-elsaid/bui-go/ui/views"
)

func main() {
	// #region data-views
	list := uiviews.ListView([]string{"Cube", "Camera", "Light", "Mesh", "Empty"}, 0, uiviews.ListViewOpts{
		Rows:  5,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA", "EMPTY_DATA"},
	})

	root := uiviews.NewTreeItem("Scene", uiviews.TreeItemOpts{Icon: "SCENE_DATA"},
		uiviews.NewTreeItem("Cube", uiviews.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Toggles: map[string]bool{"hide": true},
		}),
		uiviews.NewTreeItem("Camera", uiviews.TreeItemOpts{Icon: "CAMERA_DATA"}),
		uiviews.NewTreeItem("Collection", uiviews.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
			uiviews.NewTreeItem("Light", uiviews.TreeItemOpts{Icon: "LIGHT"}),
		),
	)
	tree := uiviews.TreeView([]*uiviews.TreeItem{root}, uiviews.TreeViewOpts{
		Rows:    6,
		Columns: []string{"hide", "render"},
	})

	grid := uiviews.GridView([]uiviews.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: &ui.Color{0.9, 0.2, 0.2, 1}},
		{Label: "Green", Color: &ui.Color{0.2, 0.9, 0.2, 1}},
		{Label: "Blue", Color: &ui.Color{0.2, 0.3, 0.9, 1}},
	}, 0, uiviews.GridViewOpts{Tile: 3, Rows: 2})

	row := ui.Row(ui.Panel("List", list),
		ui.Panel("Outliner", tree),
		ui.Panel("Tiles", grid),
	)
	app := ui.NewWith("Data views", [2]int{920, 340}, ui.AppOpts{
		Padding: new(16),
		Spacing: new(10),
	}, row)
	// #endregion data-views
	example.Run(app)
}
