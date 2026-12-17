// SPDX-License-Identifier: GPL-3.0-or-later

// Command icons pairs scene actions and objects with named icons.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
)

func main() {
	// #region icons
	row := row.New(row.Opt{}, label.New("Mesh", label.Opt{Icon: "MESH_DATA"}),
		label.New("Camera", label.Opt{Icon: "CAMERA_DATA"}),
		button.New("Delete", button.Opt{Icon: "TRASH", OnClick: func() {}}),
	)
	// #endregion icons
	example.Show("icons", 480, 110, row)
}
