// SPDX-License-Identifier: GPL-3.0-or-later

// Command icons pairs scene actions and objects with named icons.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region icons
	content := rasm.Init(&row.Row{
		Content: []rasm.Widget{
			image.IconLabel(icons.MeshData(), &text.Text{String: "Mesh"}),
			image.IconLabel(icons.CameraData(), &text.Text{String: "Camera"}),
			rasm.Init(&button.Button{String: "Delete", Icon: icons.Trash(), OnClick: func() {}}),
		},
	})
	// #endregion icons
	example.Show("icons", 480, 110, content)
}
