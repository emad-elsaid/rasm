// SPDX-License-Identifier: GPL-3.0-or-later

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
	// #region screen
	left := uiscreen.Area("3D Viewport",
		ui.Column(uiwidgets.Label("Viewport body", uiwidgets.LabelOpts{})),
		uiscreen.AreaOpts{Header: []*kit.Node{
			uiwidgets.Label("View", uiwidgets.LabelOpts{}),
			uiwidgets.Separator(uiwidgets.SeparatorOpts{}),
			uiwidgets.Label("Object Mode", uiwidgets.LabelOpts{}),
		}},
	)

	sidebar := ui.Column(uiwidgets.Label("Object", uiwidgets.LabelOpts{Bold: true}),
		uiwidgets.Separator(uiwidgets.SeparatorOpts{Line: true}),
		uiwidgets.Label("Cube", uiwidgets.LabelOpts{}),
	)
	right := uiscreen.Area("Outliner",
		ui.Column(uiwidgets.Label("Scene", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Camera", uiwidgets.LabelOpts{}),
			uiwidgets.Label("Light", uiwidgets.LabelOpts{}),
		),
		uiscreen.AreaOpts{Header: []*kit.Node{
			uiwidgets.Label("Outliner", uiwidgets.LabelOpts{}),
		}},
		uiscreen.RegionSpec{
			Node: sidebar,
			RegionOpts: uiscreen.RegionOpts{
				Region: "sidebar",
				Side:   "right",
				Size:   new(150),
			},
		},
	)

	screen := uiscreen.Screen(uiscreen.ScreenOpts{
		Opts:   ui.Opts{Fill: true},
		Axis:   screen.AxisV,
		Factor: 0.62,
	}, left, right)

	app := ui.NewWith("Screen", [2]int{820, 420}, ui.AppOpts{
		Padding: new(10),
		Spacing: new(6),
	}, screen)
	// #endregion screen
	example.Run(app)
}
