// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/ui"
	uieditors "github.com/emad-elsaid/bui-go/ui/editors"
	uitemplates "github.com/emad-elsaid/bui-go/ui/templates"
)

func main() {
	// #region editors
	bins := make([]float64, 0, 3*64)
	for i := 0; i < 64; i++ {
		v := 0.15 + 0.75*float64((i*7)%23)/23
		bins = append(bins, v*0.4, v*0.7, v)
	}

	left := ui.Column(ui.Panel("Color Ramp", uieditors.ColorRamp(nil, uieditors.ColorRampOpts{})),
		ui.Panel("Curve Mapping", uieditors.CurveMapping(nil, uieditors.CurveMappingOpts{
			Channels: []string{"C", "R", "G", "B"},
			Height:   new(7.0),
		})),
	)
	right := ui.Column(ui.Row(ui.Panel("Normal Ball", uieditors.NormalBall("", [3]float64{0, 0, 1}, uieditors.NormalBallOpts{})),
		ui.Panel("Histogram", uieditors.Histogram(bins, uieditors.HistogramOpts{Channels: 3})),
	),
		ui.Panel("ID Selector", uitemplates.IDSelector([]string{"Cube", "Sphere", "Suzanne"}, "Cube",
			uitemplates.IDSelectorOpts{Icon: "MESH_DATA"})),
		ui.Panel("Path Field", uitemplates.PathField("File", "/home/me/scene.blend", uitemplates.PathFieldOpts{})),
	)

	app := ui.NewWith("Editors", [2]int{900, 430}, ui.AppOpts{
		Padding: new(12),
		Spacing: new(8),
	},
		ui.Row(left, right),
	)
	// #endregion editors
	example.Run(app)
}
