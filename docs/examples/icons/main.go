// SPDX-License-Identifier: GPL-3.0-or-later

// Command icons pairs scene actions and objects with named icons.
package main

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
)

func main() {
	// #region icons
	row := kit.NewRow(kit.NewLabel("Mesh", kit.LabelOpts{Icon: "MESH_DATA"}),
		kit.NewLabel("Camera", kit.LabelOpts{Icon: "CAMERA_DATA"}),
		controls.NewButton("Delete", controls.ButtonOpts{Icon: "TRASH", OnClick: func() {}}),
	)
	// #endregion icons
	example.Show("icons", 480, 110, row)
}
