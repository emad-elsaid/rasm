// SPDX-License-Identifier: GPL-3.0-or-later

// Command gizmo demonstrates planar and projected transform handles.
package main

import (
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/gizmo"
	"github.com/emad-elsaid/rasm/widgets/orientationcube"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region gizmo
	g := rasm.Init(&gizmo.Gizmo{Value: gizmo.Transform{}, Mode: gizmo.Bounds, Size: [3]float64{152, 96}, Snap: 8})
	reset := rasm.Init(&button.Button{
		Caption: text.Text{Text: "Reset bounds"},
		OnClick: func() {
			g.SetTransform(gizmo.Transform{})
		},
	})
	// #endregion gizmo
	example.Show("gizmo", 440, 320, g, reset)
}

func alternate() {
	// #region gizmo-alternate
	view := orientationcube.View{Yaw: .75, Pitch: .45}
	g := rasm.Init(&gizmo.Gizmo{Value: gizmo.Transform{}, Axes: view.Axes(), Snap: 5})
	tools := rasm.Init(&row.Row{
		Content: []rasm.Widget{
			rasm.Init(
				&button.Button{Caption: text.Text{Text: "Move"}, OnClick: func() { g.SetMode(gizmo.Translate, 5) }},
			),
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Rotate"},
				OnClick: func() { g.SetMode(gizmo.Rotate, math.Pi/12) },
			}),
			rasm.Init(
				&button.Button{Caption: text.Text{Text: "Scale"}, OnClick: func() { g.SetMode(gizmo.Scale, .1) }},
			),
			rasm.Init(&button.Button{Caption: text.Text{Text: "Box"}, OnClick: func() { g.SetMode(gizmo.Bounds, 5) }}),
		},
	})
	// #endregion gizmo-alternate
	example.Show("gizmo", 440, 320, g, tools)
}
