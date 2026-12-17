// SPDX-License-Identifier: GPL-3.0-or-later

// Command tree-basic displays nested scene objects with icons.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/tree"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region tree-basic
	root := tree.Item(
		"Scene", tree.TreeItemOpts{Icon: "SCENE_DATA"},
		tree.Item("Cube", tree.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Toggles: map[string]bool{"hide": true},
		}),
		tree.Item(
			"Camera", tree.TreeItemOpts{Icon: "CAMERA_DATA"},
		),
		tree.Item(
			"Collection",
			tree.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
			tree.Item("Light", tree.TreeItemOpts{Icon: "LIGHT"}),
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
		"Workspace", tree.TreeItemOpts{Icon: "WORKSPACE"},
		tree.Item("Modeling", tree.TreeItemOpts{
			Icon:    "SCULPTMODE_HLT",
			Toggles: map[string]bool{"select": true},
		}),
		tree.Item("Animation", tree.TreeItemOpts{
			Icon: "ACTION",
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
