// SPDX-License-Identifier: GPL-3.0-or-later

// Command tree-basic displays nested scene objects with icons.
package main

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/lists"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region tree-basic
	root := lists.NewTreeItemWith(
		"Scene", lists.TreeItemOpts{Icon: "SCENE_DATA"},
		lists.NewTreeItemWith("Cube", lists.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Toggles: map[string]bool{"hide": true},
		}),
		lists.NewTreeItemWith(
			"Camera", lists.TreeItemOpts{Icon: "CAMERA_DATA"},
		),
		lists.NewTreeItemWith(
			"Collection",
			lists.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
			lists.NewTreeItemWith("Light", lists.TreeItemOpts{Icon: "LIGHT"}),
		),
	)
	tree := lists.NewTreeView(
		[]*lists.TreeItem{root}, lists.TreeViewOpts{
			Rows:    6,
			Columns: []string{"hide", "render"},
		})
	// #endregion tree-basic
	example.Show("tree-basic", 400, 300, tree)
}

func alternate() {
	// #region tree-basic-alternate
	root := lists.NewTreeItemWith(
		"Workspace", lists.TreeItemOpts{Icon: "WORKSPACE"},
		lists.NewTreeItemWith("Modeling", lists.TreeItemOpts{
			Icon:    "SCULPTMODE_HLT",
			Toggles: map[string]bool{"select": true},
		}),
		lists.NewTreeItemWith("Animation", lists.TreeItemOpts{
			Icon: "ACTION",
		}),
	)
	tree := lists.NewTreeView(
		[]*lists.TreeItem{root},
		lists.TreeViewOpts{
			Rows:    5,
			Columns: []string{"select", "lock"},
		},
	)
	// #endregion tree-basic-alternate
	example.Show("tree-basic-alternate", 400, 280, tree)
}
