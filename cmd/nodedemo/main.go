// Node editor demo: four nodes with sockets, controls and links, one
// selected and one active, panned and zoomed, on a real X11 window.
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
)

func px(r *gpu.Raster, x, y int) uint32 {
	if x < 0 || y < 0 || x >= r.Width() || y >= r.Height() {
		return 0
	}
	return r.Pixels()[y*r.Width()+x]
}

func argb(c [4]uint8) uint32 {
	return uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
}

func near(p uint32, c [4]uint8, d int) bool {
	for i, sh := range []uint{16, 8, 0} {
		a := int((p >> sh) & 0xff)
		b := int(c[i])
		if a-b > d || b-a > d {
			return false
		}
	}
	return true
}

func closeTo(v, want, d int) bool { return v-want <= d && want-v <= d }

func check(name string, ok bool) {
	if !ok {
		log.Fatalf("check failed: %s", name)
	}
	fmt.Printf("check %-46s ok\n", name)
}

func hexColor(s string) [4]float32 {
	if len(s) > 0 && s[0] == '#' {
		s = s[1:]
	}
	var c [4]float32
	c[3] = 1
	for i := 0; i < 3; i++ {
		var v int
		fmt.Sscanf(s[i*2:i*2+2], "%02x", &v)
		c[i] = float32(v) / 255
	}
	return c
}

func colorBytes(c [4]float32) [4]uint8 {
	var o [4]uint8
	for i := 0; i < 3; i++ {
		o[i] = uint8(c[i]*255 + 0.5)
	}
	o[3] = 255
	return o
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

func graphNode(title string, color string, x, y float32, items []string) *kit.Node {
	n := kit.NewNode("graphnode")
	n.Label = title
	n.Color = hexColor(color)
	n.Items.V = append([]string(nil), items...)
	kit.SetNum(n, "nx", float64(x))
	kit.SetNum(n, "ny", float64(y))
	kit.SetNum(n, "nwidth", 150)
	return n
}

// edgeHas scans a node's straight left edge for a color.
func edgeHas(r *gpu.Raster, x, y, w, h float32, test func(uint32) bool) bool {
	x0, y0, y1 := int(x), int(y)+10, int(y+h)-10
	for yy := y0; yy < y1; yy++ {
		for xx := x0 - 3; xx <= x0+3; xx++ {
			if test(px(r, xx, yy)) {
				return true
			}
		}
	}
	return false
}

func main() {
	timeout := flag.Duration("timeout", 4*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")
	flag.Parse()

	const winW, winH = 900, 620
	editor := kit.NewNode("nodeeditor")
	ctx := kit.NewContext(editor)
	kit.SetAnimations(false)

	value := graphNode("Value", "#83314a", 10, 30, []string{
		"o|Value|float",
	})
	math := graphNode("Math", "#246283", 230, 20, []string{
		"o|Result|float",
		"d|Mode|0|Add;Multiply",
		"c|Clamp|1",
		"i|A|float|0.500",
		"i|B|float|1.250",
	})
	rgb := graphNode("RGB", "#6e6e23", 40, 260, []string{
		"o|Color|color",
	})
	shader := graphNode("Principled", "#2b652b", 470, 220, []string{
		"o|BSDF|shader",
		"b|Bake",
		"i|Color|color|",
		"i|Fac|float|0.500",
		"i|Roughness|float|0.400",
	})

	for _, n := range []*kit.Node{value, math, rgb, shader} {
		editor.Add(n)
	}
	kit.NodeEditorSetLinks(editor, []kit.Link{
		{From: 0, Out: 0, To: 1, In: 0},
		{From: 1, Out: 0, To: 3, In: 1},
		{From: 2, Out: 0, To: 3, In: 0},
	})

	// one selected, one active and selected, panned and zoomed in.
	kit.SetNum(math, "selected", 1)
	kit.SetNum(math, "active", 1)
	kit.SetNum(rgb, "selected", 1)
	kit.SetNum(editor, "zoom", 1.08)
	kit.SetNum(editor, "panx", 30)
	kit.SetNum(editor, "pany", 20)

	if !kit.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win := kit.NewWindow(ctx, "BUI Go node editor", winW, winH)
	if win == nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.SetCallbacks(kit.WindowCallbacks{
		OnClose: func(any, *kit.Window) bool { return true },
	})
	win.Show()
	kit.Active = kit.Draw{R: win.Raster()}
	win.RenderNow()

	W, H := win.GetSize()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		win.Handle(), W, H, kit.Scale(), kit.Unit())

	theme := kit.ActiveTheme()
	r := win.Raster()
	zoom := kit.GetNum(editor, "zoom")
	panx := kit.GetNum(editor, "panx")
	pany := kit.GetNum(editor, "pany")
	check("view is panned and zoomed", closeTo(int(zoom*1000), 1080, 2) &&
		closeTo(int(panx), 30, 1) && closeTo(int(pany), 20, 1))
	check("three links are stored", len(kit.NodeEditorLinks(editor)) == 3)

	selected, active := 0, 0
	for _, n := range editor.Kids {
		if kit.GetNum(n, "selected") != 0 {
			selected++
		}
		if kit.GetNum(n, "active") != 0 {
			active++
		}
	}
	check("one selected and one active", selected == 2 && active == 1)

	// every node header carries its class color.
	headers := true
	for _, n := range []*kit.Node{value, math, rgb, shader} {
		hx, hy, hw, _ := kit.GraphNodeScreenRect(editor, n)
		got := px(r, int(hx+hw/2), int(hy+8))
		if !near(got, colorBytes(n.Color), 3) {
			headers = false
		}
	}
	check("node headers use their class colors", headers)

	// node body: a blank point inside Value, below its socket row.
	vx, vy, vw, vh := kit.GraphNodeScreenRect(editor, value)
	body := px(r, int(vx+vw/2), int(vy+vh-5))
	check("node body is the node-body color", near(body, theme.NodeBody, 2))
	fmt.Printf("  body=%06x want=%06x rect=%.0f,%.0f,%.0f,%.0f\n",
		body, argb(theme.NodeBody), vx, vy, vw, vh)

	// selected-only node: orange outline.
	rx, ry, rw, rh := kit.GraphNodeScreenRect(editor, rgb)
	orange := edgeHas(r, rx, ry, rw, rh, func(p uint32) bool {
		rr, gg, bb := int((p>>16)&255), int((p>>8)&255), int(p&255)
		return rr > 180 && gg > 45 && gg < 120 && bb < 55
	})
	check("selected node has the select outline", orange)

	// active node: the white active outline.
	mx, my, mw, mh := kit.GraphNodeScreenRect(editor, math)
	white := edgeHas(r, mx, my, mw, mh, func(p uint32) bool {
		rr, gg, bb := int((p>>16)&255), int((p>>8)&255), int(p&255)
		return rr > 160 && gg > 160 && bb > 160 && closeTo(rr, gg, 6) && closeTo(rr, bb, 6)
	})
	check("active node has the active outline", white)

	// the Value -> Math link, sampled at its midpoint. Math is selected,
	// so the link is brightened (edge_select).
	lx0, ly0, ok := kit.GraphNodeSocketPos(editor, value, false, 0)
	check("value output socket exists", ok)
	lx1, ly1, ok := kit.GraphNodeSocketPos(editor, math, true, 0)
	check("math input socket exists", ok)
	linkX, linkY := int((lx0+lx1)/2), int((ly0+ly1)/2)
	linkOK := false
	for y := linkY - 3; y <= linkY+3 && !linkOK; y++ {
		for x := linkX - 3; x <= linkX+3; x++ {
			p := px(r, x, y)
			rr, gg, bb := int((p>>16)&255), int((p>>8)&255), int(p&255)
			if rr > 175 && rr < 235 && closeTo(rr, gg, 4) && closeTo(rr, bb, 4) {
				linkOK = true
				break
			}
		}
	}
	check("link draws its brightened float color", linkOK)
	fmt.Printf("  link midpoint=%d,%d pixel=%06x\n", linkX, linkY, px(r, linkX, linkY))

	// the grid background away from every node.
	bgOK := 0
	for y := H - 8; y < H-2; y++ {
		for x := W - 8; x < W-2; x++ {
			if near(px(r, x, y), theme.NodeBack, 30) {
				bgOK++
			}
		}
	}
	check("editor background and grid draw", bgOK >= 9)

	// the node titles draw ink over their headers.
	ink := 0
	for y := int(vy) + 2; y < int(vy+20); y++ {
		for x := int(vx) + 10; x < int(vx+vw)-4; x++ {
			if !near(px(r, x, y), [4]uint8{byte(value.Color[0] * 255),
				byte(value.Color[1] * 255), byte(value.Color[2] * 255)}, 6) {
				ink++
			}
		}
	}
	check("node title draws in the header", ink > 20)

	if *dump != "" {
		dumpPNG(win, *dump)
	}

	// a wheel zoom over the canvas exercises the live input path.
	before := kit.GetNum(editor, "zoom")
	ctx.Wheel(W/2, H/2, 1, 0)
	win.RenderNow()
	after := kit.GetNum(editor, "zoom")
	check("wheel zooms the live canvas", after > before)
	kit.SetNum(editor, "zoom", zoom) // back to the captured view
	win.RenderNow()

	if *timeout > 0 {
		win.RunFor(*timeout)
	} else {
		win.Run()
	}
	fmt.Printf("live frames=%d links=%d zoom=%.3f\n",
		win.Frames(), len(kit.NodeEditorLinks(editor)), kit.GetNum(editor, "zoom"))
}
