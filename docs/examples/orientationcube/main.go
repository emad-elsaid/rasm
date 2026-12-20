// SPDX-License-Identifier: GPL-3.0-or-later

// Command orientationcube demonstrates camera orbit and face selection.
package main

import (
	"math"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit/widgets/gizmo"
	"github.com/emad-elsaid/bui-go/kit/widgets/orientationcube"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region orientationcube
	cube := orientationcube.New(orientationcube.View{Yaw: .7, Pitch: .55}, orientationcube.Opt{})
	// #endregion orientationcube
	example.Show("orientationcube", 320, 220, cube)
}

func alternate() {
	// #region orientationcube-alternate
	view := orientationcube.View{Yaw: math.Pi / 4, Pitch: math.Pi / 6}
	g := gizmo.New(gizmo.Transform{}, gizmo.Opt{Axes: view.Axes()})
	cube := orientationcube.New(view, orientationcube.Opt{
		Snap:     math.Pi / 12,
		OnChange: func(v orientationcube.View) { g.SetAxes(v.Axes()) },
	})
	controls := row.New(row.Opt{}, g, cube)
	// #endregion orientationcube-alternate
	example.Show("orientationcube", 480, 280, controls)
}
