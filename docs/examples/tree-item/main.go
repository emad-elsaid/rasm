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
	root := &tree.Node{
		Label: "Scene", Icon: icons.SceneData(),
		Children: []*tree.Node{
			{Label: "Cube", Icon: icons.MeshCube(), Data: "cube", Toggles: map[string]bool{"hide": true}},
		},
	}
	hierarchy := &tree.Tree{Roots: []*tree.Node{root}, Rows: 4}
	// #endregion tree-item
	example.Show("tree-item", 360, 220, hierarchy)
}

func alternate() {
	// #region tree-item-alternate
	root := &tree.Node{
		Label: "Assets", Icon: icons.FileFolder(), Collapsed: true,
		Children: []*tree.Node{
			{Label: "Texture", Icon: icons.ImageData(), Data: "texture.png", Toggles: map[string]bool{"hide": false}},
		},
	}
	root.SetExpanded(true)

	hierarchy := &tree.Tree{Roots: []*tree.Node{root}, Rows: 5}
	// #endregion tree-item-alternate
	example.Show("tree-item-alternate", 360, 240, hierarchy)
}
