// SPDX-License-Identifier: GPL-3.0-or-later

// Command tree-basic displays nested scene objects with icons.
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
	// #region tree-basic
	root := uiviews.NewTreeItem(
		"Scene", uiviews.TreeItemOpts{Icon: "SCENE_DATA"},
		uiviews.NewTreeItem("Cube", uiviews.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Toggles: map[string]bool{"hide": true},
		}),
		uiviews.NewTreeItem(
			"Camera", uiviews.TreeItemOpts{Icon: "CAMERA_DATA"},
		),
		uiviews.NewTreeItem(
			"Collection",
			uiviews.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
			uiviews.NewTreeItem("Light", uiviews.TreeItemOpts{Icon: "LIGHT"}),
		),
	)
	tree := uiviews.TreeView(
		[]*uiviews.TreeItem{root}, uiviews.TreeViewOpts{
			Rows:    6,
			Columns: []string{"hide", "render"},
		})
	// #endregion tree-basic
	example.Show("tree-basic", 400, 300, tree)
}

func alternate() {
	// #region tree-basic-alternate
	root := uiviews.NewTreeItem(
		"Workspace", uiviews.TreeItemOpts{Icon: "WORKSPACE"},
		uiviews.NewTreeItem("Modeling", uiviews.TreeItemOpts{
			Icon:    "SCULPTMODE_HLT",
			Toggles: map[string]bool{"select": true},
		}),
		uiviews.NewTreeItem("Animation", uiviews.TreeItemOpts{
			Icon: "ACTION",
		}),
	)
	tree := uiviews.TreeView(
		[]*uiviews.TreeItem{root},
		uiviews.TreeViewOpts{
			Rows:    5,
			Columns: []string{"select", "lock"},
		},
	)
	// #endregion tree-basic-alternate
	example.Show("tree-basic-alternate", 400, 280, tree)
}
