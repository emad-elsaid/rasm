// Editor demo: the color ramp, curve mapping, normal ball,
// histogram, ID selector and path field rendered headlessly.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"image/png"
	"os"

	"github.com/emad-elsaid/bui-go/kit/templates"
	"github.com/emad-elsaid/bui-go/kit/widgets/coloreditors"
	"github.com/emad-elsaid/bui-go/kit/widgets/menus"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

func section(title string, child kit.Widget) *kit.Column {
	return kit.NewColumnWith(kit.StackOpts{Spacing: new(4)},
		kit.NewLabel(title, kit.LabelOpts{}), child)
}

func main() {
	const W, H = 900, 820
	kit.SetAnimations(false)

	bins := make([]float64, 0, 3*64)

	for i := range 64 {
		v := 0.15 + 0.75*float64((i*7)%23)/23
		bins = append(bins, v*0.4, v*0.7, v)
	}

	root := kit.NewColumnWith(kit.StackOpts{Padding: 8, Spacing: new(8)},
		section("Color Ramp", templates.NewColorRamp(nil, templates.ColorRampOpts{
			OnChange: func(stops []templates.ColorStop) { fmt.Println("ramp stops", len(stops)) },
		})),
		section("Curve Mapping", templates.NewCurveMapping(nil, templates.CurveMappingOpts{
			Channels: []string{"C", "R", "G", "B"},
			OnChange: func(channel string, points []templates.CurvePoint) {
				fmt.Println("curve", channel, len(points))
			},
		})),
		kit.NewRowWith(kit.StackOpts{Spacing: new(12)},
			section("Normal Ball", coloreditors.NewNormalBall("", [3]float64{0, 0, 1}, coloreditors.NormalBallOpts{})),
			section("Histogram", coloreditors.NewHistogramView(bins, coloreditors.HistogramOpts{Channels: 3})),
		),
		section("ID Selector", templates.NewIDSelector([]string{"Cube", "Sphere", "Suzanne"}, "Cube",
			templates.IDSelectorOpts{OnChange: func(name string) { fmt.Println("id", name) }})),
		section("Path Field", templates.NewPathField("File", "/home/emad/scene.blend", templates.PathFieldOpts{})),
	)

	ctx := kit.NewContext(root)
	menus.Bind(ctx)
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
