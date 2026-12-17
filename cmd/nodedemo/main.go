// Node editor demo: four nodes with sockets, controls and links, one
// selected and one active, panned and zoomed, on a real X11 window.
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/emad-elsaid/bui-go/cmd/internal/demoutil"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"
	"github.com/emad-elsaid/bui-go/ui"
	"github.com/emad-elsaid/bui-go/ui/core"
	"github.com/emad-elsaid/bui-go/ui/widgets"
)

func colorBytes(c [4]float32) [4]uint8 {
	var o [4]uint8
	for i := range 3 {
		o[i] = uint8(c[i]*255 + 0.5)
	}
	o[3] = 255

	return o
}

func hexColor(s string) [4]float32 {
	if len(s) > 0 && s[0] == '#' {
		s = s[1:]
	}
	var c [4]float32
	c[3] = 1

	for i := range 3 {
		var v int
		_, _ = fmt.Sscanf(s[i*2:i*2+2], "%02x", &v)
		c[i] = float32(v) / 255
	}

	return c
}

func graphNode(title string, color string, x, y float32, items []string) *kit.Node {
	n := nodeedit.NewGraphNode().BaseWidget()
	n.Label = title
	n.Color = hexColor(color)
	n.Items.V = append([]string(nil), items...)
	nodeedit.GraphNodeSetPos(n, float64(x), float64(y))
	nodeedit.GraphNodeSetWidth(n, 150)

	return n
}

// edgeHas scans a node's straight left edge for a color.
func edgeHas(r *gpu.Raster, x, y, h float32, test func(uint32) bool) bool {
	x0, y0, y1 := int(x), int(y)+10, int(y+h)-10
	for yy := y0; yy < y1; yy++ {
		for xx := x0 - 3; xx <= x0+3; xx++ {
			if test(demoutil.Px(r, xx, yy)) {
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
	editor := nodeedit.NewNodeEditor().BaseWidget()
	ctx := kit.NewContext(editor)
	kit.SetAnimations(false)

	value, math, rgb := buildGraph(editor)

	if !host.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}
	win, err := host.NewWindow("BUI Go node editor", ctx, winW, winH)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()
	win.SetCallbacks(kit.WindowCallbacks{
		OnClose: func(any, kit.HostWindow) bool { return true },
	})
	win.Show()
	win.RenderNow()

	W, H := win.GetSize()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		win.Handle(), W, H, kit.Scale(), kit.Unit())

	r := win.Raster()
	checkGraph(editor)
	checkNodes(editor, value, math, rgb, r)
	checkLink(editor, value, math, r)
	checkCanvas(editor, value, r, W, H)

	if *dump != "" {
		demoutil.DumpPNG(win, *dump)
	}

	// a wheel zoom over the canvas exercises the live input path.
	before := nodeedit.NodeEditorZoom(editor)
	ctx.Wheel(W/2, H/2, 1, 0)
	win.RenderNow()
	after := nodeedit.NodeEditorZoom(editor)
	demoutil.Check("wheel zooms the live canvas", after > before)
	nodeedit.NodeEditorSetZoom(editor, before) // back to the captured view
	win.RenderNow()

	if *timeout > 0 {
		win.RunFor(*timeout)
	} else {
		win.Run()
	}
	fmt.Printf("live frames=%d links=%d zoom=%.3f\n",
		win.Frames(), len(nodeedit.NodeEditorLinks(editor)), nodeedit.NodeEditorZoom(editor))
}

func buildGraph(editor *kit.Node) (*kit.Node, *kit.Node, *kit.Node) {
	value := graphNode("Value", "#83314a", 10, 30, []string{
		"o||float",
	})
	value.Add(widgets.NumberField("", 0, widgets.NumberOpts{Precision: new(3)}))
	math := graphNode("Add", "#246283", 230, 20, []string{
		"o|Value|float",
		"i|Value|float|0.500",
		"i|Value|float|1.250",
	})
	op := widgets.Dropdown("", []string{"Add", "Multiply"}, "Add", widgets.DropdownOpts{
		OnChange: math.SetLabel,
	})
	math.Add(ui.Column(op, widgets.Checkbox("Clamp", true)))
	rgb := graphNode("Color", "#83314a", 40, 200, []string{
		"o||color",
	})
	rgb.Add(widgets.ColorSwatch("", core.Color{.735, .735, .735, 1}))
	shader := graphNode("Principled", "#2b652b", 470, 160, []string{
		"o|BSDF|shader",
		"i|Base Color|color|",
		"i|Metallic|float|0.500",
		"i|Roughness|float|0.500",
	})

	for _, n := range []*kit.Node{value, math, rgb, shader} {
		editor.Add(n)
	}
	nodeedit.NodeEditorSetLinks(editor, []nodeedit.Link{
		{From: 0, Out: 0, To: 1, In: 0},
		{From: 1, Out: 0, To: 3, In: 1},
		{From: 2, Out: 0, To: 3, In: 0},
	})

	// one selected, one active and selected, panned and zoomed in.
	nodeedit.GraphNodeSetSelected(math, true)
	nodeedit.NodeEditorSetActive(math, true)
	nodeedit.GraphNodeSetSelected(rgb, true)
	nodeedit.NodeEditorSetZoom(editor, 1.16)
	nodeedit.NodeEditorSetPan(editor, 32, 18)

	return value, math, rgb
}

func checkGraph(editor *kit.Node) {
	zoom := nodeedit.NodeEditorZoom(editor)
	panx, pany := nodeedit.NodeEditorPan(editor)
	demoutil.Check("view is panned and zoomed", kit.AbsInt(int(zoom*1000)-1160) <= 2 &&
		kit.AbsInt(int(panx)-32) <= 1 && kit.AbsInt(int(pany)-18) <= 1)
	demoutil.Check("three links are stored", len(nodeedit.NodeEditorLinks(editor)) == 3)

	selected, active := 0, 0

	for _, n := range editor.Kids {
		if nodeedit.GraphNodeSelected(n) {
			selected++
		}
		if nodeedit.GraphNodeActive(n) {
			active++
		}
	}
	demoutil.Check("one selected and one active", selected == 2 && active == 1)
}

func checkNodes(editor, value, math, rgb *kit.Node, r *gpu.Raster) {
	theme := kit.ActiveTheme()
	// every node header carries its class color.
	headers := true

	for _, n := range editor.Kids {
		hx, hy, hw, _ := nodeedit.GraphNodeScreenRect(editor, n)
		got := demoutil.Px(r, int(hx+hw-10), int(hy+8))
		if !demoutil.Near(got, colorBytes(n.Color), 3) {
			headers = false
		}
	}
	demoutil.Check("node headers use their class colors", headers)

	// Sample the margin beside the Value field.
	vx, vy, vw, vh := nodeedit.GraphNodeScreenRect(editor, value)
	body := demoutil.Px(r, int(vx+6), int(vy+vh-10))
	demoutil.Check("node body is the node-body color", demoutil.Near(body, theme.NodeBody, 2))
	fmt.Printf("  body=%06x want=%06x rect=%.0f,%.0f,%.0f,%.0f\n",
		body, demoutil.ARGB(theme.NodeBody), vx, vy, vw, vh)

	// selected-only node: orange outline.
	rx, ry, _, rh := nodeedit.GraphNodeScreenRect(editor, rgb)
	orange := edgeHas(r, rx, ry, rh, func(p uint32) bool {
		rr, gg, bb := int((p>>16)&255), int((p>>8)&255), int(p&255)

		return rr > 180 && gg > 45 && gg < 120 && bb < 55
	})
	demoutil.Check("selected node has the select outline", orange)

	// active node: the white active outline.
	mx, my, _, mh := nodeedit.GraphNodeScreenRect(editor, math)
	white := edgeHas(r, mx, my, mh, func(p uint32) bool {
		rr, gg, bb := int((p>>16)&255), int((p>>8)&255), int(p&255)

		return rr > 160 && gg > 160 && bb > 160 && kit.AbsInt(rr-gg) <= 6 && kit.AbsInt(rr-bb) <= 6
	})
	demoutil.Check("active node has the active outline", white)
}

func checkLink(editor, value, math *kit.Node, r *gpu.Raster) {
	lx0, ly0, ok := nodeedit.GraphNodeSocketPos(editor, value, false, 0)
	demoutil.Check("value output socket exists", ok)
	lx1, ly1, ok := nodeedit.GraphNodeSocketPos(editor, math, true, 0)
	demoutil.Check("math input socket exists", ok)
	linkX, linkY := int((lx0+lx1)/2), int((ly0+ly1)/2)

	linkOK := false
	for y := linkY - 3; y <= linkY+3 && !linkOK; y++ {
		for x := linkX - 3; x <= linkX+3; x++ {
			p := demoutil.Px(r, x, y)
			rr, gg, bb := int((p>>16)&255), int((p>>8)&255), int(p&255)
			if rr > 175 && rr < 235 && kit.AbsInt(rr-gg) <= 4 && kit.AbsInt(rr-bb) <= 4 {
				linkOK = true
				break
			}
		}
	}
	demoutil.Check("link draws its brightened float color", linkOK)
	fmt.Printf("  link midpoint=%d,%d pixel=%06x\n", linkX, linkY, demoutil.Px(r, linkX, linkY))
}

func checkCanvas(editor, value *kit.Node, r *gpu.Raster, width, height int) {
	theme := kit.ActiveTheme()
	// the grid background away from every node.
	bgOK := 0

	for y := height - 8; y < height-2; y++ {
		for x := width - 8; x < width-2; x++ {
			if demoutil.Near(demoutil.Px(r, x, y), theme.NodeBack, 30) {
				bgOK++
			}
		}
	}
	demoutil.Check("editor background and grid draw", bgOK >= 9)

	vx, vy, vw, _ := nodeedit.GraphNodeScreenRect(editor, value)
	// the node titles draw ink over their headers.
	ink := 0

	for y := int(vy) + 2; y < int(vy+20); y++ {
		for x := int(vx) + 10; x < int(vx+vw)-4; x++ {
			if !demoutil.Near(demoutil.Px(r, x, y), [4]uint8{
				byte(value.Color[0] * 255),
				byte(value.Color[1] * 255), byte(value.Color[2] * 255),
			}, 6) {
				ink++
			}
		}
	}
	demoutil.Check("node title draws in the header", ink > 20)
}
