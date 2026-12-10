// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
)

func main() {
	// #region editors
	bins := make([]float64, 0, 3*64)
	for i := 0; i < 64; i++ {
		v := 0.15 + 0.75*float64((i*7)%23)/23
		bins = append(bins, v*0.4, v*0.7, v)
	}

	left := ui.Column(ui.StackOpts{},
		ui.Panel("Color Ramp", ui.PanelOpts{},
			ui.ColorRamp(nil, ui.ColorRampOpts{})),
		ui.Panel("Curve Mapping", ui.PanelOpts{},
			ui.CurveMapping(nil, ui.CurveMappingOpts{
				Channels: []string{"C", "R", "G", "B"},
				Height:   ui.Ptr(7.0),
			})),
	)
	right := ui.Column(ui.StackOpts{},
		ui.Row(ui.StackOpts{},
			ui.Panel("Normal Ball", ui.PanelOpts{},
				ui.NormalBall("", [3]float64{0, 0, 1}, ui.NormalBallOpts{})),
			ui.Panel("Histogram", ui.PanelOpts{},
				ui.Histogram(bins, ui.HistogramOpts{Channels: 3})),
		),
		ui.Panel("ID Selector", ui.PanelOpts{},
			ui.IDSelector([]string{"Cube", "Sphere", "Suzanne"}, "Cube",
				ui.IDSelectorOpts{Icon: "MESH_DATA"})),
		ui.Panel("Path Field", ui.PanelOpts{},
			ui.PathField("File", "/home/me/scene.blend", ui.PathFieldOpts{})),
	)

	app := ui.NewApp("Editors", [2]int{900, 430}, ui.AppOpts{
		Padding: ui.Ptr(12),
		Spacing: ui.Ptr(8),
	},
		ui.Row(ui.StackOpts{}, left, right),
	)
	// #endregion editors
	example.Run(app, "editors", 900, 430)
}
