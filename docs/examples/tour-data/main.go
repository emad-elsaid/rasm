// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-data compares tree, list and grid views.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/gridview"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/tree"
)

func main() {
	// #region tour-data
	root := tree.Item("Scene", tree.TreeItemOpts{Icon: "SCENE_DATA"},
		tree.Item("Cube", tree.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Toggles: map[string]bool{"hide": true},
		}),
		tree.Item("Camera", tree.TreeItemOpts{Icon: "CAMERA_DATA"}),
	)
	tree := tree.New([]*tree.TreeItem{root}, tree.Opt{
		Rows:    5,
		Columns: []string{"hide", "render"},
	})
	list := list.New([]string{"Cube", "Camera", "Light", "Mesh"}, 0, list.Opt{
		Rows:  5,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA"},
	})
	grid := gridview.New([]gridview.GridItem{
		{Label: "Material", Icon: "MATERIAL"},
		{Label: "Red", Color: &kit.Color{0.9, 0.2, 0.2, 1}},
		{Label: "Green", Color: &kit.Color{0.2, 0.9, 0.2, 1}},
	}, 0, gridview.Opt{Tile: 3, Rows: 2})
	row := row.New(row.Opt{}, panel.New("List", panel.Opt{}, list),
		panel.New("Outliner", panel.Opt{}, tree),
		panel.New("Tiles", panel.Opt{}, grid),
	)
	// #endregion tour-data
	example.Show("tour-data", 900, 340, row)
}
