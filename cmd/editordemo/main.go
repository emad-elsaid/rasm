// Editor demo: the color ramp, curve mapping, normal ball,
// histogram, ID selector and path field rendered headlessly.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"image/png"
	"os"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/colorramp"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/curvemapping"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/idselector"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/normal"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
	"github.com/emad-elsaid/rasm/widgets/row"
)

func section(title string, child rasm.Widget) *column.Column {
	return column.New(column.Opt{Spacing: new(4)},
		label.New(title, label.Opt{}), child)
}

func histogramBins() []float64 {
	bins := make([]float64, 0, 3*64)

	for i := range 64 {
		v := 0.15 + 0.75*float64((i*7)%23)/23

		bins = append(bins, v*0.4, v*0.7, v)
	}

	return bins
}

func main() {
	const W, H = 900, 820

	rasm.SetAnimations(false)

	root := column.New(column.Opt{Padding: 8, Spacing: new(8)},
		section("Color Ramp", colorramp.New(nil, colorramp.Opt{
			OnChange: func(stops []colorramp.ColorStop) { fmt.Println("ramp stops", len(stops)) },
		})),
		section("Curve Mapping", curvemapping.New(nil, curvemapping.Opt{
			Channels: []string{"C", "R", "G", "B"},
			OnChange: func(channel string, points []curvemapping.CurvePoint) {
				fmt.Println("curve", channel, len(points))
			},
		})),
		row.New(row.Opt{Spacing: new(12)},
			section("Normal Ball", normal.New("", [3]float64{0, 0, 1}, normal.Opt{})),
			section("Histogram", histogram.New(histogramBins(), histogram.Opt{Channels: 3})),
		),
		section("ID Selector", idselector.New([]string{"Cube", "Sphere", "Suzanne"}, "Cube",
			idselector.Opt{OnChange: func(name string) { fmt.Println("id", name) }})),
		section("Path Field", pathfield.New("File", "/home/emad/scene.blend", pathfield.Opt{})),
	)

	ctx := rasm.NewContext(root)
	menu.Bind(ctx)

	r := gpu.NewRaster(W, H)

	regions, err := ctx.Render(r, W, H, true)
	if err != nil {
		panic(err)
	}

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
