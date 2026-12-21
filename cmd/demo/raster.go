// Demo: renders Blender-style widgets headless and writes a PNG.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"image/png"
	"math"
	"os"

	"github.com/emad-elsaid/rasm/gpu"
)

// shared: the raster samples use one fixed palette for matching controls.
var (
	themeBg      = [4]float32{0x1d / 255.0, 0x1d / 255.0, 0x1d / 255.0, 1}
	themePanelIn = [4]float32{0x30 / 255.0, 0x30 / 255.0, 0x32 / 255.0, 1}
	themeFieldIn = [4]float32{0x23 / 255.0, 0x23 / 255.0, 0x25 / 255.0, 1}
	themeBtnTop  = [4]float32{0x545 / 2550.0, 0x545 / 2550.0, 0x580 / 2550.0, 1}
	themeBtnBot  = [4]float32{0x404 / 2550.0, 0x404 / 2550.0, 0x444 / 2550.0, 1}
	themeAccent  = [4]float32{0x47 / 255.0, 0x72 / 255.0, 0xb3 / 255.0, 1}
	themeOutline = [4]float32{0, 0, 0, 0.6}
	themeEmboss  = [4]float32{1, 1, 1, 0.06}
	white        = [4]float32{1, 1, 1, 1}
)

func drawButton(r *gpu.Raster, x, y, w, h float32, top [4]float32) {
	r.WidgetBase(&gpu.WidgetBase{
		Rect: [4]float32{x, y, w, h}, Rad: 4, Radi: 4, Corners: gpu.CornerAll,
		Inner1: top, Inner2: themeBtnBot,
		Outline: themeOutline, Emboss: themeEmboss,
	})
}

func rasterDemo() {
	const W, H = 440, 400

	r := gpu.NewRaster(W, H)
	r.FillRect(0, 0, W, H, themeBg)

	drawPanel(r)
	drawChoices(r)
	drawCard(r)

	// an image (procedural pixmap) and a mesh-drawn gradient quad
	pm := &gpu.Pixmap{W: 24, H: 24, Format: gpu.PixmapARGB, PX: make([]uint32, 24*24)}

	for y := range 24 {
		for x := range 24 {
			rr := int(float32(x) / 23 * 255)
			bb := int(float32(y) / 23 * 255)

			pm.PX[y*24+x] = 0xFF000000 | uint32(rr)<<16 | 0x3000 | uint32(bb)
		}
	}

	r.DrawImage(292, 322, 50, 50, pm, nil, 1, 0)

	whiteTex := gpu.TextureCreate(2, 2,
		[]byte{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255}, 0)
	r.Mesh([]gpu.MeshVertex{
		{X: 350, Y: 322, U: 0, V: 0, Col: 0xFF0000FF}, // red
		{X: 412, Y: 322, U: 1, V: 0, Col: 0xFF00FF00}, // green
		{X: 412, Y: 384, U: 1, V: 1, Col: 0xFFFF0000}, // blue
		{X: 350, Y: 384, U: 0, V: 1, Col: 0xFF00FFFF}, // yellow
	}, []uint16{0, 1, 2, 0, 2, 3}, whiteTex, 0, nil, 0, 0)

	gpu.TextureFree(whiteTex)

	out := "/tmp/opencode/rasm-demo.png"

	f, err := os.Create(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := png.Encode(f, r.Image()); err != nil {
		_ = f.Close()

		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := f.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("wrote", out)
}

func drawPanel(r *gpu.Raster) {
	// panel with header
	r.WidgetBase(&gpu.WidgetBase{
		Rect: [4]float32{16, 16, 408, 298}, Rad: 8, Radi: 8, Corners: gpu.CornerAll,
		Inner1: themePanelIn, Inner2: themePanelIn,
		Outline: [4]float32{0, 0, 0, 0.35}, Emboss: themeEmboss,
	})

	drawButton(r, 36, 60, 120, 26, themeBtnTop) // regular button
	drawButton(r, 36, 96, 120, 26, themeAccent) // accent button

	// number fields
	r.WidgetBase(&gpu.WidgetBase{
		Rect: [4]float32{180, 60, 110, 26}, Rad: 4, Radi: 4, Corners: gpu.CornerAll,
		Inner1: themeFieldIn, Inner2: themeFieldIn,
		Outline: themeOutline, Emboss: themeEmboss,
	})
	r.WidgetBase(&gpu.WidgetBase{
		Rect: [4]float32{300, 60, 110, 26}, Rad: 4, Radi: 4, Corners: gpu.CornerAll,
		Inner1: themeFieldIn, Inner2: themeFieldIn,
		Outline: themeOutline, Emboss: themeEmboss,
	})

	// slider track with filled half
	r.RoundRect(36, 150, 200, 6, 3, [4]float32{0x11 / 255.0, 0x11 / 255.0, 0x13 / 255.0, 1})
	r.RoundRect(36, 150, 120, 6, 3, themeAccent)
	r.Circle(36+120, 153, 7, 0, white)
}

func drawChoices(r *gpu.Raster) {
	// checkboxes
	for i, on := range []bool{true, false, true} {
		x := float32(36 + i*34)
		r.WidgetBase(&gpu.WidgetBase{
			Rect: [4]float32{x, 182, 18, 18}, Rad: 4, Radi: 4, Corners: gpu.CornerAll,
			Inner1: themeFieldIn, Inner2: themeFieldIn,
			Outline: themeOutline, Emboss: themeEmboss,
		})

		if on {
			r.Circle(x+9, 191, 4.5, 0, white)
		}
	}

	// radio row
	for i, on := range []bool{true, false} {
		cx := float32(180 + i*32)
		r.Circle(cx, 191, 8, 1.5, [4]float32{0x11 / 255.0, 0x11 / 255.0, 0x13 / 255.0, 1})

		if on {
			r.Circle(cx, 191, 4, 0, white)
		}
	}

	// color swatch pair and a separator
	r.RoundRect(300, 150, 52, 26, 4, [4]float32{0.95, 0.35, 0.1, 1})
	r.RoundRect(358, 150, 52, 26, 4, [4]float32{0.1, 0.45, 0.9, 1})
	r.Line(36, 232, 404, 232, 1, [4]float32{0x39 / 255.0, 0x39 / 255.0, 0x3b / 255.0, 1})

	// pie-menu ring sketch
	for i := range 6 {
		a := float64(i) * math.Pi / 3
		r.Circle(355+22*float32(math.Cos(a)), 204+22*float32(math.Sin(a)), 5, 0, themeAccent)
	}

	r.Circle(355, 204, 5, 1.5, [4]float32{0.9, 0.9, 0.9, 1})

	// progress bar
	r.FrameRect(36, 260, 260, 14, 1, [4]float32{0x39 / 255.0, 0x39 / 255.0, 0x3b / 255.0, 1})
	r.RoundRect(37, 261, 158, 12, 5, themeAccent)
}

func drawCard(r *gpu.Raster) {
	// a light card floating over the panel, with its drop shadow
	r.Shadow(298, 16, 114, 44, 6, 10, 0.55)
	r.WidgetBase(&gpu.WidgetBase{
		Rect: [4]float32{300, 18, 110, 40}, Rad: 6, Radi: 6, Corners: gpu.CornerAll,
		Inner1: [4]float32{0.96, 0.96, 0.97, 1}, Inner2: [4]float32{0.92, 0.92, 0.94, 1},
		Outline: [4]float32{0, 0, 0, 0.35}, Emboss: [4]float32{1, 1, 1, 0.25},
	})
	r.SetFont("", 0)
	r.DrawText(310, 36, "Rasm 2*3+1 = 7", 11, [4]float32{0.1, 0.1, 0.12, 1})
	r.DrawText(36, 40, "Rasm in pure Go", 16, [4]float32{0.95, 0.95, 0.97, 1})
	r.SetFont("", gpu.FontBold)
	r.DrawText(36, 130, "2*pi evaluates", 11, [4]float32{0.7, 0.75, 0.85, 1})
	r.DrawText(310, 290, "0.0000123456", 10, [4]float32{0.8, 0.8, 0.85, 1})

	// below the panel: gradient strip, diamond, hsv wheel, lit sphere
	r.Gradient(36, 326, 240, 28,
		[4]float32{0.15, 0.15, 0.18, 1}, [4]float32{0.28, 0.45, 0.70, 1},
		[4]float32{0.10, 0.60, 0.40, 1}, [4]float32{0.90, 0.35, 0.10, 1})
	r.Polygon([][2]float32{{44, 366}, {68, 354}, {92, 366}, {68, 378}},
		[4]float32{0.29, 0.45, 0.70, 1})
	r.HSVCircle(160, 374, 24, 1)
	r.Sphere(240, 374, 14, [3]float32{-0.45, 0.6, 0.66}, [4]float32{0.95, 0.45, 0.10, 1})
}
