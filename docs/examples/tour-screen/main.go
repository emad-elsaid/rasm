// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-screen divides a screen into a viewport and an outliner.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region tour-screen
	viewport := rasm.Init(&area.Area{
		EditorName: "3D Viewport",
		Body:       rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Viewport body"})}}),
		Header: []rasm.Widget{
			rasm.Init(&text.Text{String: "View"}),
			rasm.Init(&text.Text{String: "Object Mode"}),
		},
	})
	outliner := rasm.Init(&area.Area{
		EditorName: "Outliner",
		Body: rasm.Init(&column.Column{
			Content: []rasm.Widget{
				rasm.Init(&text.Text{String: "Scene"}),
				rasm.Init(&text.Text{String: "Camera"}),
				rasm.Init(&text.Text{String: "Light"}),
			},
		}),
		Header: []rasm.Widget{
			rasm.Init(&text.Text{String: "Outliner"}),
		},
	})
	workspace := rasm.Init(&screen.Screen{Axis: screen.AxisV, Factor: 0.6, Areas: []*area.Area{viewport, outliner}})
	// #endregion tour-screen
	example.ShowFilled("tour-screen", 800, 400, workspace)
}
