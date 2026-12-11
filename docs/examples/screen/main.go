// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region screen
	left := ui.Area("3D Viewport",
		ui.Column(ui.StackOpts{},
			ui.Label("Viewport body", ui.LabelOpts{}),
		),
		ui.AreaOpts{Header: []*kit.Node{
			ui.Label("View", ui.LabelOpts{}),
			ui.Separator(ui.SeparatorOpts{}),
			ui.Label("Object Mode", ui.LabelOpts{}),
		}},
	)

	sidebar := ui.Column(ui.StackOpts{},
		ui.Label("Object", ui.LabelOpts{Bold: true}),
		ui.Separator(ui.SeparatorOpts{Line: true}),
		ui.Label("Cube", ui.LabelOpts{}),
	)
	right := ui.Area("Outliner",
		ui.Column(ui.StackOpts{},
			ui.Label("Scene", ui.LabelOpts{}),
			ui.Label("Camera", ui.LabelOpts{}),
			ui.Label("Light", ui.LabelOpts{}),
		),
		ui.AreaOpts{Header: []*kit.Node{
			ui.Label("Outliner", ui.LabelOpts{}),
		}},
		ui.RegionSpec{
			Node: sidebar,
			RegionOpts: ui.RegionOpts{
				Region: "sidebar",
				Side:   "right",
				Size:   ui.Ptr(150),
			},
		},
	)

	screen := ui.Screen(ui.ScreenOpts{
		Opts:   ui.Opts{Fill: true},
		Axis:   screen.AxisV,
		Factor: 0.62,
	}, left, right)

	app := ui.NewApp("Screen", [2]int{820, 420}, ui.AppOpts{
		Padding: ui.Ptr(10),
		Spacing: ui.Ptr(6),
	}, screen)
	// #endregion screen
	example.Run(app)
}
