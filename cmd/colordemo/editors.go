// Color editors demo: a ramp, a curve mapping, a normal ball and a
// histogram in a real X11 window, with numeric pixel checks and a PNG
// dump.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/column"
	curvew "github.com/emad-elsaid/rasm/widgets/curve"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/label"
	normalw "github.com/emad-elsaid/rasm/widgets/normal"
	rampw "github.com/emad-elsaid/rasm/widgets/ramp"
	roww "github.com/emad-elsaid/rasm/widgets/row"
)

func lum(p uint32) int {
	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func gauss(x, mu, sigma float64) float32 {
	d := (x - mu) / sigma

	return float32(math.Exp(-0.5 * d * d))
}

func editors(timeout time.Duration, dump string) {
	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)

	ctx.SetAnimations(false)

	ramp, curve, normal, hist := addEditors(root)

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

	checkEditors(win, ramp, curve, normal, hist, dump)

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
) (*rampw.Ramp, *curvew.Curve, *normalw.Normal, *histogram.Histogram) {
	root.Add(label.New("Color editors: ramp, curve, normal ball, histogram", label.Opt{}))

	row := roww.New(roww.Opt{})
	ramp := rampw.New()

	ramp.Weight = 2
	rampw.Set(ramp, []float32{0, 0.4, 1}, [][4]float32{
		{0, 0, 0, 1}, {0.9, 0.35, 0.1, 1}, {1, 1, 1, 1},
	}, 3)
	rampw.SetInterpolation(ramp, 1) // ease

	curve := curvew.New()

	curve.Weight = 2
	curvew.Set(curve, 0, [][2]float32{{0.02, 0.05}, {0.35, 0.15}, {0.65, 0.85}, {0.98, 0.95}}, 4)

	row.Add(ramp)
	row.Add(curve)
	root.Add(row)

	row2 := roww.New(roww.Opt{})
	normal := normalw.New("", [3]float64{}, normalw.Opt{})

	normal.Weight = 1

	hist := histogram.New(nil, histogram.Opt{})

	hist.Weight = 2

	const nb = 48

	bins := make([]float32, nb*3)
	for i := range nb {
		x := float64(i) / (nb - 1)

		bins[i*3+0] = gauss(x, 0.25, 0.12)
		bins[i*3+1] = gauss(x, 0.50, 0.10)
		bins[i*3+2] = gauss(x, 0.75, 0.14)
	}

	histogram.Set(hist, bins, nb, 3)
	row2.Add(normal)
	row2.Add(hist)
	root.Add(row2)

	return ramp, curve, normal, hist
}

func checkEditors(
	win rasm.HostWindow,
	ramp *rampw.Ramp,
	curve *curvew.Curve,
	normal *normalw.Normal,
	hist *histogram.Histogram,
	dump string,
) {
	W, H := win.GetSize()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		win.Handle(), W, H, win.Renderer().Scale(), win.Renderer().Unit())

	r := win.Raster()
	theme := win.Renderer().ThemeSnapshot()
	regionBg := demoutil.ARGB(theme.RegionBg)

	demoutil.Check("ramp, curve, normal and histogram all measured",
		ramp.W > 0 && ramp.H > 0 && curve.W > 0 && curve.H > 0 &&
			normal.W > 0 && normal.H > 0 && hist.W > 0 && hist.H > 0)
	demoutil.Check("editors are inside the window",
		ramp.X >= 0 && ramp.Y >= 0 && ramp.X+ramp.W <= W && ramp.Y+ramp.H <= H &&
			curve.X >= 0 && curve.Y >= 0 && curve.X+curve.W <= W && curve.Y+curve.H <= H &&
			normal.X >= 0 && normal.Y >= 0 && normal.X+normal.W <= W && normal.Y+normal.H <= H &&
			hist.X >= 0 && hist.Y >= 0 && hist.X+hist.W <= W && hist.Y+hist.H <= H)

	// ramp: dark at the left stop, light at the right, ink below
	rl := lum(demoutil.Px(r, ramp.X+2, ramp.Y+2))
	rr := lum(demoutil.Px(r, ramp.X+ramp.W-3, ramp.Y+2))
	demoutil.Check("ramp band runs dark to light", rr > rl+300)
	demoutil.Check("ramp draws its stop markers",
		demoutil.Ink(r, ramp.X, ramp.Y+ramp.H/2, ramp.X+ramp.W, ramp.Y+ramp.H, regionBg) > 100)

	// curve: backdrop above the curve, filled below it
	cu := demoutil.Px(r, curve.X+4, curve.Y+4)
	cl := demoutil.Px(r, curve.X+curve.W-6, curve.Y+curve.H-6)
	demoutil.Check("curve draws backdrop and fill", cu != cl)
	demoutil.Check("curve draws grid, curve and points",
		demoutil.Ink(r, curve.X, curve.Y, curve.X+curve.W, curve.Y+curve.H, cu) > 500)

	// normal ball: light center, dark rim
	ncx, ncy := normal.X+normal.W/2, normal.Y+normal.H/2
	ncl := lum(demoutil.Px(r, ncx, ncy))
	nrl := lum(demoutil.Px(r, ncx, normal.Y+2))
	demoutil.Check("normal ball is lit in the center and dark at the rim", ncl > nrl+200)

	// histogram: the middle channel peaks near the top
	hp := demoutil.Px(r, hist.X+hist.W/2, hist.Y+3)
	hbg := demoutil.Px(r, hist.X+2, hist.Y+2)
	demoutil.Check("histogram peak is bright over its backdrop", lum(hp) > lum(hbg)+40)
	demoutil.Check("histogram draws all three channels",
		demoutil.Ink(r, hist.X, hist.Y, hist.X+hist.W, hist.Y+hist.H, regionBg) > 2000)

	checkEditorValues(ramp, curve)

	if dump != "" {
		demoutil.DumpPNG(win, dump)
	}

	exerciseEditors(ramp, curve, normal, ncy)
	fmt.Printf("  ramp=%d,%d,%d,%d curve=%d,%d,%d,%d normal=%d,%d,%d,%d hist=%d,%d,%d,%d\n",
		ramp.X, ramp.Y, ramp.W, ramp.H, curve.X, curve.Y, curve.W, curve.H,
		normal.X, normal.Y, normal.W, normal.H, hist.X, hist.Y, hist.W, hist.H)
	fmt.Printf("  ramp lum left=%d right=%d normal center=%d rim=%d hist peak=%d bg=%d\n",
		rl, rr, ncl, nrl, lum(hp), lum(hbg))
}

func checkEditorValues(ramp *rampw.Ramp, curve *curvew.Curve) {
	c := rampw.Evaluate(ramp, 0.5)
	demoutil.Check("ramp evaluates between its stops", c[0] > 0.2 && c[0] < 1)
	demoutil.Check("ramp stop count round-trips", rampw.Count(ramp) == 3)
	demoutil.Check("curve evaluates its S-curve",
		curvew.Evaluate(curve, 0, 0.5) > 0.4 && curvew.Evaluate(curve, 0, 0.5) < 0.6)
	demoutil.Check("curve point count round-trips", curvew.Count(curve, 0) == 4)
}

func exerciseEditors(ramp *rampw.Ramp, curve *curvew.Curve, normal *normalw.Normal, ncy int) {
	// interaction: add a ramp stop, add a curve point, aim the ball
	before := rampw.Count(ramp)
	ramp.Widget.(rasm.Presser).Press(&rasm.InputEvent{X: ramp.X + ramp.W/2, Mods: rasm.Ctrl})
	demoutil.Check("Ctrl+click adds a ramp stop", rampw.Count(ramp) == before+1)
	ramp.Widget.(rasm.Releaser).Release(&rasm.InputEvent{})

	beforePts := curvew.Count(curve, 0)
	curve.Widget.(rasm.Presser).Press(&rasm.InputEvent{
		X: curve.X + curve.W/2, Y: curve.Y + curve.H/2, Mods: rasm.Ctrl,
	})
	demoutil.Check("Ctrl+click adds a curve point", curvew.Count(curve, 0) == beforePts+1)
	curve.Widget.(rasm.Releaser).Release(&rasm.InputEvent{})

	normal.Widget.(rasm.Presser).Press(&rasm.InputEvent{X: normal.X + normal.W, Y: ncy})
	demoutil.Check("normal ball maps the rim to +X",
		math.Abs(float64(normal.Color[0])-1) < 1e-4 &&
			math.Abs(float64(normal.Color[2])) < 1e-4)
}
