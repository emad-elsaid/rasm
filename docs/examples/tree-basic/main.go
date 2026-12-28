// SPDX-License-Identifier: GPL-3.0-or-later

// Command tree-basic displays nested scene objects with icons.
package main

import (
	"github.com/emad-elsaid/rasm"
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
	root := tree.Item(
		"Scene", tree.NodeOpts{Icon: icons.SceneData()},
		tree.Item("Cube", tree.NodeOpts{
			Icon:    icons.MeshCube(),
			Toggles: map[string]bool{"hide": true},
		}),
		tree.Item(
			"Camera", tree.NodeOpts{Icon: icons.CameraData()},
		),
		tree.Item(
			"Collection",
			tree.NodeOpts{Icon: icons.OutlinerCollection()},
			tree.Item("Light", tree.NodeOpts{Icon: icons.Light()}),
		),
	)
	hierarchy := rasm.Init(&tree.Tree{Roots: []*tree.Node{root}, Rows: 6, Columns: []string{"hide", "render"}})
	// #endregion tree-basic
	example.Show("tree-basic", 400, 300, hierarchy)
}

func alternate() {
	// #region tree-basic-alternate
	root := tree.Item(
		"Workspace", tree.NodeOpts{Icon: icons.Workspace()},
		tree.Item("Modeling", tree.NodeOpts{
			Icon:    icons.SculptmodeHlt(),
			Toggles: map[string]bool{"select": true},
		}),
		tree.Item("Animation", tree.NodeOpts{
			Icon: icons.Action(),
		}),
	)
	hierarchy := rasm.Init(&tree.Tree{Roots: []*tree.Node{root}, Rows: 5, Columns: []string{"select", "lock"}})
	// #endregion tree-basic-alternate
	example.Show("tree-basic-alternate", 400, 280, hierarchy)
}
