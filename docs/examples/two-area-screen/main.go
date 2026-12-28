// SPDX-License-Identifier: GPL-3.0-or-later

// Command two-area-screen splits a timeline and properties into two areas.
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

	// #region two-area-screen
	first := rasm.Init(&area.Area{
		EditorName: "Timeline",
		Body:       rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Frames 1–120"})}}),
	})
	second := rasm.Init(&area.Area{
		EditorName: "Properties",
		Body:       rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Transform"})}}),
	})
	workspace := rasm.Init(&screen.Screen{Axis: screen.AxisH, Factor: 0.7, Areas: []*area.Area{first, second}})
	// #endregion two-area-screen
	example.ShowFilled("Two-area screen", 700, 420, workspace)
}

func alternate() {
	// #region two-area-screen-alternate
	first := rasm.Init(&area.Area{
		EditorName: "Timeline",
		Body:       rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Frames 1–120"})}}),
	})
	second := rasm.Init(&area.Area{
		EditorName: "Properties",
		Body:       rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Transform"})}}),
	})
	workspace := rasm.Init(&screen.Screen{Axis: screen.AxisV, Factor: 0.4, Areas: []*area.Area{first, second}})
	// #endregion two-area-screen-alternate
	example.ShowFilled("Two-area screen alternate", 700, 420, workspace)
}
