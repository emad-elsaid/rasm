// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region list-basic
	list := ui.ListView([]string{"Cube", "Camera", "Light", "Mesh", "Empty"}, 0, ui.ListViewOpts{
		Rows:  5,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA", "EMPTY_DATA"},
	})
	// #endregion list-basic
	example.Show("list-basic", 340, 260, list)
}
