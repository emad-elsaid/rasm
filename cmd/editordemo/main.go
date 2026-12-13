// Editor demo: the facade's color ramp, curve mapping, normal ball,
// histogram, ID selector and path field rendered headlessly.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"image/png"
	"os"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
	uieditors "github.com/emad-elsaid/bui-go/ui/editors"
	uitemplates "github.com/emad-elsaid/bui-go/ui/templates"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

func section(title string, child *kit.Node) *kit.Node {
	return ui.ColumnWith(ui.StackOpts{Spacing: new(4)},
		uiwidgets.Label(title, uiwidgets.LabelOpts{}), child)
}

func main() {
	const W, H = 900, 820
	kit.SetAnimations(false)

	bins := make([]float64, 0, 3*64)
	for i := 0; i < 64; i++ {
		v := 0.15 + 0.75*float64((i*7)%23)/23
		bins = append(bins, v*0.4, v*0.7, v)
	}

	root := ui.ColumnWith(ui.StackOpts{Padding: 8, Spacing: new(8)},
		section("Color Ramp", uieditors.ColorRamp(nil, uieditors.ColorRampOpts{
			OnChange: func(stops []uieditors.ColorStop) { fmt.Println("ramp stops", len(stops)) },
		})),
		section("Curve Mapping", uieditors.CurveMapping(nil, uieditors.CurveMappingOpts{
			Channels: []string{"C", "R", "G", "B"},
			OnChange: func(channel string, points []uieditors.CurvePoint) {
				fmt.Println("curve", channel, len(points))
			},
		})),
		ui.RowWith(ui.StackOpts{Spacing: new(12)},
			section("Normal Ball", uieditors.NormalBall("", [3]float64{0, 0, 1}, uieditors.NormalBallOpts{})),
			section("Histogram", uieditors.Histogram(bins, uieditors.HistogramOpts{Channels: 3})),
		),
		section("ID Selector", uitemplates.IDSelector([]string{"Cube", "Sphere", "Suzanne"}, "Cube",
			uitemplates.IDSelectorOpts{OnChange: func(name string) { fmt.Println("id", name) }})),
		section("Path Field", uitemplates.PathField("File", "/home/emad/scene.blend", uitemplates.PathFieldOpts{})),
	)

	ctx := kit.NewContext(root)
	ui.Bind(ctx)
	r := gpu.NewRaster(W, H)
	regions := ctx.Render(r, W, H, true)
	if regions == 0 {
		fmt.Fprintln(os.Stderr, "nothing rendered")
		os.Exit(1)
	}
	p := "/tmp/opencode/editors-demo.png"
	f, err := os.Create(p)
	if err != nil {
		panic(err)
	}
	if err := png.Encode(f, r.Image()); err != nil {
		panic(err)
	}
	if err := f.Close(); err != nil {
		panic(err)
	}
	fmt.Println("wrote", p)
}
