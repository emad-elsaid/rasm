package main

import (
	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

func section(title string, body *kit.Node) *kit.Node {
	return ui.Panel(title, ui.PanelOpts{}, body)
}

func main() {
	// #region editors
	bins := make([]float64, 0, 3*64)
	for i := 0; i < 64; i++ {
		v := 0.15 + 0.75*float64((i*7)%23)/23
		bins = append(bins, v*0.4, v*0.7, v)
	}

	left := ui.Column(ui.StackOpts{},
		section("Color Ramp", ui.ColorRamp(nil, ui.ColorRampOpts{})),
		section("Curve Mapping", ui.CurveMapping(nil, ui.CurveMappingOpts{
			Channels: []string{"C", "R", "G", "B"},
			Height:   ui.Ptr(7.0),
		})),
	)
	right := ui.Column(ui.StackOpts{},
		ui.Row(ui.StackOpts{},
			section("Normal Ball", ui.NormalBall("", [3]float64{0, 0, 1}, ui.NormalBallOpts{})),
			section("Histogram", ui.Histogram(bins, ui.HistogramOpts{Channels: 3})),
		),
		section("ID Selector", ui.IDSelector([]string{"Cube", "Sphere", "Suzanne"}, "Cube",
			ui.IDSelectorOpts{Icon: "MESH_DATA"})),
		section("Path Field", ui.PathField("File", "/home/me/scene.blend", ui.PathFieldOpts{})),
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
