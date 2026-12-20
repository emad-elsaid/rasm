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
	root := tree.Item(
		"Scene", tree.TreeItemOpts{Icon: icons.SceneData},
		tree.Item("Cube", tree.TreeItemOpts{
			Icon:    icons.MeshCube,
			Toggles: map[string]bool{"hide": true},
		}),
		tree.Item(
			"Camera", tree.TreeItemOpts{Icon: icons.CameraData},
		),
		tree.Item(
			"Collection",
			tree.TreeItemOpts{Icon: icons.OutlinerCollection},
			tree.Item("Light", tree.TreeItemOpts{Icon: icons.Light}),
		),
	)
	tree := tree.New(
		[]*tree.TreeItem{root}, tree.Opt{
			Rows:    6,
			Columns: []string{"hide", "render"},
		})
	// #endregion tree-basic
	example.Show("tree-basic", 400, 300, tree)
}

func alternate() {
	// #region tree-basic-alternate
	root := tree.Item(
		"Workspace", tree.TreeItemOpts{Icon: icons.Workspace},
		tree.Item("Modeling", tree.TreeItemOpts{
			Icon:    icons.SculptmodeHlt,
			Toggles: map[string]bool{"select": true},
		}),
		tree.Item("Animation", tree.TreeItemOpts{
			Icon: icons.Action,
		}),
	)
	tree := tree.New(
		[]*tree.TreeItem{root},
		tree.Opt{
			Rows:    5,
			Columns: []string{"select", "lock"},
		},
	)
	// #endregion tree-basic-alternate
	example.Show("tree-basic-alternate", 400, 280, tree)
}
