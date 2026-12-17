// SPDX-License-Identifier: GPL-3.0-or-later

// Command tour-screen divides a screen into a viewport and an outliner.
package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/ui"
	uiscreen "github.com/emad-elsaid/bui-go/ui/screen"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func main() {
	// #region tour-screen
	viewport := uiscreen.Area("3D Viewport",
		ui.Column(uiwidgets.Label("Viewport body", uiwidgets.LabelOpts{})),
		uiscreen.AreaOpts{Header: []*kit.Node{
			uiwidgets.Label("View", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Object Mode", uiwidgets.LabelOpts{}),
		}},
	)
	outliner := uiscreen.Area("Outliner",
		ui.Column(uiwidgets.Label("Scene", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Camera", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Light", uiwidgets.LabelOpts{}),
		),
		uiscreen.AreaOpts{Header: []*kit.Node{
			uiwidgets.Label("Outliner", uiwidgets.LabelOpts{}),
		}},
	)
	screen := uiscreen.Screen(uiscreen.ScreenOpts{
		Fill:   true,
		Axis:   screen.AxisV,
		Factor: 0.6,
	}, viewport, outliner)
	// #endregion tour-screen
	example.Show("tour-screen", 800, 400, screen)
}
