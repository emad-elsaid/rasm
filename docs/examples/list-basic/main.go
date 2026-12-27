// SPDX-License-Identifier: GPL-3.0-or-later

// Command list-basic displays scene objects in an icon list.
package main

import (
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
	items := list.New(
		[]string{"Cube", "Camera", "Light", "Mesh", "Empty"},
		0, list.Opt{
			Rows: 5,
			Icons: []icons.Icon{
				icons.MeshCube(), icons.CameraData(), icons.Light(),
				icons.MeshData(), icons.EmptyData(),
			},
		})
	// #endregion list-basic
	example.Show("list-basic", 340, 260, items)
}

func alternate() {
	// #region list-basic-alternate
	items := list.New(
		[]string{"Sphere", "Suzanne", "Cylinder", "Plane"}, 1,
		list.Opt{
			Rows: 4,
			Icons: []icons.Icon{
				icons.MeshUvsphere(), icons.MeshMonkey(),
				icons.MeshCylinder(), icons.MeshPlane(),
			},
		},
	)
	// #endregion list-basic-alternate
	example.Show("list-basic-alternate", 340, 240, items)
}
