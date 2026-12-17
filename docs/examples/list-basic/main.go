// SPDX-License-Identifier: GPL-3.0-or-later

// Command list-basic displays scene objects in an icon list.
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
	// #region list-basic
	list := lists.NewListView(
		[]string{"Cube", "Camera", "Light", "Mesh", "Empty"},
		0, lists.ListViewOpts{
			Rows: 5,
			Icons: []string{
				"MESH_CUBE", "CAMERA_DATA", "LIGHT",
				"MESH_DATA", "EMPTY_DATA",
			},
		})
	// #endregion list-basic
	example.Show("list-basic", 340, 260, list)
}

func alternate() {
	// #region list-basic-alternate
	list := lists.NewListView(
		[]string{"Sphere", "Suzanne", "Cylinder", "Plane"}, 1,
		lists.ListViewOpts{
			Rows: 4,
			Icons: []string{
				"MESH_UVSPHERE", "MESH_MONKEY",
				"MESH_CYLINDER", "MESH_PLANE",
			},
		},
	)
	// #endregion list-basic-alternate
	example.Show("list-basic-alternate", 340, 240, list)
}
