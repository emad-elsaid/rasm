// SPDX-License-Identifier: GPL-3.0-or-later

// Command editordemo renders color editors, an ID selector and a path field headlessly.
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
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/idselector"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/normal"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

func section(title string, child rasm.Widget) *column.Column {
	return rasm.Init(&column.Column{Spacing: 4, Content: []rasm.Widget{rasm.Init(&text.Text{String: title}), child}})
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

	root := rasm.Init(&column.Column{
		Padding: 8,
		Spacing: 8,
		Content: []rasm.Widget{
			section(
				"Color Ramp",
				rasm.Init(
					&colorramp.ColorRamp{
						OnChange: func(stops []colorramp.ColorStop) { fmt.Println("ramp stops", len(stops)) },
					},
				),
			),
			section("Curve Mapping", rasm.Init(&curvemapping.CurveMapping{
				Channels: []string{"C", "R", "G", "B"},
				OnChange: func(channel string, points []curvemapping.CurvePoint) {
					fmt.Println("curve", channel, len(points))
				},
			})),
			rasm.Init(&row.Row{
				Spacing: 12,
				Content: []rasm.Widget{
					section("Normal Ball", rasm.Init(&normal.Normal{Direction: [3]float64{0, 0, 1}})),
					section("Histogram", rasm.Init(&histogram.Histogram{Bins: histogramBins(), Channels: 3})),
				},
			}),
			section("ID Selector", rasm.Init(&idselector.IDSelector{
				Browse:   dropdown.Dropdown{Items: []string{"Cube", "Sphere", "Suzanne"}},
				Name:     textfield.TextField{Text: "Cube"},
				OnChange: func(name string) { fmt.Println("id", name) },
			})),
			section("Path Field", rasm.Init(&pathfield.PathField{
				Editor:   textfield.TextField{Label: "File", Text: "/home/emad/scene.blend"},
				OnBrowse: filebrowser.Browse,
			})),
		},
	})

	ctx := rasm.NewContext(root)
	ctx.SetAnimations(false)
	menu.Bind(ctx)
	writeDemo(ctx, W, H)
}

func writeDemo(ctx *rasm.Context, width, height int) {
	r := gpu.NewRaster(width, height)

	regions, err := ctx.Render(r, width, height, true)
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
