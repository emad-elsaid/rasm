// Region demo: a sidebar with category tabs, an area header, a frame
// with pack-managed radios and a canvas display list, in a live X11
// window. Writes the rendered raster to -dump and checks key pixels.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/button"
	canvasw "github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/column"
	framew "github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/label"
	panelw "github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/radio"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/separator"
	sidebarw "github.com/emad-elsaid/rasm/widgets/sidebar"
)

type scene struct {
	root    *column.Column
	header  *areaheader.Areaheader
	sidebar *sidebarw.Sidebar
	frame   *framew.Frame
	canvas  *canvasw.Canvas
	radios  []*radio.Radio
}

func panel(name, category string, pinned bool) *panelw.Panel {
	p := panelw.New("", panelw.Opt{})
	p.Text = name
	p.Category = category
	if pinned {
		p.Pinned = true
	}

	return p
}

func buildScene() *scene {
	s := &scene{}
	s.root = column.New(column.Opt{})

	s.header = areaheader.New(areaheader.Opt{})
	view := button.New("View", button.Opt{})
	view.Weight = 0
	sep := separator.New(separator.Opt{})
	sep.Weight = 1 // a header spacer shares the spare width
	opts := button.New("Options", button.Opt{})
	opts.Weight = 0

	s.header.Add(view)
	s.header.Add(sep)
	s.header.Add(opts)
	s.root.Add(s.header)

	body := row.New(row.Opt{})
	body.Fill = 1 // take the height the header leaves
	s.root.Add(body)

	s.addSidebar(body)
	s.addFrame(body)
	s.addShapes()
	s.addImage()

	return s
}

func (s *scene) addSidebar(body *row.Row) {
	s.sidebar = sidebarw.New(sidebarw.Opt{})
	s.sidebar.Weight = 0
	s.sidebar.SetGeometry(rasm.Geom{Reqw: 210})
	s.sidebar.Current = 0

	item := panel("Transform", "Item", false)
	item.Body.Add(label.New("Location", label.Opt{}))
	item.Body.Add(label.New("Rotation", label.Opt{}))
	item.Body.Add(label.New("Scale", label.Opt{}))

	tool := panel("Snap", "Tool", false)
	tool.Body.Add(label.New("Increment", label.Opt{}))
	tool.Body.Add(label.New("Absolute Grid", label.Opt{}))
	pinned := panel("Pinned", "View", true)
	pinned.Body.Add(label.New("Always visible", label.Opt{}))

	s.sidebar.Add(item)
	s.sidebar.Add(tool)
	s.sidebar.Add(pinned)
	body.Add(s.sidebar)
}

func (s *scene) addFrame(body *row.Row) {
	s.frame = framew.New()
	s.frame.Text = "Editor Frame"
	s.frame.Padding = 8
	s.frame.Weight = 1
	body.Add(s.frame)

	radioRow := row.New(row.Opt{})

	for i, name := range []string{"Object", "Mesh", "Curve"} {
		r := radio.New()
		r.Label = name
		r.Weight = 0
		if i == 0 {
			r.Value = 1
		}
		radioRow.Add(r)
		s.radios = append(s.radios, r)
	}
	radioRow.SetGeometry(rasm.Geom{Manager: rasm.GeomPack, Anchor: rasm.AnchorW, Pady: [2]int{0, 4}})
	s.frame.Add(radioRow)

	s.canvas = canvasw.New(canvasw.Opt{})
	s.canvas.SetGeometry(rasm.Geom{Manager: rasm.GeomPack, Expand: 1, Fill: 3})
	s.canvas.SetBG([4]float32{0x17 / 255.0, 0x19 / 255.0, 0x1d / 255.0, 1})
	s.canvas.SetHitItems(true)
	s.frame.Add(s.canvas)
}

func (s *scene) addShapes() {
	blue := [4]float32{0.28, 0.45, 0.70, 1}
	text := [4]float32{0.94, 0.94, 0.97, 1}
	s.canvas.SetItem(&canvasw.CanvasItem{
		ID: 1, Type: canvasw.ItemRoundrect, Coords: []float32{20, 20, 500, 115},
		Radius: 8, Fill: blue,
		Outline: [4]float32{1, 1, 1, 0.25}, Width: 1,
	})
	s.canvas.SetItem(&canvasw.CanvasItem{
		ID: 2, Type: canvasw.ItemText, Coords: []float32{40, 50},
		Text: "Canvas display list", Size: 18, Fill: text, Anchor: rasm.AnchorN | rasm.AnchorW,
	})
	s.canvas.SetItem(&canvasw.CanvasItem{
		ID: 3, Type: canvasw.ItemOval, Coords: []float32{40, 145, 150, 215},
		Fill:    [4]float32{0.10, 0.60, 0.40, 1},
		Outline: [4]float32{0.85, 0.95, 0.90, 1}, Width: 2,
	})
	s.canvas.SetItem(&canvasw.CanvasItem{
		ID: 4, Type: canvasw.ItemLine, Coords: []float32{180, 150, 240, 210, 300, 150, 360, 210},
		Width: 3, Fill: [4]float32{0.90, 0.55, 0.10, 1},
	})
	s.canvas.SetItem(&canvasw.CanvasItem{
		ID: 5, Type: canvasw.ItemPolygon, Coords: []float32{400, 145, 480, 145, 440, 215},
		Fill:    [4]float32{0.85, 0.75, 0.15, 1},
		Outline: [4]float32{1, 1, 1, 0.5}, Width: 1,
	})
	s.canvas.SetItem(&canvasw.CanvasItem{
		ID: 6, Type: canvasw.ItemArc, Coords: []float32{420, 255, 500, 335},
		Start: 30, Extent: 250, Fill: [4]float32{0.70, 0.35, 0.80, 1},
		Outline: [4]float32{1, 1, 1, 0.6}, Width: 1,
	})
}

func (s *scene) addImage() {
	text := [4]float32{0.94, 0.94, 0.97, 1}
	iw, ih := 32, 24

	rgba := make([]byte, iw*ih*4)
	for y := range ih {
		for x := range iw {
			i := (y*iw + x) * 4
			rgba[i] = byte(x * 255 / (iw - 1))
			rgba[i+1] = byte(y * 255 / (ih - 1))
			rgba[i+2] = 96
			rgba[i+3] = 255
		}
	}
	s.canvas.SetItem(&canvasw.CanvasItem{
		ID: 7, Type: canvasw.ItemImage, Coords: []float32{40, 255, 200, 335},
		RGBA: rgba, IW: iw, IH: ih,
	})
	s.canvas.SetItem(&canvasw.CanvasItem{
		ID: 8, Type: canvasw.ItemText, Coords: []float32{220, 285},
		Text: "image item via gpu.Raster", Size: 14, Fill: text,
		Anchor: rasm.AnchorN | rasm.AnchorW,
	})
}

const W, H = 760, 520

func main() {
	timeout := flag.Duration("timeout", 6*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()
	os.Exit(run(*timeout, *dump))
}

func run(timeout time.Duration, dump string) int {
	rasm.SetAnimations(false)
	s := buildScene()
	ctx := rasm.NewContext(s.root)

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
	theme := rasm.ActiveTheme()
	rad := s.radios[0]
	dotX := rad.X + rad.H/2 - int((float32(rad.H)-2*rasm.Px())/6)
	dotY := rad.Y + rad.H/2
	checks := []struct {
		name string
		x, y int
		want [4]uint8
		tol  int
	}{
		{"header bg", 5, 5, theme.AreaHeader, 2},
		{"sidebar tabs bg", s.sidebar.X + s.sidebar.W - 2, s.sidebar.Y + 2, theme.TabsBg, 2},
		{"frame header", s.frame.X + s.frame.W/2, s.frame.Y + 4, theme.PanelHeader, 2},
		{"radio dot", dotX, dotY, theme.Option.Item, 16},
		{
			"canvas blue rect", s.canvas.X + 30, s.canvas.Y + 30,
			[4]uint8{71, 115, 179, 255},
			5,
		},
	}
	ok := true
	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), W, H, win.Frames())
	fmt.Printf("sidebar=%d,%d,%d,%d frame=%d,%d,%d,%d canvas=%d,%d,%d,%d\n",
		s.sidebar.X, s.sidebar.Y, s.sidebar.W, s.sidebar.H,
		s.frame.X, s.frame.Y, s.frame.W, s.frame.H,
		s.canvas.X, s.canvas.Y, s.canvas.W, s.canvas.H)

	for _, c := range checks {
		px := demoutil.Px(r, c.x, c.y)
		pass := demoutil.Near(px, c.want, c.tol)
		ok = ok && pass
		fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
			c.name, c.x, c.y, px&0xFFFFFF, c.want[0], c.want[1], c.want[2], pass)
	}

	return ok
}
