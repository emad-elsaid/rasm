// SPDX-License-Identifier: GPL-3.0-or-later

// Command nodedemo shows a panned and zoomed graph of four linked nodes in X11.
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/cmd/internal/demoutil"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/swatch"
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

func graphNode(title string, color string, x, y float32, items []string) *graphnode.GraphNode {
	n := rasm.Init(&graphnode.GraphNode{})

	n.Label = title
	n.Color = hexColor(color)

	n.Items = append([]string(nil), items...)
	n.SetPos(float64(x), float64(y))
	n.SetWidth(150)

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

	editor := rasm.Init(&nodeeditor.NodeEditor{})
	ctx := rasm.NewContext(editor)

	ctx.SetAnimations(false)

	value, math, rgb := buildGraph(editor)

	if !host.Supported() {
		log.Fatal("no X11 display (set DISPLAY)")
	}

	win, err := host.NewWindow("Rasm node editor", ctx, winW, winH)
	if err != nil {
		log.Fatal("cannot open an X11 window")
	}
	defer win.Free()

	win.SetCallbacks(rasm.WindowCallbacks{
		OnClose: func(any, rasm.HostWindow) bool { return true },
	})
	win.Show()

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	W, H := win.Size()
	fmt.Printf("window=0x%x raster=%dx%d scale=%.2f unit=%d\n",
		demoutil.Handle(win), W, H, win.Renderer().Scale(), win.Renderer().Unit())

	r := win.Raster()

	checkGraph(editor)
	checkNodes(editor, value, math, rgb, r)
	checkLink(editor, value, math, r)
	checkCanvas(editor, value, r, W, H)

	if *dump != "" {
		demoutil.DumpPNG(win, *dump)
	}

	checkZoom(win, ctx, editor, W, H)

	if err := win.RunFor(*timeout); err != nil {
		log.Print(err)
	}

	fmt.Printf("live frames=%d links=%d zoom=%.3f\n",
		win.Frames(), len(nodeeditor.NodeLinks(editor)), editor.Zoom())
}

func checkZoom(win rasm.HostWindow, ctx *rasm.Context, editor *nodeeditor.NodeEditor, width, height int) {
	before := editor.Zoom()

	ctx.Wheel(width/2, height/2, 1, 0)

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}

	after := editor.Zoom()
	demoutil.Check("wheel zooms the live canvas", after > before)
	editor.SetZoom(before) // back to the captured view

	if err := win.RenderNow(); err != nil {
		log.Print(err)
	}
}

func buildGraph(editor *nodeeditor.NodeEditor) (valueNode, addNode, colorNode *graphnode.GraphNode) {
	value := graphNode("Value", "#83314a", 10, 30, []string{
		"o||float",
	})
	value.Add(rasm.Init(&number.Number{Precision: 3}))

	math := graphNode("Add", "#246283", 230, 20, []string{
		"o|Value|float",
		"i|Value|float|0.500",
		"i|Value|float|1.250",
	})
	op := rasm.Init(&dropdown.Dropdown{Items: []string{"Add", "Multiply"}, Initial: "Add", OnChange: math.SetLabel})
	math.Add(
		rasm.Init(&column.Column{Content: []rasm.Widget{op, rasm.Init(&checkbox.Checkbox{Label: "Clamp", Value: 1})}}),
	)

	rgb := graphNode("Color", "#83314a", 40, 200, []string{
		"o||color",
	})
	rgb.Add(rasm.Init(&swatch.Swatch{Color: colors.Color{.735, .735, .735, 1}}))

	shader := graphNode("Principled", "#2b652b", 470, 160, []string{
		"o|BSDF|shader",
		"i|Base Color|color|",
		"i|Metallic|float|0.500",
		"i|Roughness|float|0.500",
	})

	for _, n := range []*graphnode.GraphNode{value, math, rgb, shader} {
		editor.Add(n)
	}

	nodeeditor.SetNodeEditorLinks(editor, []nodeeditor.NodeLink{
		{From: value, Out: 0, To: math, In: 0},
		{From: math, Out: 0, To: shader, In: 1},
		{From: rgb, Out: 0, To: shader, In: 0},
	})

	// one selected, one active and selected, panned and zoomed in.
	math.SetSelected(true)
	math.SetActive(true)
	rgb.SetSelected(true)
	editor.SetZoom(1.16)
	editor.SetPan(32, 18)

	return value, math, rgb
}

func checkGraph(editor *nodeeditor.NodeEditor) {
	zoom := editor.Zoom()
	panx, pany := editor.Pan()
	demoutil.Check("view is panned and zoomed", scalar.AbsInt(int(zoom*1000)-1160) <= 2 &&
		scalar.AbsInt(int(panx)-32) <= 1 && scalar.AbsInt(int(pany)-18) <= 1)
	demoutil.Check("three links are stored", len(nodeeditor.NodeLinks(editor)) == 3)

	selected, active := 0, 0

	for _, n := range nodeeditor.Nodes(editor) {
		if n.IsSelected() {
			selected++
		}

		if n.Active() {
			active++
		}
	}

	demoutil.Check("one selected and one active", selected == 2 && active == 1)
}

func checkNodes(editor *nodeeditor.NodeEditor, value, math, rgb *graphnode.GraphNode, r *gpu.Raster) {
	theme := editor.Ctx().ThemeSnapshot()
	// every node header carries its class color.
	headers := true

	for _, n := range nodeeditor.Nodes(editor) {
		if n == nil {
			headers = false

			break
		}

		hx, hy, hw, _ := graphnode.ScreenRect(editor, n)
		got := demoutil.Px(r, int(hx+hw-10), int(hy+8))

		if !demoutil.Near(got, colorBytes(n.Color), 3) {
			headers = false
		}
	}

	demoutil.Check("node headers use their class colors", headers)

	// Sample the margin beside the Value field.
	vx, vy, vw, vh := graphnode.ScreenRect(editor, value)
	body := demoutil.Px(r, int(vx+6), int(vy+vh-10))
	demoutil.Check("node body is the node-body color", demoutil.Near(body, theme.NodeBody, 2))
	fmt.Printf("  body=%06x want=%06x rect=%.0f,%.0f,%.0f,%.0f\n",
		body, demoutil.ARGB(theme.NodeBody), vx, vy, vw, vh)

	// selected-only node: orange outline.
	rx, ry, _, rh := graphnode.ScreenRect(editor, rgb)
	orange := edgeHas(r, rx, ry, rh, func(p uint32) bool {
		rr, gg, bb := int((p>>16)&255), int((p>>8)&255), int(p&255)

		return rr > 180 && gg > 45 && gg < 120 && bb < 55
	})
	demoutil.Check("selected node has the select outline", orange)

	// active node: the white active outline.
	mx, my, _, mh := graphnode.ScreenRect(editor, math)
	white := edgeHas(r, mx, my, mh, func(p uint32) bool {
		rr, gg, bb := int((p>>16)&255), int((p>>8)&255), int(p&255)

		return rr > 160 && gg > 160 && bb > 160 && scalar.AbsInt(rr-gg) <= 6 && scalar.AbsInt(rr-bb) <= 6
	})
	demoutil.Check("active node has the active outline", white)
}

func checkLink(editor *nodeeditor.NodeEditor, value, math *graphnode.GraphNode, r *gpu.Raster) {
	lx0, ly0, ok := graphnode.SocketPos(editor, value, false, 0)
	demoutil.Check("value output socket exists", ok)

	lx1, ly1, ok := graphnode.SocketPos(editor, math, true, 0)
	demoutil.Check("math input socket exists", ok)

	linkX, linkY := int((lx0+lx1)/2), int((ly0+ly1)/2)

	linkOK := false
	for y := linkY - 3; y <= linkY+3 && !linkOK; y++ {
		for x := linkX - 3; x <= linkX+3; x++ {
			p := demoutil.Px(r, x, y)
			rr, gg, bb := int((p>>16)&255), int((p>>8)&255), int(p&255)

			if rr > 175 && rr < 235 && scalar.AbsInt(rr-gg) <= 4 && scalar.AbsInt(rr-bb) <= 4 {
				linkOK = true

				break
			}
		}
	}

	demoutil.Check("link draws its brightened float color", linkOK)
	fmt.Printf("  link midpoint=%d,%d pixel=%06x\n", linkX, linkY, demoutil.Px(r, linkX, linkY))
}

func checkCanvas(editor *nodeeditor.NodeEditor, value *graphnode.GraphNode, r *gpu.Raster, width, height int) {
	theme := editor.Ctx().ThemeSnapshot()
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

	vx, vy, vw, _ := graphnode.ScreenRect(editor, value)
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
