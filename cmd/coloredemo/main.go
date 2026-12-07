// Color editors demo: a ramp, a curve mapping, a normal ball and a
// histogram in a real X11 window, with numeric pixel checks and a PNG
// dump.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"math"
	"os"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

func label(text string) *kit.Node {
	n := kit.NewNode("label")
	n.Text = text
	return n
}

func px(r *gpu.Raster, x, y int) uint32 {
	if x < 0 || y < 0 || x >= r.Width() || y >= r.Height() {
		return 0
	}
	return r.Pixels()[y*r.Width()+x]
}

func lum(p uint32) int {
	return int((p>>16)&0xff) + int((p>>8)&0xff) + int(p&0xff)
}

func argb(c [4]uint8) uint32 {
	return uint32(c[3])<<24 | uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
}

func ink(r *gpu.Raster, x0, y0, x1, y1 int, bg uint32) int {
	n := 0
	for y := max(0, y0); y < min(y1, r.Height()); y++ {
		for x := max(0, x0); x < min(x1, r.Width()); x++ {
			if px(r, x, y) != bg {
				n++
			}
		}
	}
	return n
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func check(name string, ok bool) {
	if !ok {
		log.Fatalf("check failed: %s", name)
	}
	fmt.Printf("check %-48s ok\n", name)
}

func dumpPNG(win *kit.Window, path string) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, win.Raster().Image()); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %s (%dx%d)\n", path, win.Raster().Width(), win.Raster().Height())
}

func gauss(x, mu, sigma float64) float32 {
	d := (x - mu) / sigma
	return float32(math.Exp(-0.5 * d * d))
}

func main() {
	timeout := flag.Duration("timeout", 4*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "/tmp/opencode/color-editors.png", "write the rendered raster to this PNG")
	flag.Parse()

	root := kit.NewNode("column")
	ctx := kit.NewContext(root)
	kit.SetAnimations(false)

	root.Add(label("Color editors: ramp, curve, normal ball, histogram"))

	row := kit.NewNode("row")
	ramp := kit.NewNode("ramp")
	ramp.Weight = 2
	kit.RampSet(ramp, []float32{0, 0.4, 1}, [][4]float32{
		{0, 0, 0, 1}, {0.9, 0.35, 0.1, 1}, {1, 1, 1, 1},
	}, 3)
	kit.SetNum(ramp, "interpolation", 1) // ease
	curve := kit.NewNode("curve")
	curve.Weight = 2
	kit.CurveSet(curve, 0, [][2]float32{{0.02, 0.05}, {0.35, 0.15}, {0.65, 0.85}, {0.98, 0.95}}, 4)
	row.Add(ramp)
	row.Add(curve)
	root.Add(row)

	row2 := kit.NewNode("row")
	normal := kit.NewNode("normal")
	normal.Weight = 1
	hist := kit.NewNode("histogram")
	hist.Weight = 2
	const nb = 48
	bins := make([]float32, nb*3)
	for i := 0; i < nb; i++ {
		x := float64(i) / (nb - 1)
		bins[i*3+0] = gauss(x, 0.25, 0.12)
		bins[i*3+1] = gauss(x, 0.50, 0.10)
		bins[i*3+2] = gauss(x, 0.75, 0.14)
	}
	kit.HistogramSet(hist, bins, nb, 3)
	row2.Add(normal)
	row2.Add(hist)
	root.Add(row2)

	if !kit.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win := kit.NewWindow(ctx, "BUI Go color editors demo", 720, 620)
	if win == nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.SetCallbacks(kit.WindowCallbacks{OnClose: func(any, *kit.Window) bool { return true }})
	win.Show()
	kit.Active = kit.Draw{R: win.Raster()}
	win.RenderNow()

	W, H := win.GetSize()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		win.Handle(), W, H, kit.Scale(), kit.Unit())

	r := win.Raster()
	theme := kit.ActiveTheme()
	regionBg := argb(theme.RegionBg)

	check("ramp, curve, normal and histogram all measured",
		ramp.W > 0 && ramp.H > 0 && curve.W > 0 && curve.H > 0 &&
			normal.W > 0 && normal.H > 0 && hist.W > 0 && hist.H > 0)
	check("editors are inside the window",
		ramp.X >= 0 && ramp.Y >= 0 && ramp.X+ramp.W <= W && ramp.Y+ramp.H <= H &&
			curve.X >= 0 && curve.Y >= 0 && curve.X+curve.W <= W && curve.Y+curve.H <= H &&
			normal.X >= 0 && normal.Y >= 0 && normal.X+normal.W <= W && normal.Y+normal.H <= H &&
			hist.X >= 0 && hist.Y >= 0 && hist.X+hist.W <= W && hist.Y+hist.H <= H)

	// ramp: dark at the left stop, light at the right, ink below
	rl := lum(px(r, ramp.X+2, ramp.Y+2))
	rr := lum(px(r, ramp.X+ramp.W-3, ramp.Y+2))
	check("ramp band runs dark to light", rr > rl+300)
	check("ramp draws its stop markers",
		ink(r, ramp.X, ramp.Y+ramp.H/2, ramp.X+ramp.W, ramp.Y+ramp.H, regionBg) > 100)

	// curve: backdrop above the curve, filled below it
	cu := px(r, curve.X+4, curve.Y+4)
	cl := px(r, curve.X+curve.W-6, curve.Y+curve.H-6)
	check("curve draws backdrop and fill", cu != cl)
	check("curve draws grid, curve and points",
		ink(r, curve.X, curve.Y, curve.X+curve.W, curve.Y+curve.H, cu) > 500)

	// normal ball: light center, dark rim
	ncx, ncy := normal.X+normal.W/2, normal.Y+normal.H/2
	ncl := lum(px(r, ncx, ncy))
	nrl := lum(px(r, ncx, normal.Y+2))
	check("normal ball is lit in the center and dark at the rim", ncl > nrl+200)

	// histogram: the middle channel peaks near the top
	hp := px(r, hist.X+hist.W/2, hist.Y+3)
	hbg := px(r, hist.X+2, hist.Y+2)
	check("histogram peak is bright over its backdrop", lum(hp) > lum(hbg)+40)
	check("histogram draws all three channels",
		ink(r, hist.X, hist.Y, hist.X+hist.W, hist.Y+hist.H, regionBg) > 2000)

	// numeric data round-trips
	var c [4]float32
	kit.RampEvaluate(ramp, 0.5, &c)
	check("ramp evaluates between its stops", c[0] > 0.2 && c[0] < 1)
	check("ramp stop count round-trips", kit.RampCount(ramp) == 3)
	check("curve evaluates its S-curve",
		kit.CurveEvaluate(curve, 0, 0.5) > 0.4 && kit.CurveEvaluate(curve, 0, 0.5) < 0.6)
	check("curve point count round-trips", kit.CurveCount(curve, 0) == 4)

	if *dump != "" {
		dumpPNG(win, *dump)
	}

	// interaction: add a ramp stop, add a curve point, aim the ball
	before := kit.RampCount(ramp)
	ramp.Class.Press(ramp, &kit.Event{X: ramp.X + ramp.W/2, Mods: kit.Ctrl})
	check("Ctrl+click adds a ramp stop", kit.RampCount(ramp) == before+1)
	ramp.Class.Release(ramp, &kit.Event{})

	beforePts := kit.CurveCount(curve, 0)
	curve.Class.Press(curve, &kit.Event{
		X: curve.X + curve.W/2, Y: curve.Y + curve.H/2, Mods: kit.Ctrl,
	})
	check("Ctrl+click adds a curve point", kit.CurveCount(curve, 0) == beforePts+1)
	curve.Class.Release(curve, &kit.Event{})

	normal.Class.Press(normal, &kit.Event{X: normal.X + normal.W, Y: ncy})
	check("normal ball maps the rim to +X",
		math.Abs(float64(normal.Color[0])-1) < 1e-4 &&
			math.Abs(float64(normal.Color[2])) < 1e-4)

	fmt.Printf("  ramp=%d,%d,%d,%d curve=%d,%d,%d,%d normal=%d,%d,%d,%d hist=%d,%d,%d,%d\n",
		ramp.X, ramp.Y, ramp.W, ramp.H, curve.X, curve.Y, curve.W, curve.H,
		normal.X, normal.Y, normal.W, normal.H, hist.X, hist.Y, hist.W, hist.H)
	fmt.Printf("  ramp lum left=%d right=%d normal center=%d rim=%d hist peak=%d bg=%d\n",
		rl, rr, ncl, nrl, lum(hp), lum(hbg))

	win.RenderNow()

	if *timeout > 0 {
		win.RunFor(*timeout)
	} else {
		win.Run()
	}
	fmt.Printf("live frames=%d\n", win.Frames())
}
