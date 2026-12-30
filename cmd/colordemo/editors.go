// SPDX-License-Identifier: GPL-3.0-or-later

// Color editors demo: a ramp, a curve mapping, a normal ball and a
// histogram in a real X11 window, with numeric pixel checks and a PNG
// dump.

package main

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/curve"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/normal"
	"github.com/emad-elsaid/rasm/widgets/ramp"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func lum(p uint32) int {
	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func gauss(x, mu, sigma float64) float32 {
	d := (x - mu) / sigma

	return float32(math.Exp(-0.5 * d * d))
}

func editors(timeout time.Duration, dump string) {
	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)

	ctx.SetAnimations(false)

	rampEditor, curveEditor, normalEditor, hist := addEditors(root)

	if !host.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}

	win, err := host.NewWindow("Rasm color editors demo", ctx, 720, 620)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()

	win.SetCallbacks(rasm.WindowCallbacks{OnClose: func(any, rasm.HostWindow) bool { return true }})
	win.Show()

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	checkEditors(win, rampEditor, curveEditor, normalEditor, hist, dump)

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	if err := win.RunFor(timeout); err != nil {
		log.Print(err)
	}

	fmt.Printf("live frames=%d\n", win.Frames())
}

func addEditors(
	root *column.Column,
) (*ramp.Ramp, *curve.Curve, *normal.Normal, *histogram.Histogram) {
	root.Add(rasm.Init(&text.Text{String: "Color editors: ramp, curve, normal ball, histogram"}))

	line := rasm.Init(&row.Row{})
	rampWidget := rasm.Init(&ramp.Ramp{})

	ramp.Set(rampWidget, []float32{0, 0.4, 1}, []colors.Color{
		{0, 0, 0, 1}, {0.9, 0.35, 0.1, 1}, {1, 1, 1, 1},
	}, 3)
	rampWidget.SetInterpolation(1) // ease

	curveWidget := rasm.Init(&curve.Curve{})

	curve.Set(curveWidget, 0, [][2]float32{{0.02, 0.05}, {0.35, 0.15}, {0.65, 0.85}, {0.98, 0.95}}, 4)

	line.Add(rampWidget)
	line.Add(curveWidget)
	root.Add(line)

	row2 := rasm.Init(&row.Row{})
	normalWidget := rasm.Init(&normal.Normal{Direction: [3]float64{}})

	hist := rasm.Init(&histogram.Histogram{})

	const nb = 48

	bins := make([]float32, nb*3)
	for i := range nb {
		x := float64(i) / (nb - 1)

		bins[i*3+0] = gauss(x, 0.25, 0.12)
		bins[i*3+1] = gauss(x, 0.50, 0.10)
		bins[i*3+2] = gauss(x, 0.75, 0.14)
	}

	histogram.Set(hist, bins, nb, 3)
	row2.Add(normalWidget)
	row2.Add(hist)
	row2.SetItem(hist, flex.Portion(2))
	root.Add(row2)

	return rampWidget, curveWidget, normalWidget, hist
}

func checkEditors(
	win rasm.HostWindow,
	stops *ramp.Ramp,
	graph *curve.Curve,
	ball *normal.Normal,
	hist *histogram.Histogram,
	dump string,
) {
	W, H := win.Size()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		demoutil.Handle(win), W, H, win.Renderer().Scale(), win.Renderer().Unit())

	r := win.Raster()
	theme := win.Renderer().ThemeSnapshot()
	regionBg := colors.PackARGB(theme.RegionBg)

	demoutil.Check("ramp, curve, normal and histogram all measured",
		stops.W > 0 && stops.H > 0 && graph.W > 0 && graph.H > 0 &&
			ball.W > 0 && ball.H > 0 && hist.W > 0 && hist.H > 0)
	demoutil.Check("editors are inside the window",
		stops.X >= 0 && stops.Y >= 0 && stops.X+stops.W <= W && stops.Y+stops.H <= H &&
			graph.X >= 0 && graph.Y >= 0 && graph.X+graph.W <= W && graph.Y+graph.H <= H &&
			ball.X >= 0 && ball.Y >= 0 && ball.X+ball.W <= W && ball.Y+ball.H <= H &&
			hist.X >= 0 && hist.Y >= 0 && hist.X+hist.W <= W && hist.Y+hist.H <= H)

	// ramp: dark at the left stop, light at the right, ink below
	rl := lum(demoutil.Px(r, stops.X+2, stops.Y+2))
	rr := lum(demoutil.Px(r, stops.X+stops.W-3, stops.Y+2))
	demoutil.Check("ramp band runs dark to light", rr > rl+300)
	demoutil.Check("ramp draws its stop markers",
		demoutil.Ink(r, stops.X, stops.Y+stops.H/2, stops.X+stops.W, stops.Y+stops.H, regionBg) > 100)

	// curve: backdrop above the graph, filled below it
	cu := demoutil.Px(r, graph.X+4, graph.Y+4)
	cl := demoutil.Px(r, graph.X+graph.W-6, graph.Y+graph.H-6)
	demoutil.Check("curve draws backdrop and fill", cu != cl)
	demoutil.Check("curve draws grid, curve and points",
		demoutil.Ink(r, graph.X, graph.Y, graph.X+graph.W, graph.Y+graph.H, cu) > 500)

	// normal ball: light center, dark rim
	ncx, ncy := ball.X+ball.W/2, ball.Y+ball.H/2
	ncl := lum(demoutil.Px(r, ncx, ncy))
	nrl := lum(demoutil.Px(r, ncx, ball.Y+2))
	demoutil.Check("normal ball is lit in the center and dark at the rim", ncl > nrl+200)

	// histogram: the middle channel peaks near the top
	hp := demoutil.Px(r, hist.X+hist.W/2, hist.Y+3)
	hbg := demoutil.Px(r, hist.X+2, hist.Y+2)
	demoutil.Check("histogram peak is bright over its backdrop", lum(hp) > lum(hbg)+40)
	demoutil.Check("histogram draws all three channels",
		demoutil.Ink(r, hist.X, hist.Y, hist.X+hist.W, hist.Y+hist.H, regionBg) > 2000)

	checkEditorValues(stops, graph)

	if dump != "" {
		demoutil.DumpPNG(win, dump)
	}

	exerciseEditors(stops, graph, ball, ncy)
	fmt.Printf("  ramp=%d,%d,%d,%d curve=%d,%d,%d,%d normal=%d,%d,%d,%d hist=%d,%d,%d,%d\n",
		stops.X, stops.Y, stops.W, stops.H, graph.X, graph.Y, graph.W, graph.H,
		ball.X, ball.Y, ball.W, ball.H, hist.X, hist.Y, hist.W, hist.H)
	fmt.Printf("  ramp lum left=%d right=%d normal center=%d rim=%d hist peak=%d bg=%d\n",
		rl, rr, ncl, nrl, lum(hp), lum(hbg))
}

func checkEditorValues(rampWidget *ramp.Ramp, curveWidget *curve.Curve) {
	c := ramp.Evaluate(rampWidget, 0.5)
	demoutil.Check("ramp evaluates between its stops", c[0] > 0.2 && c[0] < 1)
	demoutil.Check("ramp stop count round-trips", rampWidget.Count() == 3)
	demoutil.Check("curve evaluates its S-curve",
		curve.Evaluate(curveWidget, 0, 0.5) > 0.4 && curve.Evaluate(curveWidget, 0, 0.5) < 0.6)
	demoutil.Check("curve point count round-trips", curve.Count(curveWidget, 0) == 4)
}

func exerciseEditors(rampWidget *ramp.Ramp, curveWidget *curve.Curve, normalWidget *normal.Normal, ncy int) {
	// interaction: add a ramp stop, add a curve point, aim the ball
	before := rampWidget.Count()
	rampWidget.Press(&input.Event{X: rampWidget.X + rampWidget.W/2, Mods: input.Ctrl})
	demoutil.Check("Ctrl+click adds a ramp stop", rampWidget.Count() == before+1)
	rampWidget.Release(&input.Event{})

	beforePts := curve.Count(curveWidget, 0)
	curveWidget.Press(&input.Event{
		X: curveWidget.X + curveWidget.W/2, Y: curveWidget.Y + curveWidget.H/2, Mods: input.Ctrl,
	})
	demoutil.Check("Ctrl+click adds a curve point", curve.Count(curveWidget, 0) == beforePts+1)
	curveWidget.Release(&input.Event{})

	normalWidget.Press(&input.Event{X: normalWidget.X + normalWidget.W, Y: ncy})
	demoutil.Check("normal ball maps the rim to +X",
		math.Abs(normalWidget.Direction[0]-1) < 1e-4 &&
			math.Abs(normalWidget.Direction[2]) < 1e-4)
}
