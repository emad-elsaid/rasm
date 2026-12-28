// SPDX-License-Identifier: GPL-3.0-or-later

// Command list-basic displays scene objects in an icon list.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/list"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region list-basic
	items := rasm.Init(&list.List{
		Items: []string{"Cube", "Camera", "Light", "Mesh", "Empty"},
		Rows:  5,
		ItemIcons: []icons.Icon{
			icons.MeshCube(), icons.CameraData(), icons.Light(),
			icons.MeshData(), icons.EmptyData(),
		},
	})
	// #endregion list-basic
	example.Show("list-basic", 340, 260, items)
}

func alternate() {
	// #region list-basic-alternate
	items := rasm.Init(&list.List{
		Items: []string{"Sphere", "Suzanne", "Cylinder", "Plane"},
		Value: 1,
		Rows:  4,
		ItemIcons: []icons.Icon{
			icons.MeshUvsphere(), icons.MeshMonkey(),
			icons.MeshCylinder(), icons.MeshPlane(),
		},
	})
	// #endregion list-basic-alternate
	example.Show("list-basic-alternate", 340, 240, items)
}
