// SPDX-License-Identifier: GPL-3.0-or-later

// Command icons pairs scene actions and objects with named icons.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region icons
	row := ui.Row(uiwidgets.Label("Mesh", uiwidgets.LabelOpts{Icon: "MESH_DATA"}),
		uiwidgets.Label("Camera", uiwidgets.LabelOpts{Icon: "CAMERA_DATA"}),
		uiwidgets.Button("Delete", uiwidgets.ButtonOpts{Icon: "TRASH", OnClick: func() {}}),
	)
	// #endregion icons
	example.Show("icons", 480, 110, row)
}
