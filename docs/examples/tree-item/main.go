// SPDX-License-Identifier: GPL-3.0-or-later

// Command tree-item attaches icons, data and toggles to nested tree entries.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiviews "github.com/emad-elsaid/bui-go/ui/views"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region tree-item
	root := uiviews.NewTreeItem(
		"Scene", uiviews.TreeItemOpts{Icon: "SCENE_DATA"},
		uiviews.NewTreeItem("Cube", uiviews.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Data:    "cube",
			Toggles: map[string]bool{"hide": true},
		}),
	)
	tree := uiviews.TreeView(
		[]*uiviews.TreeItem{root},
		uiviews.TreeViewOpts{Rows: 4},
	)
	// #endregion tree-item
	example.Show("tree-item", 360, 220, tree)
}

func alternate() {
	// #region tree-item-alternate
	root := uiviews.NewTreeItem(
		"Assets", uiviews.TreeItemOpts{
			Icon:     "FILE_FOLDER",
			Expanded: new(false),
		},
		uiviews.NewTreeItem("Texture", uiviews.TreeItemOpts{
			Icon:    "IMAGE_DATA",
			Data:    "texture.png",
			Toggles: map[string]bool{"hide": false},
		}),
	)
	root.SetExpanded(true)
	tree := uiviews.TreeView(
		[]*uiviews.TreeItem{root},
		uiviews.TreeViewOpts{Rows: 5},
	)
	// #endregion tree-item-alternate
	example.Show("tree-item-alternate", 360, 240, tree)
}
