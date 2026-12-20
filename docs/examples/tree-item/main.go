// SPDX-License-Identifier: GPL-3.0-or-later

// Command tree-item attaches icons, data and toggles to nested tree entries.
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
	// #region tree-item
	root := tree.Item(
		"Scene", tree.TreeItemOpts{Icon: icons.SceneData},
		tree.Item("Cube", tree.TreeItemOpts{
			Icon:    icons.MeshCube,
			Data:    "cube",
			Toggles: map[string]bool{"hide": true},
		}),
	)
	tree := tree.New(
		[]*tree.TreeItem{root},
		tree.Opt{Rows: 4},
	)
	// #endregion tree-item
	example.Show("tree-item", 360, 220, tree)
}

func alternate() {
	// #region tree-item-alternate
	root := tree.Item(
		"Assets", tree.TreeItemOpts{
			Icon:     icons.FileFolder,
			Expanded: new(false),
		},
		tree.Item("Texture", tree.TreeItemOpts{
			Icon:    icons.ImageData,
			Data:    "texture.png",
			Toggles: map[string]bool{"hide": false},
		}),
	)
	root.SetExpanded(true)
	tree := tree.New(
		[]*tree.TreeItem{root},
		tree.Opt{Rows: 5},
	)
	// #endregion tree-item-alternate
	example.Show("tree-item-alternate", 360, 240, tree)
}
