// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	uiviews "github.com/emad-elsaid/bui-go/ui/views"
)

func main() {
	// #region list-basic
	list := uiviews.ListView([]string{"Cube", "Camera", "Light", "Mesh", "Empty"}, 0, uiviews.ListViewOpts{
		Rows:  5,
		Icons: []string{"MESH_CUBE", "CAMERA_DATA", "LIGHT", "MESH_DATA", "EMPTY_DATA"},
	})
	// #endregion list-basic
	example.Show("list-basic", 340, 260, list)
}
