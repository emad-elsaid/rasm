// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region icons
	row := ui.Row(ui.StackOpts{},
		ui.Label("Mesh", ui.LabelOpts{Icon: "MESH_DATA"}),
		ui.Label("Camera", ui.LabelOpts{Icon: "CAMERA_DATA"}),
		ui.Button("Delete", ui.ButtonOpts{Icon: "TRASH", OnClick: func() {}}),
	)
	// #endregion icons
	example.Show("icons", 480, 110, row)
}
