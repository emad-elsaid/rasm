// SPDX-License-Identifier: GPL-3.0-or-later

// Command orientationcube demonstrates camera orbit and face selection.
package main

import (
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/gizmo"
	"github.com/emad-elsaid/rasm/widgets/orientationcube"
	"github.com/emad-elsaid/rasm/widgets/row"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}

	// #region orientationcube
	cube := rasm.Init(&orientationcube.OrientationCube{Orientation: orientationcube.View{Yaw: .7, Pitch: .55}})
	// #endregion orientationcube
	example.Show("orientationcube", 320, 220, cube)
}

func alternate() {
	// #region orientationcube-alternate
	view := orientationcube.View{Yaw: math.Pi / 4, Pitch: math.Pi / 6}
	g := rasm.Init(&gizmo.Gizmo{Value: gizmo.Transform{}, Axes: view.Axes()})
	cube := rasm.Init(&orientationcube.OrientationCube{
		Orientation: view,
		Snap:        math.Pi / 12,
		OnChange:    func(v orientationcube.View) { g.SetAxes(v.Axes()) },
	})
	controls := rasm.Init(&row.Row{Content: []rasm.Widget{g, cube}})
	// #endregion orientationcube-alternate
	example.Show("orientationcube", 480, 280, controls)
}
