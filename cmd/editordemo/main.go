// Editor demo: the facade's color ramp, curve mapping, normal ball,
// histogram, ID selector and path field rendered headlessly.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"image/png"
	"os"

	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/ui"
)

func section(title string, child *kit.Node) *kit.Node {
	return ui.Column(ui.StackOpts{Spacing: ui.Ptr(4)},
		ui.Label(title, ui.LabelOpts{}), child)
}

func main() {
	const W, H = 900, 820
	kit.SetAnimations(false)

	bins := make([]float64, 0, 3*64)
	for i := 0; i < 64; i++ {
		v := 0.15 + 0.75*float64((i*7)%23)/23
		bins = append(bins, v*0.4, v*0.7, v)
	}

	root := ui.Column(ui.StackOpts{Padding: 8, Spacing: ui.Ptr(8)},
		section("Color Ramp", ui.ColorRamp(nil, ui.ColorRampOpts{
			OnChange: func(stops []ui.ColorStop) { fmt.Println("ramp stops", len(stops)) },
		})),
		section("Curve Mapping", ui.CurveMapping(nil, ui.CurveMappingOpts{
			Channels: []string{"C", "R", "G", "B"},
			OnChange: func(channel string, points []ui.CurvePoint) {
				fmt.Println("curve", channel, len(points))
			},
		})),
		ui.Row(ui.StackOpts{Spacing: ui.Ptr(12)},
			section("Normal Ball", ui.NormalBall("", [3]float64{0, 0, 1}, ui.NormalBallOpts{})),
			section("Histogram", ui.Histogram(bins, ui.HistogramOpts{Channels: 3})),
		),
		section("ID Selector", ui.IDSelector([]string{"Cube", "Sphere", "Suzanne"}, "Cube",
			ui.IDSelectorOpts{OnChange: func(name string) { fmt.Println("id", name) }})),
		section("Path Field", ui.PathField("File", "/home/emad/scene.blend", ui.PathFieldOpts{})),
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
