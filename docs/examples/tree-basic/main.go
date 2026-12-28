// SPDX-License-Identifier: GPL-3.0-or-later

// Command tree-basic displays nested scene objects with icons.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/tree"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region tree-basic
	root := &tree.Node{
		Label: "Scene", Icon: icons.SceneData(),
		Children: []*tree.Node{
			{Label: "Cube", Icon: icons.MeshCube(), Toggles: map[string]bool{"hide": true}},
			{Label: "Camera", Icon: icons.CameraData()},
			{
				Label: "Collection", Icon: icons.OutlinerCollection(),
				Children: []*tree.Node{
					{Label: "Light", Icon: icons.Light()},
				},
			},
		},
	}
	hierarchy := &tree.Tree{Roots: []*tree.Node{root}, Rows: 6, Columns: []string{"hide", "render"}}
	// #endregion tree-basic
	example.Show("tree-basic", 400, 300, hierarchy)
}

func alternate() {
	// #region tree-basic-alternate
	root := &tree.Node{
		Label: "Workspace", Icon: icons.Workspace(),
		Children: []*tree.Node{
			{Label: "Modeling", Icon: icons.SculptmodeHlt(), Toggles: map[string]bool{"select": true}},
			{Label: "Animation", Icon: icons.Action()},
		},
	}
	hierarchy := &tree.Tree{Roots: []*tree.Node{root}, Rows: 5, Columns: []string{"select", "lock"}}
	// #endregion tree-basic-alternate
	example.Show("tree-basic-alternate", 400, 280, hierarchy)
}
