// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tree-basic
	root := ui.NewTreeItem("Scene", ui.TreeItemOpts{Icon: "SCENE_DATA"},
		ui.NewTreeItem("Cube", ui.TreeItemOpts{
			Icon:    "MESH_CUBE",
			Toggles: map[string]bool{"hide": true},
		}),
		ui.NewTreeItem("Camera", ui.TreeItemOpts{Icon: "CAMERA_DATA"}),
		ui.NewTreeItem("Collection", ui.TreeItemOpts{Icon: "OUTLINER_COLLECTION"},
			ui.NewTreeItem("Light", ui.TreeItemOpts{Icon: "LIGHT"}),
		),
	)
	tree := ui.TreeView([]*ui.TreeItem{root}, ui.TreeViewOpts{
		Rows:    6,
		Columns: []string{"hide", "render"},
	})
	// #endregion tree-basic
	example.Show("tree-basic", 400, 300, tree)
}
