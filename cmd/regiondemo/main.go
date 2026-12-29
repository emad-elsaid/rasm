// SPDX-License-Identifier: GPL-3.0-or-later

// Command regiondemo checks sidebar, header and canvas pixels in an X11 window.
package main

import (
	"flag"
	"fmt"
	"image/color"
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/radio"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

type scene struct {
	root    *column.Column
	header  *areaheader.Areaheader
	sidebar *sidebar.Sidebar
	frame   *frame.Frame
	canvas  *canvas.Canvas
	radios  []*radio.Radio
}

const W, H = 760, 520

func newPanel(name, category string, pinned bool) *panel.Panel {
	p := rasm.Init(&panel.Panel{Title: text.Text{String: name}})

	p.Category = category

	if pinned {
		p.Pinned = true
	}

	return p
}

func buildScene() *scene {
	s := &scene{}

	s.root = rasm.Init(&column.Column{})

	s.header = rasm.Init(&areaheader.Areaheader{})

	view := rasm.Init(&button.Button{String: "View"})

	sep := rasm.Init(&separator.Separator{})

	opts := rasm.Init(&button.Button{String: "Options"})

	s.header.Add(view)
	s.header.Add(sep)
	s.header.Add(opts)
	s.root.Add(s.header)

	body := rasm.Init(&row.Row{})

	s.root.Add(body)
	s.root.SetItem(body, flex.Item{Grow: 1})

	s.addSidebar(body)
	s.addFrame(body)
	s.addShapes()
	s.addImage()

	return s
}

func (s *scene) addSidebar(body *row.Row) {
	s.sidebar = rasm.Init(&sidebar.Sidebar{})

	s.sidebar.SetGeometry(rasm.Geom{Reqw: 210})

	s.sidebar.Current = 0

	item := newPanel("Transform", "Item", false)
	item.Body.Add(rasm.Init(&text.Text{String: "Location"}))
	item.Body.Add(rasm.Init(&text.Text{String: "Rotation"}))
	item.Body.Add(rasm.Init(&text.Text{String: "Scale"}))

	tool := newPanel("Snap", "Tool", false)
	tool.Body.Add(rasm.Init(&text.Text{String: "Increment"}))
	tool.Body.Add(rasm.Init(&text.Text{String: "Absolute Grid"}))

	pinned := newPanel("Pinned", "View", true)
	pinned.Body.Add(rasm.Init(&text.Text{String: "Always visible"}))

	s.sidebar.Add(item)
	s.sidebar.Add(tool)
	s.sidebar.Add(pinned)
	body.Add(s.sidebar)
	body.SetItem(s.sidebar, flex.Item{})
}

func (s *scene) addFrame(body *row.Row) {
	s.frame = &frame.Frame{String: "Editor Frame", Padding: 8}

	body.Add(s.frame)

	radioRow := rasm.Init(&row.Row{})

	for i, name := range []string{"Object", "Mesh", "Curve"} {
		r := &radio.Radio{Label: text.Text{String: name}}

		if i == 0 {
			r.Value = 1
		}

		radioRow.Add(r)
		radioRow.SetItem(r, flex.Item{})

		s.radios = append(s.radios, r)
	}

	s.frame.Add(radioRow)
	s.frame.SetChildLayout(radioRow, frame.Item{Manager: frame.GeomPack, Anchor: rasm.AnchorW, Pady: [2]int{0, 4}})

	s.canvas = rasm.Init(&canvas.Canvas{})
	s.canvas.SetBackgroundColor(color.NRGBA{0x17, 0x19, 0x1d, 255})
	s.canvas.SetHitItems(true)
	s.frame.Add(s.canvas)
	s.frame.SetChildLayout(s.canvas, frame.Item{Manager: frame.GeomPack, Expand: 1, Fill: 3})
}

func (s *scene) addShapes() {
	blue := color.NRGBA{71, 115, 179, 255}
	ink := color.NRGBA{240, 240, 247, 255}

	s.canvas.SetItem(&canvas.Item{
		ID: 1, Type: canvas.ItemRoundrect, Coords: []float32{20, 20, 500, 115},
		Radius: 8, Fill: blue,
		Outline: color.NRGBA{255, 255, 255, 64}, Width: 1,
	})
	s.canvas.SetItem(&canvas.Item{
		ID: 2, Type: canvas.ItemText, Coords: []float32{40, 50},
		Text: "Canvas display list", Size: 18, Fill: ink, Anchor: rasm.AnchorN | rasm.AnchorW,
	})
	s.canvas.SetItem(&canvas.Item{
		ID: 3, Type: canvas.ItemOval, Coords: []float32{40, 145, 150, 215},
		Fill:    color.NRGBA{26, 153, 102, 255},
		Outline: color.NRGBA{217, 242, 230, 255}, Width: 2,
	})
	s.canvas.SetItem(&canvas.Item{
		ID: 4, Type: canvas.ItemLine, Coords: []float32{180, 150, 240, 210, 300, 150, 360, 210},
		Width: 3, Fill: color.NRGBA{230, 140, 26, 255},
	})
	s.canvas.SetItem(&canvas.Item{
		ID: 5, Type: canvas.ItemPolygon, Coords: []float32{400, 145, 480, 145, 440, 215},
		Fill:    color.NRGBA{217, 191, 38, 255},
		Outline: color.NRGBA{255, 255, 255, 128}, Width: 1,
	})
	s.canvas.SetItem(&canvas.Item{
		ID: 6, Type: canvas.ItemArc, Coords: []float32{420, 255, 500, 335},
		Start: 30, Extent: 250, Fill: color.NRGBA{179, 89, 204, 255},
		Outline: color.NRGBA{255, 255, 255, 153}, Width: 1,
	})
}

func (s *scene) addImage() {
	ink := color.NRGBA{240, 240, 247, 255}

	const iw, ih = 32, 24

	rgba := make([]byte, iw*ih*4)
	for y := range ih {
		for x := range iw {
			i := (y*iw + x) * 4

			rgba[i] = byte(min(255, x*255/(iw-1)))
			rgba[i+1] = byte(min(255, y*255/(ih-1)))
			rgba[i+2] = 96
			rgba[i+3] = 255
		}
	}

	s.canvas.SetItem(&canvas.Item{
		ID: 7, Type: canvas.ItemImage, Coords: []float32{40, 255, 200, 335},
		RGBA: rgba, IW: iw, IH: ih,
	})
	s.canvas.SetItem(&canvas.Item{
		ID: 8, Type: canvas.ItemText, Coords: []float32{220, 285},
		Text: "image item via gpu.Raster", Size: 14, Fill: ink,
		Anchor: rasm.AnchorN | rasm.AnchorW,
	})
}

func main() {
	timeout := flag.Duration("timeout", 6*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")

	flag.Parse()
	os.Exit(run(*timeout, *dump))
}

func run(timeout time.Duration, dump string) int {
	s := buildScene()
	ctx := rasm.NewContext(s.root)
	ctx.SetAnimations(false)

	if !host.Supported() {
		log.Print("no X11 display (set DISPLAY)")

		return 1
	}

	win, err := host.NewWindow("Rasm regions demo", ctx, W, H)
	if err != nil {
		log.Print("cannot open an X11 window")

		return 1
	}
	defer win.Free()

	win.Show()

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	ok := s.checkPixels(win)
	if dump != "" {
		if err := demoutil.DumpRaster(win.Raster(), dump); err != nil {
			log.Print(err)

			return 1
		}

		fmt.Println("wrote", dump)
	}

	if !ok {
		return 2
	}

	if timeout > 0 {
		// keep the window up so `import` can capture it too
		fmt.Println("window open: capture with 'import -window', timeout", timeout)

		if err := win.RunFor(timeout); err != nil {
			log.Print(err)
		}
	}

	return 0
}

func (s *scene) checkPixels(win rasm.HostWindow) bool {
	r := win.Raster()
	theme := win.Renderer().ThemeSnapshot()
	rad := s.radios[0]
	dotX := rad.Box().X + rad.Box().H/2 - int((float32(rad.Box().H)-2*rasm.Px())/6)
	dotY := rad.Box().Y + rad.Box().H/2
	checks := []struct {
		name string
		x, y int
		want color.NRGBA
		tol  int
	}{
		{"header bg", 5, 5, theme.AreaHeader, 2},
		{"sidebar tabs bg", s.sidebar.Box().X + s.sidebar.Box().W - 2, s.sidebar.Box().Y + 2, theme.TabsBg, 2},
		{"frame header", s.frame.Box().X + s.frame.Box().W/2, s.frame.Box().Y + 4, theme.PanelHeader, 2},
		{"radio dot", dotX, dotY, theme.Option.Item, 16},
		{
			"canvas blue rect", s.canvas.Box().X + 30, s.canvas.Box().Y + 30,
			color.NRGBA{71, 115, 179, 255},
			5,
		},
	}
	ok := true

	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", demoutil.Handle(win), W, H, win.Frames())
	fmt.Printf("sidebar=%d,%d,%d,%d frame=%d,%d,%d,%d canvas=%d,%d,%d,%d\n",
		s.sidebar.Box().X, s.sidebar.Box().Y, s.sidebar.Box().W, s.sidebar.Box().H,
		s.frame.Box().X, s.frame.Box().Y, s.frame.Box().W, s.frame.Box().H,
		s.canvas.Box().X, s.canvas.Box().Y, s.canvas.Box().W, s.canvas.Box().H)

	for _, c := range checks {
		px := demoutil.Px(r, c.x, c.y)
		pass := demoutil.Near(px, c.want, c.tol)

		ok = ok && pass
		fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
			c.name, c.x, c.y, px&0xFFFFFF, c.want.R, c.want.G, c.want.B, pass)
	}

	return ok
}
