// SPDX-License-Identifier: GPL-3.0-or-later

// Command screen places a viewport and an outliner in separate areas.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uiscreen "github.com/emad-elsaid/bui-go/ui/screen"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	if example.Alternate() {
		alternate()

		return
	}
	// #region screen
	left := uiscreen.Area(
		"Viewport",
		ui.Column(uiwidgets.Label("3D view", uiwidgets.LabelOpts{})),
		uiscreen.AreaOpts{},
	)
	right := uiscreen.Area(
		"Outliner",
		ui.Column(uiwidgets.Label("Scene tree", uiwidgets.LabelOpts{})),
		uiscreen.AreaOpts{},
	)
	workspace := uiscreen.Screen(
		uiscreen.ScreenOpts{
			Axis:   uiscreen.AxisV,
			Factor: 0.65,
		},
		left,
		right,
	)
	// #endregion screen
	example.Show("Screen", 780, 360, workspace)
}

func alternate() {
	// #region screen-alternate
	left := uiscreen.Area(
		"Viewport",
		ui.Column(uiwidgets.Label("3D view", uiwidgets.LabelOpts{})),
		uiscreen.AreaOpts{},
	)
	right := uiscreen.Area(
		"Outliner",
		ui.Column(uiwidgets.Label("Scene tree", uiwidgets.LabelOpts{})),
		uiscreen.AreaOpts{},
	)
	workspace := uiscreen.Screen(
		uiscreen.ScreenOpts{
			Axis:   uiscreen.AxisH,
			Factor: 0.35,
		},
		left,
		right,
	)
	// #endregion screen-alternate
	example.Show("Screen alternate", 780, 360, workspace)
}
