// SPDX-License-Identifier: GPL-3.0-or-later

// Command screen places a viewport and an outliner in separate areas.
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
	if example.Alternate() {
		alternate()

		return
	}

	// #region screen
	left := rasm.Init(&area.Area{
		EditorName: "Viewport",
		Body:       rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "3D view"})}}),
	})
	right := rasm.Init(&area.Area{
		EditorName: "Outliner",
		Body:       rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Scene tree"})}}),
	})
	workspace := rasm.Init(&screen.Screen{Axis: screen.AxisV, Factor: 0.65, Areas: []*area.Area{left, right}})
	// #endregion screen
	example.ShowFilled("Screen", 780, 360, workspace)
}

func alternate() {
	// #region screen-alternate
	left := rasm.Init(&area.Area{
		EditorName: "Viewport",
		Body:       rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "3D view"})}}),
	})
	right := rasm.Init(&area.Area{
		EditorName: "Outliner",
		Body:       rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Scene tree"})}}),
	})
	workspace := rasm.Init(&screen.Screen{Axis: screen.AxisH, Factor: 0.35, Areas: []*area.Area{left, right}})
	// #endregion screen-alternate
	example.ShowFilled("Screen alternate", 780, 360, workspace)
}
