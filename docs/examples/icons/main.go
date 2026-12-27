// SPDX-License-Identifier: GPL-3.0-or-later

// Command icons pairs scene actions and objects with named icons.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region icons
	content := rasm.Init(&row.Row{
		Content: []rasm.Widget{
			text.New("Mesh", text.Opt{Icon: icons.MeshData()}),
			text.New("Camera", text.Opt{Icon: icons.CameraData()}),
			button.New("Delete", button.Opt{Icon: icons.Trash(), OnClick: func() {}}),
		},
	})
	// #endregion icons
	example.Show("icons", 480, 110, content)
}
