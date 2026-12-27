// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-data compares tree, list and grid views.
package main

import (
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/gridview"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/tree"
)

func main() {
	// #region tour-data
	root := tree.Item("Scene", tree.NodeOpts{Icon: icons.SceneData()},
		tree.Item("Cube", tree.NodeOpts{
			Icon:    icons.MeshCube(),
			Toggles: map[string]bool{"hide": true},
		}),
		tree.Item("Camera", tree.NodeOpts{Icon: icons.CameraData()}),
	)
	hierarchy := tree.New([]*tree.Node{root}, tree.Opt{
		Rows:    5,
		Columns: []string{"hide", "render"},
	})
	objects := list.New([]string{"Cube", "Camera", "Light", "Mesh"}, 0, list.Opt{
		Rows:  5,
		Icons: []icons.Icon{icons.MeshCube(), icons.CameraData(), icons.Light(), icons.MeshData()},
	})
	grid := gridview.New([]gridview.GridItem{
		{Label: "Material", Icon: icons.Material()},
		{Label: "Red", Color: &colors.Color{0.9, 0.2, 0.2, 1}},
		{Label: "Green", Color: &colors.Color{0.2, 0.9, 0.2, 1}},
	}, 0, gridview.Opt{Tile: 3, Rows: 2})
	views := row.New(row.Opt{}, panel.New("List", panel.Opt{}, objects),
		panel.New("Outliner", panel.Opt{}, hierarchy),
		panel.New("Tiles", panel.Opt{}, grid),
	)
	// #endregion tour-data
	example.Show("tour-data", 900, 340, views)
}
