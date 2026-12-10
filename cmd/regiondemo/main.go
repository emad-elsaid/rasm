// Region demo: a sidebar with category tabs, an area header, a frame
// with pack-managed radios and a canvas display list, in a live X11
// window. Writes the rendered raster to -dump and checks key pixels.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	_ "github.com/emad-elsaid/bui-go/kit/host"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/leaf"
)

type scene struct {
	root    *kit.Node
	header  *kit.Node
	sidebar *kit.Node
	frame   *kit.Node
	canvas  *kit.Node
	radios  []*kit.Node
}

func label(text string) *kit.Node {
	n := kit.NewNode("label")
	n.Text = text
	return n
}

func panel(name, category string, pinned bool) *kit.Node {
	p := kit.NewNode("panel")
	p.Text = name
	p.Category = category
	if pinned {
		p.Flags |= kit.NFPinned
	}
	return p
}

func buildScene() *scene {
	s := &scene{}
	s.root = kit.NewNode("column")

	s.header = kit.NewNode("areaheader")
	view := kit.NewNode("button")
	view.Text = "View"
	view.Weight = 0
	sep := kit.NewNode("separator")
	sep.Weight = 1 // a header spacer shares the spare width
	opts := kit.NewNode("button")
	opts.Text = "Options"
	opts.Weight = 0
	s.header.Add(view)
	s.header.Add(sep)
	s.header.Add(opts)
	s.root.Add(s.header)

	body := kit.NewNode("row")
	body.Fill = 1 // take the height the header leaves
	s.root.Add(body)

	s.sidebar = kit.NewNode("sidebar")
	s.sidebar.Weight = 0
	kit.GeomSet(s.sidebar, "reqwidth", 210)
	s.sidebar.Current = 0

	item := panel("Transform", "Item", false)
	item.Ext.(*kit.Node).Add(label("Location"))
	item.Ext.(*kit.Node).Add(label("Rotation"))
	item.Ext.(*kit.Node).Add(label("Scale"))
	tool := panel("Snap", "Tool", false)
	tool.Ext.(*kit.Node).Add(label("Increment"))
	tool.Ext.(*kit.Node).Add(label("Absolute Grid"))
	pinned := panel("Pinned", "View", true)
	pinned.Ext.(*kit.Node).Add(label("Always visible"))
	s.sidebar.Add(item)
	s.sidebar.Add(tool)
	s.sidebar.Add(pinned)
	body.Add(s.sidebar)

	s.frame = kit.NewNode("frame")
	s.frame.Text = "Editor Frame"
	s.frame.Padding = 8
	s.frame.Weight = 1
	body.Add(s.frame)

	radioRow := kit.NewNode("row")
	for i, name := range []string{"Object", "Mesh", "Curve"} {
		r := kit.NewNode("radio")
		r.Label = name
		r.Weight = 0
		if i == 0 {
			r.Value = 1
		}
		radioRow.Add(r)
		s.radios = append(s.radios, r)
	}
	kit.SetGeomManager(radioRow, kit.GeomPack)
	kit.GeomSet(radioRow, "side", 0)
	kit.GeomSet(radioRow, "anchor", float64(kit.AnchorW))
	kit.GeomSet(radioRow, "pady1", 4)
	s.frame.Add(radioRow)

	s.canvas = kit.NewNode("canvas")
	kit.SetGeomManager(s.canvas, kit.GeomPack)
	kit.GeomSet(s.canvas, "side", 0)
	kit.GeomSet(s.canvas, "expand", 1)
	kit.GeomSet(s.canvas, "fill", 3)
	s.canvas.SetBG([4]float32{0x17 / 255.0, 0x19 / 255.0, 0x1d / 255.0, 1})
	kit.CanvasSetHitItems(s.canvas, true)
	s.frame.Add(s.canvas)

	blue := [4]float32{0.28, 0.45, 0.70, 1}
	text := [4]float32{0.94, 0.94, 0.97, 1}
	kit.CanvasSetItem(s.canvas, &kit.CanvasItem{
		ID: 1, Type: kit.ItemRoundrect, Coords: []float32{20, 20, 500, 115},
		Radius: 8, Fill: blue,
		Outline: [4]float32{1, 1, 1, 0.25}, Width: 1,
	})
	kit.CanvasSetItem(s.canvas, &kit.CanvasItem{
		ID: 2, Type: kit.ItemText, Coords: []float32{40, 50},
		Text: "Canvas display list", Size: 18, Fill: text, Anchor: kit.AnchorN | kit.AnchorW,
	})
	kit.CanvasSetItem(s.canvas, &kit.CanvasItem{
		ID: 3, Type: kit.ItemOval, Coords: []float32{40, 145, 150, 215},
		Fill:    [4]float32{0.10, 0.60, 0.40, 1},
		Outline: [4]float32{0.85, 0.95, 0.90, 1}, Width: 2,
	})
	kit.CanvasSetItem(s.canvas, &kit.CanvasItem{
		ID: 4, Type: kit.ItemLine, Coords: []float32{180, 150, 240, 210, 300, 150, 360, 210},
		Width: 3, Fill: [4]float32{0.90, 0.55, 0.10, 1},
	})
	kit.CanvasSetItem(s.canvas, &kit.CanvasItem{
		ID: 5, Type: kit.ItemPolygon, Coords: []float32{400, 145, 480, 145, 440, 215},
		Fill:    [4]float32{0.85, 0.75, 0.15, 1},
		Outline: [4]float32{1, 1, 1, 0.5}, Width: 1,
	})
	kit.CanvasSetItem(s.canvas, &kit.CanvasItem{
		ID: 6, Type: kit.ItemArc, Coords: []float32{420, 255, 500, 335},
		Start: 30, Extent: 250, Fill: [4]float32{0.70, 0.35, 0.80, 1},
		Outline: [4]float32{1, 1, 1, 0.6}, Width: 1,
	})

	iw, ih := 32, 24
	rgba := make([]byte, iw*ih*4)
	for y := 0; y < ih; y++ {
		for x := 0; x < iw; x++ {
			i := (y*iw + x) * 4
			rgba[i] = byte(x * 255 / (iw - 1))
			rgba[i+1] = byte(y * 255 / (ih - 1))
			rgba[i+2] = 96
			rgba[i+3] = 255
		}
	}
	kit.CanvasSetItem(s.canvas, &kit.CanvasItem{
		ID: 7, Type: kit.ItemImage, Coords: []float32{40, 255, 200, 335},
		RGBA: rgba, IW: iw, IH: ih,
	})
	kit.CanvasSetItem(s.canvas, &kit.CanvasItem{
		ID: 8, Type: kit.ItemText, Coords: []float32{220, 285},
		Text: "image item via gpu.Raster", Size: 14, Fill: text,
		Anchor: kit.AnchorN | kit.AnchorW,
	})
	return s
}

func rgb(px uint32) (int, int, int) {
	return int((px >> 16) & 0xFF), int((px >> 8) & 0xFF), int(px & 0xFF)
}

func near(got uint32, want [4]uint8, tol int) bool {
	r, g, b := rgb(got)
	return abs(r-int(want[0])) <= tol && abs(g-int(want[1])) <= tol &&
		abs(b-int(want[2])) <= tol
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func main() {
	timeout := flag.Duration("timeout", 6*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()

	kit.SetAnimations(false)
	s := buildScene()
	ctx := kit.NewContext(s.root)

	if !kit.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	const W, H = 760, 520
	win, err := kit.NewWindow("BUI Go regions demo", ctx, W, H)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.Show()
	win.RenderNow()

	r := win.Raster()
	theme := kit.ActiveTheme()
	rad := s.radios[0]
	dotX := rad.X + rad.H/2 - int((float32(rad.H)-2*kit.Px())/6)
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
		{"canvas blue rect", s.canvas.X + 30, s.canvas.Y + 30,
			[4]uint8{71, 115, 179, 255}, 5},
	}
	ok := true
	fmt.Printf("window=0x%x size=%dx%d frames=%d\n", win.Handle(), W, H, win.Frames())
	fmt.Printf("sidebar=%d,%d,%d,%d frame=%d,%d,%d,%d canvas=%d,%d,%d,%d\n",
		s.sidebar.X, s.sidebar.Y, s.sidebar.W, s.sidebar.H,
		s.frame.X, s.frame.Y, s.frame.W, s.frame.H,
		s.canvas.X, s.canvas.Y, s.canvas.W, s.canvas.H)
	for _, c := range checks {
		px := pixel(r, c.x, c.y)
		pass := near(px, c.want, c.tol)
		ok = ok && pass
		fmt.Printf("check %-18s (%3d,%3d) got=#%06x want=#%02x%02x%02x pass=%v\n",
			c.name, c.x, c.y, px&0xFFFFFF, c.want[0], c.want[1], c.want[2], pass)
	}

	if *dump != "" {
		f, err := os.Create(*dump)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, r.Image()); err != nil {
			log.Fatal(err)
		}
		f.Close()
		fmt.Println("wrote", *dump)
	}
	if !ok {
		os.Exit(2)
	}
	if *timeout > 0 {
		// keep the window up so `import` can capture it too
		fmt.Println("window open: capture with 'import -window', timeout", *timeout)
		win.RunFor(*timeout)
	}
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
