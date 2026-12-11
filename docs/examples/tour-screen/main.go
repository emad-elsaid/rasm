// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region tour-screen
	viewport := ui.Area("3D Viewport",
		ui.Column(ui.StackOpts{},
			ui.Label("Viewport body", ui.LabelOpts{}),
		),
		ui.AreaOpts{Header: []*kit.Node{
			ui.Label("View", ui.LabelOpts{}),
			ui.Label("Object Mode", ui.LabelOpts{}),
		}},
	)
	outliner := ui.Area("Outliner",
		ui.Column(ui.StackOpts{},
			ui.Label("Scene", ui.LabelOpts{}),
			ui.Label("Camera", ui.LabelOpts{}),
			ui.Label("Light", ui.LabelOpts{}),
		),
		ui.AreaOpts{Header: []*kit.Node{
			ui.Label("Outliner", ui.LabelOpts{}),
		}},
	)
	screen := ui.Screen(ui.ScreenOpts{
		Opts:   ui.Opts{Fill: true},
		Axis:   screen.AxisV,
		Factor: 0.6,
	}, viewport, outliner)
	// #endregion tour-screen
	example.Show("tour-screen", 800, 400, screen)
}
