// SPDX-License-Identifier: GPL-3.0-or-later

// Command icons pairs scene actions and objects with named icons.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/row"
)

func main() {
	// #region icons
	row := row.New(row.Opt{}, label.New("Mesh", label.Opt{Icon: icons.MeshData()}),
		label.New("Camera", label.Opt{Icon: icons.CameraData()}),
		button.New("Delete", button.Opt{Icon: icons.Trash(), OnClick: func() {}}),
	)
	// #endregion icons
	example.Show("icons", 480, 110, row)
}
