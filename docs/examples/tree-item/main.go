// SPDX-License-Identifier: GPL-3.0-or-later

// Command tree-item attaches icons, data and toggles to nested tree entries.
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
	// #region tree-item
	root := lists.NewTreeItemWith(
		"Scene", lists.TreeItemOpts{Icon: "SCENE_DATA"},
		lists.NewTreeItemWith("Cube", lists.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Data:    "cube",
			Toggles: map[string]bool{"hide": true},
		}),
	)
	tree := lists.NewTreeView(
		[]*lists.TreeItem{root},
		lists.TreeViewOpts{Rows: 4},
	)
	// #endregion tree-item
	example.Show("tree-item", 360, 220, tree)
}

func alternate() {
	// #region tree-item-alternate
	root := lists.NewTreeItemWith(
		"Assets", lists.TreeItemOpts{
			Icon:     "FILE_FOLDER",
			Expanded: new(false),
		},
		lists.NewTreeItemWith("Texture", lists.TreeItemOpts{
			Icon:    "IMAGE_DATA",
			Data:    "texture.png",
			Toggles: map[string]bool{"hide": false},
		}),
	)
	root.SetExpanded(true)
	tree := lists.NewTreeView(
		[]*lists.TreeItem{root},
		lists.TreeViewOpts{Rows: 5},
	)
	// #endregion tree-item-alternate
	example.Show("tree-item-alternate", 360, 240, tree)
}
