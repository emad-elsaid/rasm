// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiviews "github.com/emad-elsaid/bui-go/ui/views"
)

func main() {
	// #region tree-basic
	root := uiviews.NewTreeItem("Scene", uiviews.TreeItemOpts{Icon: "SCENE_DATA"},
		uiviews.NewTreeItem("Cube", uiviews.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Toggles: map[string]bool{"hide": true},
		}),
		uiviews.NewTreeItem("Camera", uiviews.TreeItemOpts{Icon: "CAMERA_DATA"}),
		uiviews.NewTreeItem("Collection", uiviews.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
			uiviews.NewTreeItem("Light", uiviews.TreeItemOpts{Icon: "LIGHT"}),
		),
	)
	tree := uiviews.TreeView([]*uiviews.TreeItem{root}, uiviews.TreeViewOpts{
		Rows:    6,
		Columns: []string{"hide", "render"},
	})
	// #endregion tree-basic
	example.Show("tree-basic", 400, 300, tree)
}
