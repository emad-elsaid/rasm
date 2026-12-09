// The node editor: a View2D canvas of nodes, sockets and links.
// Faithful port of kit/intern/kit_nodes.c (Blender's space_node,
// node_draw.cc, drawnode.cc, node_select.cc and view2d_ops.cc).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
)

// node_intern.hh metrics, in units of U.widget_unit = 20 at scale 1.
const (
	nodeDY           = 20.0
	nodeDYS          = 10.0
	nodeItemSpacingY = 2.0
	nodeSockSize     = 5.0
	basisRad         = 4.0
	nodeLinkResol    = 12
	noodleCurving    = 4.0
	maxCut           = 256
	maxLinks         = 1024
)

// Node change event kinds (EV_*).
const (
	evMoved    = 1
	evSelect   = 2
	evValue    = 3
	evCollapse = 4
	evControl  = 5
	evLinks    = 10
	evDelete   = 11
)

// gestureMagnify is BK_GESTURE_MAGNIFY (the touch port has no constant yet).
const gestureMagnify = 1

// gnode is GNode: a graph node's position, width and state.
type gnode struct {
	x, y, width float32 // Blender units (node.location, node.width), y down
	collapsed   bool
	active      bool
}

// editMode is Mode.
type editMode int

const (
	modeNone editMode = iota
	modePan
	modeZoom
	modeMove
	modeBox
	modeLink
	modeValue
	modeCut
	modeControl
)

// nodeEdit is NodeEdit: the editor's view and drag state.
type nodeEdit struct {
	zoom, panx, pany float32 // screen = n->x + pan + graph * scale * zoom
	mode             editMode
	// drag scratch
	startPanx, startPany, startZoom float32
	pressX, pressY                  int
	hit                             *Node // node pressed
	linkNode, linkSock              int   // the fixed end of a dragged link
	linkFromOutput                  bool
	// modeLink: the link the drag took off an input, put back by a cancel
	pickedFrom, pickedOut, pickedTo, pickedIn int
	valueNode, valueSock                      int
	valueStart                                float64
	ctlNode                                   *Node // the control pressed, or its menu's
	ctlK                                      int
	shift                                     bool
	cut                                       [maxCut][2]float32
	ncut                                      int
	curX, curY                                int
}

// Sock is one parsed socket from a node's items.
type Sock struct {
	Input bool
	Name  string
	Type  string
	Value string
	Item  int // index in items
}

// socket type constants for Ctl.parse; Ctl is one parsed control.
const (
	ctlButton = iota
	ctlCheck
	ctlMenu
)

// Ctl is one parsed node control (b|Label, c|Label|0, d|Label|i|A;B).
type Ctl struct {
	Kind  int
	Label string
	Value int    // checkbox 0/1; dropdown the chosen option
	Opts  string // dropdown "Option;Option"
	Item  int    // index in items
}

// Link is one graph link: from node index and output to node and input.
type Link struct {
	From, Out, To, In int
}

// gn is the graph-node data of n.
func gn(n *Node) *gnode { return n.Ext.(*gnode) }

// ed is the editor's data of n.
func ed(n *Node) *nodeEdit { return n.Ext.(*nodeEdit) }

// scaleOf is scale_of: screen pixels per graph unit.
func scaleOf(editor *Node) float32 { return scaleFac * ed(editor).zoom }

// sx is a graph x to screen x.
func sx(editor *Node, gx float32) float32 {
	return float32(editor.X) + ed(editor).panx + gx*scaleOf(editor)
}

// sy is a graph y to screen y.
func sy(editor *Node, gy float32) float32 {
	return float32(editor.Y) + ed(editor).pany + gy*scaleOf(editor)
}

// gxOf is gx_of.
func gxOf(editor *Node, x float32) float32 {
	return (x - float32(editor.X) - ed(editor).panx) / scaleOf(editor)
}

// gyOf is gy_of.
func gyOf(editor *Node, y float32) float32 {
	return (y - float32(editor.Y) - ed(editor).pany) / scaleOf(editor)
}

// clipText is snprintf(field, size, "%.*s", len, p).
func clipText(s string, size int) string {
	if len(s) > size {
		return s[:size]
	}
	return s
}

// sockParse parses "i|Name|type|value" or "o|Name|type".
func sockParse(s string) (Sock, bool) {
	var r Sock
	if len(s) < 2 || (s[0] != 'i' && s[0] != 'o') || s[1] != '|' {
		return r, false
	}
	r.Input = s[0] == 'i'
	p := s[2:]
	fields := [3]*string{&r.Name, &r.Type, &r.Value}
	sizes := [3]int{63, 23, 31}
	for f := 0; f < 3 && p != ""; f++ {
		end := strings.IndexByte(p, '|')
		piece := p
		if end >= 0 {
			piece = p[:end]
			p = p[end+1:]
		} else {
			p = ""
		}
		*fields[f] = clipText(piece, sizes[f])
		if end < 0 {
			break
		}
	}
	return r, true
}

// sockGet is the k-th output/input of a node.
func sockGet(node *Node, input bool, k int) (Sock, bool) {
	count := 0
	for i, s := range node.Items.V {
		so, ok := sockParse(s)
		if ok && so.Input == input {
			if count == k {
				so.Item = i
				return so, true
			}
			count++
		}
	}
	return Sock{}, false
}

// sockCount is sock_count.
func sockCount(node *Node, input bool) int {
	count := 0
	for _, s := range node.Items.V {
		if so, ok := sockParse(s); ok && so.Input == input {
			count++
		}
	}
	return count
}

// ctlParse parses a control item.
func ctlParse(s string) (Ctl, bool) {
	var r Ctl
	if len(s) < 2 || s[1] != '|' || (s[0] != 'b' && s[0] != 'c' && s[0] != 'd') {
		return r, false
	}
	switch s[0] {
	case 'b':
		r.Kind = ctlButton
	case 'c':
		r.Kind = ctlCheck
	default:
		r.Kind = ctlMenu
	}
	p := s[2:]
	end := strings.IndexByte(p, '|')
	label := p
	if end >= 0 {
		label = p[:end]
	}
	r.Label = clipText(label, 63)
	if r.Kind != ctlButton && end >= 0 {
		rest := p[end+1:]
		r.Value = cAtoi(rest)
		if o := strings.IndexByte(rest, '|'); r.Kind == ctlMenu && o >= 0 {
			r.Opts = clipText(rest[o+1:], 255)
		}
	}
	return r, true
}

// ctlGet is ctl_get.
func ctlGet(node *Node, k int) (Ctl, bool) {
	count := 0
	for i, s := range node.Items.V {
		c, ok := ctlParse(s)
		if ok {
			if count == k {
				c.Item = i
				return c, true
			}
			count++
		}
	}
	return Ctl{}, false
}

// ctlCount is ctl_count.
func ctlCount(node *Node) int {
	count := 0
	for _, s := range node.Items.V {
		if _, ok := ctlParse(s); ok {
			count++
		}
	}
	return count
}

// ctlOption is the k-th option of a dropdown; false past the end.
func ctlOption(c *Ctl, k int) (string, bool) {
	if c.Opts == "" {
		return "", k == 0
	}
	parts := strings.Split(c.Opts, ";")
	if strings.HasSuffix(c.Opts, ";") {
		parts = parts[:len(parts)-1]
	}
	if k < 0 || k >= len(parts) {
		return "", false
	}
	return parts[k], true
}

// socketColor is std_node_socket_colors (node_socket.cc), Blender 4.x / 5.x.
func socketColor(typ string) [4]float32 {
	colors := []struct {
		name string
		rgb  uint32
	}{
		{"float", 0xa1a1a1}, {"value", 0xa1a1a1}, {"int", 0x598c5c},
		{"bool", 0xcca6d6}, {"boolean", 0xcca6d6}, {"vector", 0x6363c7},
		{"color", 0xc7c729}, {"rgba", 0xc7c729}, {"shader", 0x63c763},
		{"geometry", 0x00d6a3}, {"string", 0x70b2ff}, {"object", 0xed9e5c},
		{"image", 0x633863}, {"collection", 0xf5f5f5}, {"texture", 0x9e4fa3},
		{"material", 0xeb7582}, {"rotation", 0xa663c7}, {"menu", 0x666666},
		{"matrix", 0xb83385}, {"bundle", 0x4d8080}, {"closure", 0x7d7d3a},
		{"int_vector", 0x5c789c}, {"font", 0x635742}, {"sound", 0x635742},
	}
	rgb := uint32(0xa1a1a1)
	for _, c := range colors {
		if c.name == typ {
			rgb = c.rgb
		}
	}
	return [4]float32{
		float32((rgb>>16)&255) / 255,
		float32((rgb>>8)&255) / 255,
		float32(rgb&255) / 255,
		1,
	}
}

// linksGet is links_get.
func linksGet(editor *Node) []Link {
	out := make([]Link, 0, len(editor.Items.V))
	for _, s := range editor.Items.V {
		var l Link
		if n, _ := fmt.Sscanf(s, "%d %d %d %d", &l.From, &l.Out, &l.To, &l.In); n == 4 &&
			l.From >= 0 && l.To >= 0 && l.From < len(editor.Kids) && l.To < len(editor.Kids) {
			if len(out) == maxLinks {
				break
			}
			out = append(out, l)
		}
	}
	return out
}

// linksSetEx is links_set_ex.
func linksSetEx(editor *Node, links []Link, notify bool) {
	out := make([]string, len(links))
	for i, l := range links {
		out[i] = fmt.Sprintf("%d %d %d %d", l.From, l.Out, l.To, l.In)
	}
	editor.Items.V = out
	invalidate(editor)
	if notify {
		emit(editor, EvChange, nil, evLinks, float64(len(links)))
	}
}

// linksSet is links_set.
func linksSet(editor *Node, links []Link) { linksSetEx(editor, links, true) }

// NodeEditorLinks returns the editor's valid links (links_get).
func NodeEditorLinks(editor *Node) []Link { return linksGet(editor) }

// NodeEditorSetLinks replaces the editor's links and notifies (links_set).
func NodeEditorSetLinks(editor *Node, links []Link) { linksSet(editor, links) }

// inputLinked is input_linked.
func inputLinked(editor *Node, node, in int) (Link, bool) {
	for _, l := range linksGet(editor) {
		if l.To == node && l.In == in {
			return l, true
		}
	}
	return Link{}, false
}

// ctlBlock is the controls' block height (node_update_basis_buttons).
func ctlBlock(node *Node) float32 {
	n := ctlCount(node)
	if n == 0 {
		return 0
	}
	return nodeDYS/2 + float32(n)*(nodeDY+nodeItemSpacingY)
}

// nodeHeight is node_height.
func nodeHeight(node *Node) float32 {
	if gn(node).collapsed {
		return nodeDY
	}
	rows := sockCount(node, false) + sockCount(node, true)
	return nodeDY + nodeDYS/2 + float32(rows)*(nodeDY+nodeItemSpacingY) +
		ctlBlock(node) + nodeDYS/2
}

// ctlY is the row center of a control.
func ctlY(node *Node, k int) float32 {
	g := gn(node)
	return g.y + nodeDY + nodeDYS/2 +
		float32(sockCount(node, false))*(nodeDY+nodeItemSpacingY) +
		nodeDYS/4 + float32(k)*(nodeDY+nodeItemSpacingY) + nodeDY*0.5
}

// socketY is the row center of a socket (outputs first, then inputs).
func socketY(node *Node, input bool, k int) float32 {
	g := gn(node)
	if g.collapsed {
		return g.y + nodeDY*0.5
	}
	row := k
	if input {
		row += sockCount(node, false)
	}
	var extra float32
	if input {
		extra = ctlBlock(node)
	}
	return g.y + nodeDY + nodeDYS/2 + float32(row)*(nodeDY+nodeItemSpacingY) +
		extra + nodeDY*0.5
}

// socketX is socket_x.
func socketX(node *Node, input bool) float32 {
	if input {
		return gn(node).x
	}
	return gn(node).x + gn(node).width
}

// GraphNodeSocketPos is the screen position of a node's k-th socket.
func GraphNodeSocketPos(editor, node *Node, input bool, k int) (x, y float32, ok bool) {
	if node == nil || node.Parent != editor {
		return 0, 0, false
	}
	if _, ok := sockGet(node, input, k); !ok {
		return 0, 0, false
	}
	return sx(editor, socketX(node, input)), sy(editor, socketY(node, input, k)), true
}

// GraphNodeScreenRect is where the editor draws a node's body, in screen pixels.
func GraphNodeScreenRect(editor, node *Node) (x, y, w, h float32) {
	if node == nil || node.Parent != editor {
		return 0, 0, 0, 0
	}
	g := gn(node)
	s := scaleOf(editor)
	return sx(editor, g.x), sy(editor, g.y), g.width * s, nodeHeight(node) * s
}

// -- graph node class -------------------------------------------------

func gnodeInit(n *Node) {
	n.Ext = &gnode{width: 140} // the default node width
	n.Color = [4]float32{0.18, 0.18, 0.18, 1}
}

func gnodeFree(n *Node) { n.Ext = nil }

func gnodeSetNum(n *Node, key string, v float64) bool {
	g := gn(n)
	switch key {
	case "nx":
		g.x = float32(v)
	case "ny":
		g.y = float32(v)
	case "nwidth":
		g.width = float32(maxf(40, float32(v)))
	case "collapsed":
		g.collapsed = v != 0
	case "selected":
		if v != 0 {
			n.Flags |= NFSelected
		} else {
			n.Flags &^= NFSelected
		}
	case "active":
		g.active = v != 0
	default:
		return false
	}
	if n.Parent != nil {
		invalidate(n.Parent)
	}
	return true
}

func gnodeGetNum(n *Node, key string) (float64, bool) {
	g := gn(n)
	switch key {
	case "nx":
		return float64(g.x), true
	case "ny":
		return float64(g.y), true
	case "nwidth":
		return float64(g.width), true
	case "collapsed":
		return boolNum(g.collapsed), true
	case "selected":
		return boolNum(n.Flags&NFSelected != 0), true
	case "active":
		return boolNum(g.active), true
	}
	return 0, false
}

func boolNum(on bool) float64 {
	if on {
		return 1
	}
	return 0
}

func (rd *Renderer) gnodeMeasure(n *Node) (int, int) { return 0, 0 }

// -- drawing (node_draw.cc) -------------------------------------------

// drawGrid is view2d_dot_grid_draw (view2d.cc).
func (rd *Renderer) drawGrid(editor *Node) {
	const gridSubdivisions = 3 // space_node.grid_levels
	c := RGBA(rd.Theme.NodeGrid)
	d := ed(editor)
	zoom := maxf(1e-4, d.zoom)
	px := Px()
	minPointSize := 2 * px
	maxPointSize := 1.5 * minPointSize
	viewLevel := float32(math.Log(float64(nodeDY*scaleFac/zoom))) / float32(math.Log(5))
	largest := int(viewLevel)
	for levelOffset := 0; levelOffset <= gridSubdivisions; levelOffset++ {
		level := largest - levelOffset
		if level < 0 {
			break
		}
		levelScale := float32(math.Pow(5, float64(level)))
		precise := minPointSize * levelScale * zoom
		drawn := ceil(clampf(precise, minPointSize, maxPointSize))
		offset := (drawn/2 - px) * zoom
		alpha := (precise / drawn) * (precise / drawn)
		const alphaCutoff = 0.01
		if alpha < alphaCutoff {
			break
		}
		alphaClamped := clampf((1+alphaCutoff)*alpha-alphaCutoff, 0, 1)
		fade := float32(1)
		if levelOffset == gridSubdivisions {
			fade = 1 - (viewLevel - floorf(viewLevel))
		}
		dc := [4]float32{c[0], c[1], c[2], alphaClamped * fade}
		step := nodeDY * levelScale * scaleOf(editor)
		if step < 1 {
			continue
		}
		ox := float32(math.Mod(float64(d.panx), float64(step)))
		oy := float32(math.Mod(float64(d.pany), float64(step)))
		for y := float32(editor.Y) + oy - step; y < float32(editor.Y+editor.H)+step; y += step {
			for x := float32(editor.X) + ox - step; x < float32(editor.X+editor.W)+step; x += step {
				if x >= float32(editor.X) && y >= float32(editor.Y) {
					rd.R.Circle(x+offset, y-offset, drawn*0.5, 0, dc)
				}
			}
		}
	}
}

// bezierPoints is calculate_inner_link_bezier_points + evaluation.
func bezierPoints(x0, y0, x3, y3 float32) [][2]float32 {
	const n = nodeLinkResol * 2
	distX := fAbs(x0 - x3)
	distY := fAbs(y0 - y3)
	slope := float32(0)
	if distX != 0 {
		slope = distY / distX
	}
	clampFactor := fminf(1, slope*(4.5-0.25*noodleCurving))
	dist := noodleCurving * 0.10 * distX * clampFactor
	x1, x2 := x0+dist, x3-dist
	pts := make([][2]float32, n+1)
	for i := 0; i <= n; i++ {
		t := float32(i) / n
		it := 1 - t
		a := it * it * it
		b := 3 * it * it * t
		cc := 3 * it * t * t
		dd := t * t * t
		pts[i][0] = a*x0 + b*x1 + cc*x2 + dd*x3
		pts[i][1] = a*y0 + b*y0 + cc*y3 + dd*y3
	}
	return pts
}

// drawNoodle draws one link (node_draw_link).
func (rd *Renderer) drawNoodle(x0, y0, x3, y3 float32, color [4]float32, hi bool, zoom float32) {
	const n = nodeLinkResol * 2
	pts := bezierPoints(x0, y0, x3, y3)
	linkW := 2.5 * maxf(scaleFac*zoom, 1)
	th := 2 * linkW * 0.65
	outlineW := 2 * linkW
	wire := RGBA(rd.Theme.NodeWire)
	inner := color
	if hi { // edge_select: links of selected nodes brighten
		for k := 0; k < 3; k++ {
			inner[k] = inner[k] + (1-inner[k])*0.5
		}
	}
	for i := 0; i < n; i++ {
		rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], outlineW, wire)
	}
	for i := 0; i < n; i++ {
		rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], th, inner)
	}
}

// drawSocket draws one socket.
func (rd *Renderer) drawSocket(x, y float32, typ string, s float32) {
	o := RGBA(rd.Theme.NodeWire)
	o[3] = 1
	c := socketColor(typ)
	r := float32(nodeSockSize) * s
	rd.R.Circle(x, y, r+maxf(1, scaleFac), 0, o)
	rd.R.Circle(x, y, r, 0, c)
}

// drawInputField is a node's number field: a number button with the name left.
func (rd *Renderer) drawInputField(r Rect, name, value string) {
	var w WCol
	WidgetState(&w, &rd.Theme.Num, 0)
	rd.WidgetNumbut(&w, &r, 0, CnrAll)
	lr, vr := r, r
	vw := rd.TextWidth(value, false)
	lr.Xmax = int(float32(r.Xmax) - vw - float32(Pad()))
	rd.TextIn(lr, name, w.Text, AlignLeft, false)
	rd.TextIn(vr, value, w.Text, AlignRight, false)
}

// drawCtl is a node's push button, checkbox or dropdown.
func (rd *Renderer) drawCtl(r Rect, c *Ctl, pressed bool) {
	st := 0
	if pressed {
		st = STSelect
	}
	var w WCol
	switch c.Kind {
	case ctlCheck:
		WidgetState(&w, &rd.Theme.Option, st|boolState(c.Value != 0, STSelect))
		rd.WidgetOptionbut(&w, &r, st|boolState(c.Value != 0, STSelect))
		rd.TextInPad(r, c.Label, w.Text, AlignLeft, false, 0)
	case ctlMenu:
		WidgetState(&w, &rd.Theme.Menu, st)
		rd.WidgetMenubut(&w, &r, st, CnrAll)
		text, _ := ctlOption(c, c.Value)
		text = clipText(text, 63) // ctl_option's char[64]
		buf := c.Label + text
		if c.Label != "" {
			buf = c.Label + ": " + text
		}
		rd.TextIn(r, buf, w.Text, AlignLeft, false)
	default:
		WidgetState(&w, &rd.Theme.Regular, st)
		rd.WidgetBut(&w, r, st, CnrAll)
		rd.TextIn(r, c.Label, w.Text, AlignCenter, false)
	}
}

func boolState(on bool, flag int) int {
	if on {
		return flag
	}
	return 0
}

// drawNode draws one graph node.
func (rd *Renderer) drawNode(editor, node *Node, index int) {
	g := gn(node)
	s := scaleOf(editor)
	x, y := sx(editor, g.x), sy(editor, g.y)
	w, h := g.width*s, nodeHeight(node)*s
	hh := float32(nodeDY) * s
	if x > float32(editor.X+editor.W) || y > float32(editor.Y+editor.H) ||
		x+w < float32(editor.X) || y+h < float32(editor.Y) {
		return
	}
	rad := float32(basisRad) * s
	selected := node.Flags&NFSelected != 0
	// node_draw_shadow
	shadow := [4]float32{0, 0, 0, 0.25}
	rd.RoundBox(x-1*s, y+1*s, w+2*s, h+2*s, rad+s, CnrAll, shadow)
	// body (TH_NODE) and header (the node class color)
	body := RGBA(rd.Theme.NodeBody)
	head := node.Color
	head[3] = 1
	rd.RoundBox(x, y, w, h, rad, CnrAll, body)
	corners := CnrTL | CnrTR
	if g.collapsed {
		corners = CnrAll
	}
	rd.RoundBox(x, y, w, hh, rad, corners, head)
	// the outline: node_outline, or select / active
	var line [4]float32
	switch {
	case g.active && selected:
		line = RGBA(rd.Theme.NodeActive)
	case selected:
		line = RGBA(rd.Theme.NodeSelected)
	default:
		line = RGBA(rd.Theme.NodeOutline)
	}
	wb := gpu.WidgetBase{
		Rect:    [4]float32{x, y, w, h},
		Rad:     rad,
		Radi:    rad - 1,
		Corners: CnrAll,
		Outline: line,
	}
	if selected {
		wb.Pixelsize = 1.5 * scaleFac
	} else {
		wb.Pixelsize = 1
	}
	rd.R.WidgetBase(&wb)

	prev := rd.TextScale
	rd.TextScale = ed(editor).zoom
	// header: the collapse arrow, then the title (node_draw_basis)
	tc := [4]uint8{230, 230, 230, 255}
	arrowX := x + 0.5*float32(Unit())*ed(editor).zoom
	icon := "RIGHTARROW"
	if !g.collapsed {
		icon = "DOWNARROW_HLT"
	}
	rd.Icon(IconsLookup(icon), arrowX, y+hh*0.5, &tc, 0.8, 0.8*float32(Unit())*ed(editor).zoom)
	if s > 0.3 {
		tr := R(int(x+1*float32(Unit())*ed(editor).zoom-float32(Pad())), int(y),
			int(w-1.2*float32(Unit())*ed(editor).zoom), int(hh))
		rd.TextIn(tr, node.Label, tc, AlignLeft, false)
	}
	// the controls, between the outputs and the inputs
	if !g.collapsed && s > 0.3 {
		m := float32(nodeDYS) * s
		count := ctlCount(node)
		for k := 0; k < count; k++ {
			c, _ := ctlGet(node, k)
			cy := sy(editor, ctlY(node, k))
			row := R(int(x+m), int(cy-hh*0.5), int(w-2*m), int(hh))
			pressed := ed(editor).mode == modeControl && ed(editor).ctlNode == node && ed(editor).ctlK == k
			rd.drawCtl(row, &c, pressed)
		}
	}
	// sockets and their rows
	for pass := 0; pass < 2; pass++ {
		input := pass == 1
		count := sockCount(node, input)
		for k := 0; k < count; k++ {
			so, _ := sockGet(node, input, k)
			cy := sy(editor, socketY(node, input, k))
			if !g.collapsed && s > 0.3 {
				m := float32(nodeDYS) * s // content margin
				row := R(int(x+m), int(cy-hh*0.5), int(w-2*m), int(hh))
				_, linked := inputLinked(editor, index, k)
				if input && so.Value != "" && !linked {
					rd.drawInputField(row, so.Name, so.Value)
				} else {
					lc := rd.Theme.Text
					align := AlignRight
					if input {
						align = AlignLeft
					}
					rd.TextInPad(row, so.Name, lc, align, false, 0)
				}
			}
			sx0 := x + w
			if input {
				sx0 = x
			}
			rd.drawSocket(sx0, cy, so.Type, s)
		}
	}
	rd.TextScale = prev
}

// linkEnds is link_ends: the two sockets' screen positions.
func linkEnds(editor *Node, l *Link) (x0, y0, x1, y1 float32) {
	a, b := editor.Kids[l.From], editor.Kids[l.To]
	x0 = sx(editor, socketX(a, false))
	y0 = sy(editor, socketY(a, false, l.Out))
	x1 = sx(editor, socketX(b, true))
	y1 = sy(editor, socketY(b, true, l.In))
	return
}

func (rd *Renderer) editorDraw(editor *Node) {
	back := RGBA(rd.Theme.NodeBack)
	rd.FillF(float32(editor.X), float32(editor.Y), float32(editor.W), float32(editor.H), back)
	rd.ClipPush(editor.X, editor.Y, editor.W, editor.H)
	rd.drawGrid(editor)
	d := ed(editor)
	// links under the nodes
	for _, l := range linksGet(editor) {
		so, ok := sockGet(editor.Kids[l.From], false, l.Out)
		if !ok {
			continue
		}
		x0, y0, x1, y1 := linkEnds(editor, &l)
		hi := (editor.Kids[l.From].Flags|editor.Kids[l.To].Flags)&NFSelected != 0
		rd.drawNoodle(x0, y0, x1, y1, socketColor(so.Type), hi, d.zoom)
	}
	for i, kid := range editor.Kids {
		if kid.Class == graphNodeClass && kid.Visible() {
			rd.drawNode(editor, kid, i)
		}
	}
	// the link being dragged (node_draw_link_dragged)
	if d.mode == modeLink {
		fixed := editor.Kids[d.linkNode]
		so, _ := sockGet(fixed, !d.linkFromOutput, d.linkSock)
		c := socketColor(so.Type)
		fx := sx(editor, socketX(fixed, !d.linkFromOutput))
		fy := sy(editor, socketY(fixed, !d.linkFromOutput, d.linkSock))
		if d.linkFromOutput {
			rd.drawNoodle(fx, fy, float32(d.curX), float32(d.curY), c, true, d.zoom)
		} else {
			rd.drawNoodle(float32(d.curX), float32(d.curY), fx, fy, c, true, d.zoom)
		}
	}
	// box select (WM_gesture_box)
	if d.mode == modeBox {
		x0 := float32(mini(d.pressX, d.curX))
		y0 := float32(mini(d.pressY, d.curY))
		bw := float32(abs(d.curX - d.pressX))
		bh := float32(abs(d.curY - d.pressY))
		fill := [4]float32{1, 1, 1, 0.05}
		edge := [4]float32{1, 1, 1, 0.6}
		rd.FillF(x0, y0, bw, bh, fill)
		rd.R.FrameRect(x0, y0, bw, bh, 1, edge)
	}
	// the cut line (WM_gesture_lines)
	if d.mode == modeCut {
		c := [4]float32{1, 1, 1, 0.7}
		for i := 0; i+1 < d.ncut; i++ {
			rd.R.Line(d.cut[i][0], d.cut[i][1], d.cut[i+1][0], d.cut[i+1][1], 1, c)
		}
	}
	rd.ClipPop()
}

// -- picking ----------------------------------------------------------

// nodeAt is the topmost node under a point (the last drawn wins).
func nodeAt(editor *Node, x, y int) int {
	gx := gxOf(editor, float32(x))
	gy := gyOf(editor, float32(y))
	for i := len(editor.Kids) - 1; i >= 0; i-- {
		g := gn(editor.Kids[i])
		if gx >= g.x && gx <= g.x+g.width && gy >= g.y && gy <= g.y+nodeHeight(editor.Kids[i]) {
			return i
		}
	}
	return -1
}

// socketAt is node_find_indicated_socket.
func socketAt(editor *Node, x, y int) (node int, input bool, k int, ok bool) {
	s := scaleOf(editor)
	reach := maxf(6, (nodeSockSize+4)*s)
	best := reach * reach
	for i := len(editor.Kids) - 1; i >= 0; i-- {
		nd := editor.Kids[i]
		for pass := 0; pass < 2; pass++ {
			in := pass == 1
			count := sockCount(nd, in)
			for kk := 0; kk < count; kk++ {
				dx := sx(editor, socketX(nd, in)) - float32(x)
				dy := sy(editor, socketY(nd, in, kk)) - float32(y)
				d2 := dx*dx + dy*dy
				if d2 < best {
					best = d2
					node, input, k, ok = i, in, kk, true
				}
			}
		}
	}
	return
}

// fieldAt is an unlinked input's field under a point.
func fieldAt(editor *Node, x, y int) (node, k int, ok bool) {
	i := nodeAt(editor, x, y)
	if i < 0 || gn(editor.Kids[i]).collapsed {
		return 0, 0, false
	}
	nd := editor.Kids[i]
	s := scaleOf(editor)
	gx0 := sx(editor, gn(nd).x) + float32(nodeDYS)*s
	gx1 := gx0 + (gn(nd).width-2*float32(nodeDYS))*s
	if float32(x) < gx0 || float32(x) > gx1 {
		return 0, 0, false
	}
	count := sockCount(nd, true)
	for kk := 0; kk < count; kk++ {
		so, _ := sockGet(nd, true, kk)
		cy := sy(editor, socketY(nd, true, kk))
		_, linked := inputLinked(editor, i, kk)
		if so.Value != "" && fAbs(float32(y)-cy) <= float32(nodeDY)*s*0.5 && !linked {
			return i, kk, true
		}
	}
	return 0, 0, false
}

// ctlAt is a node's control under a point.
func ctlAt(editor *Node, x, y int) (node, k int, ok bool) {
	i := nodeAt(editor, x, y)
	if i < 0 || gn(editor.Kids[i]).collapsed {
		return 0, 0, false
	}
	nd := editor.Kids[i]
	s := scaleOf(editor)
	x0 := sx(editor, gn(nd).x) + float32(nodeDYS)*s
	x1 := x0 + (gn(nd).width-2*float32(nodeDYS))*s
	if float32(x) < x0 || float32(x) > x1 {
		return 0, 0, false
	}
	count := ctlCount(nd)
	for kk := 0; kk < count; kk++ {
		if fAbs(float32(y)-sy(editor, ctlY(nd, kk))) <= float32(nodeDY)*s*0.5 {
			return i, kk, true
		}
	}
	return 0, 0, false
}

// -- operators --------------------------------------------------------

func selectNode(editor, node *Node, on bool) {
	was := node.Flags&NFSelected != 0
	if on {
		node.Flags |= NFSelected
	} else {
		node.Flags &^= NFSelected
	}
	if was != on {
		emit(node, EvChange, nil, evSelect, boolNum(on))
	}
}

func setActive(editor, node *Node) {
	for _, kid := range editor.Kids {
		gn(kid).active = kid == node
	}
}

// raiseNode is node_sort: the active node draws on top and moves last.
func raiseNode(editor *Node, index int) {
	if index < 0 || index == len(editor.Kids)-1 {
		return
	}
	node := editor.Kids[index]
	kids := editor.Kids
	copy(kids[index:], kids[index+1:])
	kids[len(kids)-1] = node
	// remap links: index -> last, the ones after it shift down
	links := linksGet(editor)
	last := len(editor.Kids) - 1
	for i := range links {
		for _, end := range []*int{&links[i].From, &links[i].To} {
			if *end == index {
				*end = last
			} else if *end > index {
				*end--
			}
		}
	}
	if len(links) > 0 {
		linksSetEx(editor, links, false) // the same links, renumbered
	}
	emit(editor, EvChange, nil, evLinks+2, float64(index))
}

// NodeEditorViewAll frames every node (view_all / NODE_OT_view_all).
func NodeEditorViewAll(editor *Node) {
	viewAll(editor)
	invalidate(editor) // NODE_OT_view_all repaints
}

func viewAll(editor *Node) {
	d := ed(editor)
	if len(editor.Kids) == 0 {
		d.zoom = 1
		d.panx = float32(editor.W) * 0.5
		d.pany = float32(editor.H) * 0.5
		return
	}
	x0, y0 := float32(1e30), float32(1e30)
	x1, y1 := float32(-1e30), float32(-1e30)
	for _, kid := range editor.Kids {
		g := gn(kid)
		x0 = fminf(x0, g.x)
		y0 = fminf(y0, g.y)
		x1 = fmaxf(x1, g.x+g.width)
		y1 = fmaxf(y1, g.y+nodeHeight(kid))
	}
	margin := 2 * float32(Unit())
	bw := (x1 - x0) * scaleFac
	bh := (y1 - y0) * scaleFac
	z := fminf((float32(editor.W)-2*margin)/fmaxf(1, bw),
		(float32(editor.H)-2*margin)/fmaxf(1, bh))
	d.zoom = clampf(z, 0.09, 1) // space_node_view_flag: don't zoom past 1
	d.panx = float32(editor.W)*0.5 - (x0+x1)*0.5*scaleOf(editor)
	d.pany = float32(editor.H)*0.5 - (y0+y1)*0.5*scaleOf(editor)
}

func zoomAt(editor *Node, factor float32, x, y int) {
	d := ed(editor)
	gx := gxOf(editor, float32(x))
	gy := gyOf(editor, float32(y))
	d.zoom = clampf(d.zoom*factor, 0.09, 2.31) // SpaceNode v2d min/max zoom
	d.panx = float32(x-editor.X) - gx*scaleOf(editor)
	d.pany = float32(y-editor.Y) - gy*scaleOf(editor)
	invalidate(editor)
}

func segmentsCross(a, b, c, d [2]float32) bool {
	d1 := (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
	d2 := (b[0]-a[0])*(d[1]-a[1]) - (b[1]-a[1])*(d[0]-a[0])
	d3 := (d[0]-c[0])*(a[1]-c[1]) - (d[1]-c[1])*(a[0]-c[0])
	d4 := (d[0]-c[0])*(b[1]-c[1]) - (d[1]-c[1])*(b[0]-c[0])
	return (d1 > 0) != (d2 > 0) && (d3 > 0) != (d4 > 0)
}

// cutLinks is NODE_OT_links_cut: remove the links the stroke crosses.
func cutLinks(editor *Node) {
	d := ed(editor)
	links := linksGet(editor)
	keep := make([]Link, 0, len(links))
	for _, l := range links {
		x0, y0, x1, y1 := linkEnds(editor, &l)
		pts := bezierPoints(x0, y0, x1, y1)
		cut := false
		for a := 0; a < nodeLinkResol*2 && !cut; a++ {
			for b := 0; b+1 < d.ncut && !cut; b++ {
				cut = segmentsCross(pts[a], pts[a+1], d.cut[b], d.cut[b+1])
			}
		}
		if !cut {
			keep = append(keep, l)
		}
	}
	if len(keep) != len(links) {
		linksSet(editor, keep)
	}
}

// addLink is node_link_insert / add: an input takes one link.
func addLink(editor *Node, from, out, to, in int) {
	if from == to {
		return
	}
	links := linksGet(editor)
	w := 0
	for _, l := range links {
		if !(l.To == to && l.In == in) {
			links[w] = l
			w++
		}
	}
	if w < maxLinks {
		links = append(links[:w], Link{from, out, to, in})
		w++
	}
	linksSet(editor, links[:w])
}

func removeInputLink(editor *Node, to, in int) {
	links := linksGet(editor)
	w := 0
	for _, l := range links {
		if !(l.To == to && l.In == in) {
			links[w] = l
			w++
		}
	}
	linksSet(editor, links[:w])
}

// setInputValue writes an input's value item.
func setInputValue(node *Node, k int, v float64) {
	so, ok := sockGet(node, true, k)
	if !ok {
		return
	}
	var buf string
	if so.Type == "int" {
		buf = fmt.Sprintf("i|%s|%s|%d", so.Name, so.Type, int(v))
	} else {
		buf = fmt.Sprintf("i|%s|%s|%.3f", so.Name, so.Type, v)
	}
	node.Items.V[so.Item] = buf
	invalidate(node.Parent)
	emit(node, EvChange, nil, evValue, float64(k))
}

// ctlSetValue writes a checkbox's or dropdown's value.
func ctlSetValue(node *Node, k, v int) {
	c, ok := ctlGet(node, k)
	if !ok {
		return
	}
	if c.Kind != ctlButton {
		var buf string
		if c.Kind == ctlCheck {
			buf = fmt.Sprintf("c|%s|%d", c.Label, intBool(v != 0))
		} else {
			buf = fmt.Sprintf("d|%s|%d|%s", c.Label, v, c.Opts)
		}
		node.Items.V[c.Item] = buf
	}
	invalidate(node.Parent)
	emit(node, EvChange, nil, evControl, float64(k))
}

func intBool(on bool) int {
	if on {
		return 1
	}
	return 0
}

// ctlOpenMenu is a dropdown's menu, owned by the editor.
func ctlOpenMenu(editor, node *Node, k int) {
	ctx := editor.Ctx()
	c, ok := ctlGet(node, k)
	if ctx == nil || !ok {
		return
	}
	var items []MenuItem
	n := 0
	for n < 64 {
		name, ok := ctlOption(&c, n)
		if !ok {
			break
		}
		items = append(items, MenuItem{Text: clipText(name, 63), Checked: -1, Enabled: 1, Data: n})
		n++
	}
	if n == 0 {
		return
	}
	ed(editor).ctlNode = node
	ed(editor).ctlK = k
	cur, _ := ctlOption(&c, c.Value)
	cur = clipText(cur, 63)         // ctl_option's char[64]
	menu := menuNew(items, "", cur) // the menu copies its items
	ctx.OpenPopup(menu, editor, nil)
}

func editorPopupPick(editor *Node, data any) {
	d := ed(editor)
	for _, kid := range editor.Kids { // the node may have gone while the menu was open
		if kid == d.ctlNode {
			ctlSetValue(d.ctlNode, d.ctlK, data.(int))
			break
		}
	}
}

func editorPress(editor *Node, e *InputEvent) int {
	d := ed(editor)
	d.pressX, d.curX = e.X, e.X
	d.pressY, d.curY = e.Y, e.Y
	d.startPanx, d.startPany, d.startZoom = d.panx, d.pany, d.zoom
	d.shift = EvShift(e)
	d.hit = nil
	if e.Mods&Button2 != 0 { // VIEW2D_OT_pan, Ctrl: VIEW2D_OT_zoom
		if EvCtrl(e) {
			d.mode = modeZoom
		} else {
			d.mode = modePan
		}
		return 1
	}
	if e.Mods&Button3 != 0 { // Ctrl+RMB: NODE_OT_links_cut
		if EvCtrl(e) {
			d.mode = modeCut
		} else {
			d.mode = modeNone
		}
		d.ncut = 0
		return 1
	}
	ni, input, k, ok := socketAt(editor, e.X, e.Y)
	if ok { // NODE_OT_link
		if input {
			if old, linked := inputLinked(editor, ni, k); linked {
				// pick up the link from the input: drag it from its output
				removeInputLink(editor, ni, k)
				d.linkNode, d.linkSock = old.From, old.Out
				d.linkFromOutput = true
				d.pickedFrom, d.pickedOut = old.From, old.Out
				d.pickedTo, d.pickedIn = old.To, old.In
			} else {
				editorLinkGrab(editor, ni, k, input)
			}
		} else {
			editorLinkGrab(editor, ni, k, input)
		}
		d.mode = modeLink
		invalidate(editor)
		return 1
	}
	if ni, k, ok := ctlAt(editor, e.X, e.Y); ok { // a node's button, checkbox or dropdown
		d.mode = modeControl
		d.ctlNode, d.ctlK = editor.Kids[ni], k
		invalidate(editor)
		return 1
	}
	if ni, k, ok := fieldAt(editor, e.X, e.Y); ok { // a node's number field
		so, _ := sockGet(editor.Kids[ni], true, k)
		d.mode = modeValue
		d.valueNode, d.valueSock = ni, k
		d.valueStart = cAtof(so.Value)
		return 1
	}
	if i := nodeAt(editor, e.X, e.Y); i >= 0 { // NODE_OT_select, then translate
		node := editor.Kids[i]
		g := gn(node)
		s := scaleOf(editor)
		// the collapse arrow in the header
		if float32(e.X) < sx(editor, g.x)+1*float32(Unit())*d.zoom &&
			float32(e.Y) < sy(editor, g.y)+float32(nodeDY)*s {
			g.collapsed = !g.collapsed
			emit(node, EvChange, nil, evCollapse, boolNum(g.collapsed))
			d.mode = modeNone
			invalidate(editor)
			return 1
		}
		if EvShift(e) {
			selectNode(editor, node, node.Flags&NFSelected == 0 || !g.active)
		} else if node.Flags&NFSelected == 0 {
			for _, kid := range editor.Kids {
				selectNode(editor, kid, kid == node)
			}
		}
		if node.Flags&NFSelected != 0 {
			setActive(editor, node)
		}
		raiseNode(editor, i)
		d.hit = node
		d.mode = modeMove
		for _, kid := range editor.Kids { // remember where they began
			kid.DragX0 = float64(gn(kid).x)
			kid.DragStart = float64(gn(kid).y)
		}
		invalidate(editor)
		return 1
	}
	d.mode = modeBox // tweak on empty space: box select; a click deselects
	return 1
}

// editorLinkGrab records the fixed end of a dragged link.
func editorLinkGrab(editor *Node, node, k int, input bool) {
	d := ed(editor)
	d.pickedFrom = -1
	d.linkNode, d.linkSock = node, k
	d.linkFromOutput = !input
}

func editorDrag(editor *Node, e *InputEvent) int {
	d := ed(editor)
	d.curX, d.curY = e.X, e.Y
	switch d.mode {
	case modePan:
		d.panx = d.startPanx + float32(e.Dx)
		d.pany = d.startPany + float32(e.Dy)
	case modeZoom:
		f := float32(math.Pow(1.005, float64(e.Dx-e.Dy)))
		d.zoom, d.panx, d.pany = d.startZoom, d.startPanx, d.startPany
		zoomAt(editor, f, d.pressX, d.pressY)
	case modeMove:
		s := scaleOf(editor)
		for _, node := range editor.Kids {
			if node.Flags&NFSelected != 0 {
				nx := float32(node.DragX0) + float32(e.Dx)/s
				ny := float32(node.DragStart) + float32(e.Dy)/s
				if EvCtrl(e) { // snapping to the grid
					nx = float32(math.Round(float64(nx/nodeDY))) * nodeDY
					ny = float32(math.Round(float64(ny/nodeDY))) * nodeDY
				}
				gn(node).x, gn(node).y = nx, ny
			}
		}
	case modeValue:
		node := editor.Kids[d.valueNode]
		so, _ := sockGet(node, true, d.valueSock)
		isInt := so.Type == "int"
		// numedit_but_NUM: floats 0.01 per pixel (Shift: a tenth), ints 1/16
		fac := 0.01
		if isInt {
			fac = 1.0 / 16.0
		} else if EvShift(e) {
			fac = 0.001
		}
		v := d.valueStart + float64(e.Dx)*fac
		if EvCtrl(e) {
			if isInt {
				v = 10.0 * math.Trunc(v/10.0)
			} else {
				v = math.Round(v*10.0) * 0.1
			}
		}
		setInputValue(node, d.valueSock, v)
	case modeCut:
		if d.ncut < maxCut {
			d.cut[d.ncut][0] = float32(e.X)
			d.cut[d.ncut][1] = float32(e.Y)
			d.ncut++
		}
	}
	invalidate(editor)
	return 1
}

func editorRelease(editor *Node, e *InputEvent) int {
	d := ed(editor)
	mode := d.mode
	d.mode = modeNone
	switch mode {
	case modeLink:
		ni, input, k, ok := socketAt(editor, e.X, e.Y)
		if ok && input == d.linkFromOutput {
			if d.linkFromOutput {
				addLink(editor, d.linkNode, d.linkSock, ni, k)
			} else {
				addLink(editor, ni, k, d.linkNode, d.linkSock)
			}
		}
	case modeMove:
		if e.Dragged {
			for _, kid := range editor.Kids {
				if kid.Flags&NFSelected != 0 {
					emit(kid, EvChange, nil, evMoved, 0)
				}
			}
		} else if d.hit != nil && !d.shift { // a click selects only that node
			for _, kid := range editor.Kids {
				selectNode(editor, kid, kid == d.hit)
			}
		}
	case modeBox:
		if !e.Dragged {
			for _, kid := range editor.Kids {
				selectNode(editor, kid, false)
			}
			break
		}
		x0 := gxOf(editor, float32(mini(d.pressX, e.X)))
		x1 := gxOf(editor, float32(maxi(d.pressX, e.X)))
		y0 := gyOf(editor, float32(mini(d.pressY, e.Y)))
		y1 := gyOf(editor, float32(maxi(d.pressY, e.Y)))
		for _, kid := range editor.Kids {
			g := gn(kid)
			in := g.x < x1 && g.x+g.width > x0 && g.y < y1 && g.y+nodeHeight(kid) > y0
			if in {
				selectNode(editor, kid, true)
			} else if !d.shift {
				selectNode(editor, kid, false)
			}
		}
	case modeCut:
		cutLinks(editor)
	case modeControl:
		ni, k, ok := ctlAt(editor, e.X, e.Y)
		if ok && editor.Kids[ni] == d.ctlNode && k == d.ctlK {
			if c, ok := ctlGet(d.ctlNode, k); ok {
				if c.Kind == ctlMenu {
					ctlOpenMenu(editor, d.ctlNode, k)
				} else {
					v := 0
					if c.Kind == ctlCheck {
						v = intBool(!boolValue(c.Value))
					}
					ctlSetValue(d.ctlNode, k, v)
				}
			}
		}
	}
	invalidate(editor)
	return 1
}

func boolValue(v int) bool { return v != 0 }

func editorCancel(editor *Node) {
	d := ed(editor)
	switch d.mode {
	case modeMove:
		for _, kid := range editor.Kids {
			gn(kid).x = float32(kid.DragX0)
			gn(kid).y = float32(kid.DragStart)
		}
	case modePan, modeZoom:
		d.panx, d.pany, d.zoom = d.startPanx, d.startPany, d.startZoom
	case modeValue:
		setInputValue(editor.Kids[d.valueNode], d.valueSock, d.valueStart)
	case modeLink:
		if d.pickedFrom >= 0 { // node_link_cancel: the graph as it was
			addLink(editor, d.pickedFrom, d.pickedOut, d.pickedTo, d.pickedIn)
		}
	}
	d.mode = modeNone
	invalidate(editor)
}

func editorWheel(editor *Node, e *InputEvent) int {
	d := ed(editor)
	step := 2 * float32(Unit()) // view2d scroll step
	switch {
	case e.WheelY != 0: // MOUSEPAN (view_pan_invoke)
		if EvShift(e) {
			d.panx += e.WheelY
		} else {
			d.pany += e.WheelY
		}
	case EvCtrl(e): // VIEW2D_OT_scroll_right / left
		d.panx += float32(e.Delta) * step
	case EvShift(e): // VIEW2D_OT_scroll_up / down
		d.pany += float32(e.Delta) * step
	default: // VIEW2D_OT_zoom_in / out about the cursor
		f := float32(0.8)
		if e.Delta > 0 {
			f = 1.25
		}
		zoomAt(editor, f, e.X, e.Y)
	}
	invalidate(editor)
	return 1
}

// editorGesture is MOUSEZOOM about the fingers or the pointer.
func editorGesture(editor *Node, e *InputEvent, kind int, amount float32) int {
	if kind != gestureMagnify {
		return 0
	}
	zoomAt(editor, 1+amount, e.X, e.Y)
	return 1
}

func editorKey(editor *Node, e *InputEvent) int {
	k := e.Keysym
	mode := ed(editor).mode
	if keysymIs(k, "x") || keysymIs(k, "Delete") {
		if mode == modeLink || mode == modeValue {
			return 1 // the drag holds node indices a delete would shift
		}
		emit(editor, EvChange, nil, evDelete, 0) // NODE_OT_delete
		return 1
	}
	if keysymIs(k, "a") { // NODE_OT_select_all, Alt: deselect
		for _, kid := range editor.Kids {
			selectNode(editor, kid, !EvAlt(e))
		}
		invalidate(editor)
		return 1
	}
	if keysymIs(k, "Home") { // NODE_OT_view_all
		viewAll(editor)
		invalidate(editor)
		return 1
	}
	if keysymIs(k, "h") && !EvCtrl(e) { // NODE_OT_hide_toggle
		for _, kid := range editor.Kids {
			if kid.Flags&NFSelected != 0 {
				gn(kid).collapsed = !gn(kid).collapsed
				emit(kid, EvChange, nil, evCollapse, boolNum(gn(kid).collapsed))
			}
		}
		invalidate(editor)
		return 1
	}
	return 0
}

func editorInit(n *Node) {
	n.Ext = &nodeEdit{zoom: 1, panx: -1e30, pany: -1e30} // centered on first layout
}

func editorFree(n *Node) { n.Ext = nil }

func (rd *Renderer) editorMeasure(n *Node) (int, int) {
	u := Unit()
	h := n.HeightUnits
	if h > 0 {
		if h > 1000 {
			h = 1000
		}
		return 20 * u, int(h * float32(u))
	}
	return 20 * u, 14 * u
}

func (rd *Renderer) editorArrange(n *Node) {
	d := ed(n)
	if d.panx < -1e29 && n.W > 0 {
		viewAll(n)
	}
	for _, kid := range n.Kids { // nodes are drawn by the editor
		kid.X, kid.Y, kid.W, kid.H = 0, 0, 0, 0
	}
}

func editorHit(n *Node, x, y int) *Node { return n }

func editorCursorAt(n *Node, x, y int) int {
	if ed(n).mode == modePan {
		return CursorMove
	}
	return CursorDefault
}

func editorSetNum(n *Node, key string, v float64) bool {
	d := ed(n)
	switch key {
	case "zoom":
		d.zoom = clampf(float32(v), 0.09, 2.31)
	case "view_all":
		viewAll(n)
	case "panx":
		d.panx = float32(v)
	case "pany":
		d.pany = float32(v)
	default:
		return false
	}
	invalidate(n)
	return true
}

func editorGetNum(n *Node, key string) (float64, bool) {
	d := ed(n)
	switch key {
	case "zoom":
		return float64(d.zoom), true
	case "panx":
		return float64(d.panx), true
	case "pany":
		return float64(d.pany), true
	}
	return 0, false
}

// cAtof is atof over a string with an optional trailing tail.
func cAtof(s string) float64 {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' ||
		s[i] == '\v' || s[i] == '\f') {
		i++
	}
	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := false
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits = true
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits = true
		}
	}
	if !digits {
		return 0
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		exp := false
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
			exp = true
		}
		if exp {
			i = j
		}
	}
	v, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil {
		return 0
	}
	return v
}

// gnodeBehaviour is the graph node class.
type gnodeBehaviour struct{}

func (gnodeBehaviour) ClassName() string { return "graphnode" }
func (gnodeBehaviour) Init(n *Node)      { gnodeInit(n) }
func (gnodeBehaviour) Free(n *Node)      { gnodeFree(n) }
func (gnodeBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.gnodeMeasure(n)
}
func (gnodeBehaviour) SetNum(n *Node, key string, v float64) bool {
	return gnodeSetNum(n, key, v)
}
func (gnodeBehaviour) GetNum(n *Node, key string) (float64, bool) {
	return gnodeGetNum(n, key)
}

// The graph node class.
var graphNodeClass = NewClass(gnodeBehaviour{}, ClassMeta{A11yRole: RoleGroup})

// editorBehaviour is the node editor class.
type editorBehaviour struct{}

func (editorBehaviour) ClassName() string { return "nodeeditor" }
func (editorBehaviour) Init(n *Node)      { editorInit(n) }
func (editorBehaviour) Free(n *Node)      { editorFree(n) }
func (editorBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.editorMeasure(n)
}
func (editorBehaviour) Arrange(rd *Renderer, n *Node)  { rd.editorArrange(n) }
func (editorBehaviour) Draw(rd *Renderer, n *Node)     { rd.editorDraw(n) }
func (editorBehaviour) DrawTree(rd *Renderer, n *Node) { rd.editorDraw(n) }
func (editorBehaviour) Hit(n *Node, x, y int) *Node    { return editorHit(n, x, y) }
func (editorBehaviour) Press(n *Node, e *InputEvent) int {
	return editorPress(n, e)
}
func (editorBehaviour) Drag(n *Node, e *InputEvent) int {
	return editorDrag(n, e)
}
func (editorBehaviour) Release(n *Node, e *InputEvent) int {
	return editorRelease(n, e)
}
func (editorBehaviour) Cancel(n *Node) { editorCancel(n) }
func (editorBehaviour) PopupPick(n *Node, data any) {
	editorPopupPick(n, data)
}
func (editorBehaviour) Wheel(n *Node, e *InputEvent) int {
	return editorWheel(n, e)
}
func (editorBehaviour) Gesture(n *Node, e *InputEvent, kind int, amount float32) int {
	return editorGesture(n, e, kind, amount)
}
func (editorBehaviour) Key(n *Node, e *InputEvent) int {
	return editorKey(n, e)
}
func (editorBehaviour) CursorAt(n *Node, x, y int) int {
	return editorCursorAt(n, x, y)
}
func (editorBehaviour) SetNum(n *Node, key string, v float64) bool {
	return editorSetNum(n, key, v)
}
func (editorBehaviour) GetNum(n *Node, key string) (float64, bool) {
	return editorGetNum(n, key)
}

// The node editor class.
var nodeEditorClass = NewClass(editorBehaviour{}, ClassMeta{
	A11yRole: RoleGroup,
	Flags:    ClsInteractive | ClsButtons | ClsDrags,
})

func init() {
	RegisterClass(graphNodeClass)
	RegisterClass(nodeEditorClass)
}
