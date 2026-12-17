// The node editor: a View2D canvas of nodes, sockets and links.
// Faithful port of kit/intern/kit_nodes.c (Blender's space_node,
// node_draw.cc, drawnode.cc, node_select.cc and view2d_ops.cc).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package nodeedit

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
)

// node_intern.hh metrics, in units of U.widget_unit = 20 at scale 1.
const (
	nodeDY           = 20.0
	nodeDYS          = 10.0
	nodeMarginX      = 1.2 * nodeDY
	nodeItemSpacingY = 2.0
	nodeSockSize     = 5.0
	basisRad         = 4.0
	nodeLinkResol    = 12
	noodleCurving    = 4.0
	maxCut           = 256
	maxLinks         = 1024
)

// kit.Base change event kinds (EV_*).
const (
	evMoved    = 1
	evSelect   = 2
	evValue    = 3
	evCollapse = 4
	evLinks    = 10
	evDelete   = 11
)

// gestureMagnify is BK_GESTURE_MAGNIFY (the touch port has no constant yet).
const gestureMagnify = 1

// gnode is GNode: a graph node's position, width and state.
type gnode struct {
	inputs, outputs   []*Port
	x, y, width       float32 // Blender units (node.location, node.width), y down
	dragX0, dragStart float32
	bodyHeight        float32
	active, selected  bool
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
)

// nodeEdit is NodeEdit: the editor's view and drag state.
type nodeEdit struct {
	inputs           []*Port
	dropped          bool
	pendingLinks     []indexedLink
	zoom, panx, pany float32 // screen = n->x + pan + graph * scale * zoom
	mode             editMode
	// drag scratch
	startPanx, startPany, startZoom float32
	pressX, pressY                  int
	hit                             *GraphNode // node pressed
	linkNode, linkSock              int        // the fixed end of a dragged link
	linkFromOutput                  bool
	// modeLink: the link the drag took off an input, put back by a cancel
	pickedFrom, pickedOut, pickedTo, pickedIn int
	valueSock                                 int
	valueStart                                float64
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

// indexedLink is one graph link: from node index and output to node and input.
type indexedLink struct {
	From, Out, To, In int
}

// scaleOf is scale_of: screen pixels per graph unit.
func scaleOf(editor *NodeEditor) float32 {
	return kit.RendererOf(editor).Scale() * editor.data.zoom
}

// sx is a graph x to screen x.
func sx(editor *NodeEditor, gx float32) float32 {
	return float32(editor.X) + editor.data.panx + gx*scaleOf(editor)
}

// sy is a graph y to screen y.
func sy(editor *NodeEditor, gy float32) float32 {
	return float32(editor.Y) + editor.data.pany + gy*scaleOf(editor)
}

// gxOf is gx_of.
func gxOf(editor *NodeEditor, x float32) float32 {
	return (x - float32(editor.X) - editor.data.panx) / scaleOf(editor)
}

// gyOf is gy_of.
func gyOf(editor *NodeEditor, y float32) float32 {
	return (y - float32(editor.Y) - editor.data.pany) / scaleOf(editor)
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
func sockGet(node *GraphNode, input bool, k int) (Sock, bool) {
	count := 0

	for i, s := range node.Items {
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
func sockCount(node *GraphNode, input bool) int {
	count := 0

	for _, s := range node.Items {
		if so, ok := sockParse(s); ok && so.Input == input {
			count++
		}
	}

	return count
}

// socketColor is std_node_socket_colors (node_socket.cc), Blender 4.x / 5.x.
func socketColor(typ string) [4]float32 {
	colors := []struct {
		name string
		rgb  uint32
	}{
		{"float", 0xa1a1a1},
		{"value", 0xa1a1a1},
		{"int", 0x598c5c},
		{"bool", 0xcca6d6},
		{"boolean", 0xcca6d6},
		{"vector", 0x6363c7},
		{"color", 0xc7c729},
		{"rgba", 0xc7c729},
		{"shader", 0x63c763},
		{"geometry", 0x00d6a3},
		{"string", 0x70b2ff},
		{"object", 0xed9e5c},
		{"image", 0x633863},
		{"collection", 0xf5f5f5},
		{"texture", 0x9e4fa3},
		{"material", 0xeb7582},
		{"rotation", 0xa663c7},
		{"menu", 0x666666},
		{"matrix", 0xb83385},
		{"bundle", 0x4d8080},
		{"closure", 0x7d7d3a},
		{"int_vector", 0x5c789c},
		{"font", 0x635742},
		{"sound", 0x635742},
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
func linksGet(editor *NodeEditor) []indexedLink {
	if editor == nil {
		return nil
	}
	labels := editor.Items

	out := make([]indexedLink, 0, len(labels))
	for _, s := range labels {
		var l indexedLink
		if n, _ := fmt.Sscanf(s, "%d %d %d %d", &l.From, &l.Out, &l.To, &l.In); n != 4 {
			continue
		}
		if min(l.From, l.To) < 0 || max(l.From, l.To) >= len(editor.Kids) {
			continue
		}
		if len(out) == maxLinks {
			break
		}
		out = append(out, l)
	}

	return out
}

// SetItems validates encoded links and synchronizes ports without emitting a change event.
func (editor *NodeEditor) SetItems(values []string) {
	kit.Stale(editor)
	editor.Items = values
	linksSetEx(editor, linksGet(editor), false)
}

// linksSetEx is links_set_ex.
func linksSetEx(editor *NodeEditor, links []indexedLink, notify bool) {
	if editor == nil {
		return
	}
	links, sources, inputs := validLinks(editor, links)

	out := make([]string, len(links))
	for i, l := range links {
		out[i] = fmt.Sprintf("%d %d %d %d", l.From, l.Out, l.To, l.In)
	}
	editor.Items = out
	kit.Invalidate(editor)
	syncPorts(editor, sources, inputs)
	if notify {
		kit.Emit(editor, kit.EvChange, nil, evLinks, float64(len(links)))
	}
}

// linksSet is links_set.
func linksSet(editor *NodeEditor, links []indexedLink) {
	linksSetEx(editor, links, true)
}

// inputLinked is input_linked.
func inputLinked(editor *NodeEditor, node, in int) (indexedLink, bool) {
	for _, l := range linksGet(editor) {
		if l.To == node && l.In == in {
			return l, true
		}
	}

	return indexedLink{}, false
}

// An unnamed sole output shares the first body row, as in Blender's Value node.
func inlineOutput(node *GraphNode) bool {
	if node.data.bodyHeight == 0 || sockCount(node, false) != 1 {
		return false
	}
	out, _ := sockGet(node, false, 0)

	return out.Name == ""
}

func heightBeforeInputs(node *GraphNode) float32 {
	h := node.data.bodyHeight
	if inlineOutput(node) {
		return max(nodeDY, h)
	}
	if h > 0 {
		h += nodeDYS / 2
	}

	return float32(sockCount(node, false))*(nodeDY+nodeItemSpacingY) + h
}

// nodeHeight is node_height.
func nodeHeight(node *GraphNode) float32 {
	if node.Collapsed {
		return nodeDY
	}

	return nodeDY + nodeDYS + heightBeforeInputs(node) +
		float32(sockCount(node, true))*(nodeDY+nodeItemSpacingY)
}

// socketY is the row center of a socket (outputs first, then inputs).
func socketY(node *GraphNode, input bool, k int) float32 {
	g := &node.data
	if node.Collapsed {
		return g.y + nodeDY*0.5
	}
	var extra float32
	if input {
		extra = heightBeforeInputs(node)
	}

	return g.y + nodeDY + nodeDYS/2 + float32(k)*(nodeDY+nodeItemSpacingY) +
		extra + nodeDY*0.5
}

// socketX is socket_x.
func socketX(node *GraphNode, input bool) float32 {
	if input {
		return node.data.x
	}

	return node.data.x + node.data.width
}

// GraphNodeSocketPos is the screen position of a node's k-th socket.
func GraphNodeSocketPos(editor *NodeEditor, node *GraphNode, input bool, k int) (x, y float32, ok bool) {
	if editor == nil || node == nil || node.Parent != &editor.Base {
		return 0, 0, false
	}
	if _, ok := sockGet(node, input, k); !ok {
		return 0, 0, false
	}

	return sx(editor, socketX(node, input)), sy(editor, socketY(node, input, k)), true
}

// GraphNodeScreenRect is where the editor draws a node's body, in screen pixels.
func GraphNodeScreenRect(editor *NodeEditor, node *GraphNode) (x, y, w, h float32) {
	if editor == nil || node == nil || node.Parent != &editor.Base {
		return 0, 0, 0, 0
	}
	g := &node.data
	s := scaleOf(editor)

	return sx(editor, g.x), sy(editor, g.y), g.width * s, nodeHeight(node) * s
}

// -- graph node widget -------------------------------------------------

// Destroy clears the node’s graph-specific state.
func (widget *GraphNode) Destroy() {
	widget.data = gnode{}
}

// Measure reports zero size because the editor draws nodes in graph coordinates.
func (*GraphNode) Measure(rd *kit.Renderer) (int, int) {
	return 0, 0
}

// -- drawing (node_draw.cc) -------------------------------------------

// drawGrid is view2d_dot_grid_draw (view2d.cc).
func drawGrid(rd *kit.Renderer, editor *NodeEditor) {
	const gridSubdivisions = 3 // space_node.grid_levels
	c := kit.RGBA(rd.Theme.NodeGrid)
	d := &editor.data
	zoom := max(1e-4, d.zoom)
	px := rd.Px()
	minPointSize := 2 * px
	maxPointSize := 1.5 * minPointSize
	viewLevel := float32(math.Log(float64(nodeDY*rd.Scale()/zoom))) / float32(math.Log(5))

	largest := int(viewLevel)
	for levelOffset := 0; levelOffset <= gridSubdivisions; levelOffset++ {
		level := largest - levelOffset
		if level < 0 {
			break
		}
		levelScale := float32(math.Pow(5, float64(level)))
		precise := minPointSize * levelScale * zoom
		drawn := kit.Ceil(kit.ClampF(precise, minPointSize, maxPointSize))
		offset := (drawn/2 - px) * zoom
		alpha := (precise / drawn) * (precise / drawn)
		const alphaCutoff = 0.01
		if alpha < alphaCutoff {
			break
		}
		alphaClamped := kit.ClampF((1+alphaCutoff)*alpha-alphaCutoff, 0, 1)
		fade := float32(1)
		if levelOffset == gridSubdivisions {
			fade = 1 - (viewLevel - kit.FloorF(viewLevel))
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
	distX := kit.FAbs(x0 - x3)
	distY := kit.FAbs(y0 - y3)
	slope := float32(0)
	if distX != 0 {
		slope = distY / distX
	}
	clampFactor := min(1, slope*(4.5-0.25*noodleCurving))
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
func drawNoodle(rd *kit.Renderer, x0, y0, x3, y3 float32, color [4]float32, hi bool, zoom float32) {
	const n = nodeLinkResol * 2
	pts := bezierPoints(x0, y0, x3, y3)
	linkW := 2.5 * max(rd.Scale()*zoom, 1)
	th := 2 * linkW * 0.65
	outlineW := 2 * linkW
	wire := kit.RGBA(rd.Theme.NodeWire)
	inner := color
	if hi { // edge_select: links of selected nodes brighten
		for k := range 3 {
			inner[k] += (1 - inner[k]) * 0.5
		}
	}

	for i := range n {
		rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], outlineW, wire)
	}

	for i := range n {
		rd.R.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], th, inner)
	}
}

// drawSocket draws one socket.
func drawSocket(rd *kit.Renderer, x, y float32, typ string, s float32) {
	o := kit.RGBA(rd.Theme.NodeWire)
	o[3] = 1
	c := socketColor(typ)
	r := float32(nodeSockSize) * s
	rd.R.Circle(x, y, r+max(1, rd.Scale()), 0, o)
	rd.R.Circle(x, y, r, 0, c)
}

// drawInputField is a node's number field: a number button with the name left.
func drawInputField(rd *kit.Renderer, r kit.Rect, name, value string) {
	w := kit.WidgetState(&rd.Theme.Num, 0)
	rd.WidgetNumbut(&w, &r, 0, kit.CnrAll)
	lr, vr := r, r
	vw := rd.TextWidth(value, false)
	lr.Xmax = int(float32(r.Xmax) - vw - float32(rd.Pad()))
	rd.TextIn(lr, name, w.Text, kit.AlignLeft, false)
	rd.TextIn(vr, value, w.Text, kit.AlignRight, false)
}

func nodeChevron(node *GraphNode, x, y, scale float32) (cx, cy, size float32) {
	size = 0.8 * nodeDY * scale
	cx = x + nodeMarginX/3*scale + size/2
	cy = y + nodeDY/2.2*scale
	if node.Collapsed {
		cx += 0.1 * nodeDY * scale
		cy = y + nodeDY/2*scale
	}

	return cx, cy, size
}

// drawNode draws one graph node.
func drawNode(rd *kit.Renderer, editor *NodeEditor, node *GraphNode, index int) {
	g := &node.data
	s := scaleOf(editor)
	x, y := sx(editor, g.x), sy(editor, g.y)
	w, h := g.width*s, nodeHeight(node)*s
	hh := float32(nodeDY) * s
	if x > float32(editor.X+editor.W) || y > float32(editor.Y+editor.H) ||
		x+w < float32(editor.X) || y+h < float32(editor.Y) {
		return
	}
	drawNodeFrame(rd, node, x, y, w, h, hh, s)
	prev := rd.TextScale
	rd.TextScale = editor.data.zoom
	// header: the collapse arrow, then the title (node_draw_basis)
	tc := [4]uint8{230, 230, 230, 255}
	arrowX, arrowY, size := nodeChevron(node, x, y, s)
	icon := "DOWNARROW_HLT"
	if node.Collapsed {
		icon = "RIGHTARROW"
	}
	rd.Icon(kit.IconsLookup(icon), arrowX, arrowY, &tc, 1, size)
	if s > 0.3 {
		tr := kit.R(kit.IRound(x+nodeMarginX*s), int(y), int(w-nodeMarginX*s)-rd.Pad(), int(hh))
		rd.TextInPad(tr, node.Label, tc, kit.AlignLeft, false, 0)
	}
	drawNodeSockets(rd, editor, node, index, x, w, hh, s)
	rd.TextScale = prev
	if body := kit.BaseOf(node.Child(0)); body != nil && body.Visible() {
		scale := rd.ViewScale
		rd.ViewScale = s
		rd.ClipPush(body.X, body.Y, body.W, body.H)
		kit.DrawTree(body, rd)
		rd.ClipPop()
		rd.ViewScale = scale
	}
}

// linkEnds is link_ends: the two sockets' screen positions.
func linkEnds(editor *NodeEditor, l *indexedLink) (x0, y0, x1, y1 float32) {
	a, b := editor.node(l.From), editor.node(l.To)
	x0 = sx(editor, socketX(a, false))
	y0 = sy(editor, socketY(a, false, l.Out))
	x1 = sx(editor, socketX(b, true))
	y1 = sy(editor, socketY(b, true, l.In))

	return x0, y0, x1, y1
}

func editorDraw(rd *kit.Renderer, editor *NodeEditor) {
	back := kit.RGBA(rd.Theme.NodeBack)
	rd.FillF(float32(editor.X), float32(editor.Y), float32(editor.W), float32(editor.H), back)
	rd.ClipPush(editor.X, editor.Y, editor.W, editor.H)
	drawGrid(rd, editor)
	d := &editor.data
	// links under the nodes
	for _, l := range linksGet(editor) {
		so, ok := sockGet(editor.node(l.From), false, l.Out)
		if !ok {
			continue
		}
		x0, y0, x1, y1 := linkEnds(editor, &l)
		hi := editor.node(l.From).IsSelected() || editor.node(l.To).IsSelected()
		drawNoodle(rd, x0, y0, x1, y1, socketColor(so.Type), hi, d.zoom)
	}

	for i, kid := range editor.nodes {
		if kid.Visible() {
			drawNode(rd, editor, kid, i)
		}
	}
	// the link being dragged (node_draw_link_dragged)
	if d.mode == modeLink {
		fixed := editor.node(d.linkNode)
		so, _ := sockGet(fixed, !d.linkFromOutput, d.linkSock)
		c := socketColor(so.Type)
		fx := sx(editor, socketX(fixed, !d.linkFromOutput))
		fy := sy(editor, socketY(fixed, !d.linkFromOutput, d.linkSock))
		if d.linkFromOutput {
			drawNoodle(rd, fx, fy, float32(d.curX), float32(d.curY), c, true, d.zoom)
		} else {
			drawNoodle(rd, float32(d.curX), float32(d.curY), fx, fy, c, true, d.zoom)
		}
	}
	// box select (WM_gesture_box)
	if d.mode == modeBox {
		x0 := float32(min(d.pressX, d.curX))
		y0 := float32(min(d.pressY, d.curY))
		bw := float32(kit.AbsInt(d.curX - d.pressX))
		bh := float32(kit.AbsInt(d.curY - d.pressY))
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
func nodeAt(editor *NodeEditor, x, y int) int {
	gx := gxOf(editor, float32(x))

	gy := gyOf(editor, float32(y))
	for i := range slices.Backward(editor.Kids) {
		v := editor.node(i)
		if !v.Visible() {
			continue
		}
		g := &v.data
		if gx >= g.x && gx <= g.x+g.width && gy >= g.y && gy <= g.y+nodeHeight(v) {
			return i
		}
	}

	return -1
}

// socketAt is node_find_indicated_socket.
func socketAt(editor *NodeEditor, x, y int) (node int, input bool, k int, ok bool) {
	s := scaleOf(editor)
	reach := max(6, (nodeSockSize+4)*s)
	best := reach * reach

	for i := range slices.Backward(editor.Kids) {
		nd := editor.node(i)

		for pass := range 2 {
			in := pass == 1

			count := sockCount(nd, in)
			for kk := range count {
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

	return node, input, k, ok
}

// fieldAt is an unlinked input's field under a point.
func fieldAt(editor *NodeEditor, x, y int) (node, k int, ok bool) {
	i := nodeAt(editor, x, y)
	if i < 0 || editor.node(i).Collapsed {
		return 0, 0, false
	}
	nd := editor.node(i)
	s := scaleOf(editor)
	gx0 := sx(editor, nd.data.x) + float32(nodeDYS)*s
	gx1 := gx0 + (nd.data.width-2*float32(nodeDYS))*s
	if float32(x) < gx0 || float32(x) > gx1 {
		return 0, 0, false
	}

	count := sockCount(nd, true)
	for kk := range count {
		so, _ := sockGet(nd, true, kk)
		cy := sy(editor, socketY(nd, true, kk))
		_, linked := inputLinked(editor, i, kk)
		if so.Value != "" && kit.FAbs(float32(y)-cy) <= float32(nodeDY)*s*0.5 && !linked {
			return i, kk, true
		}
	}

	return 0, 0, false
}

// -- operators --------------------------------------------------------

func selectNode(node *GraphNode, on bool) {
	if node.data.selected == on {
		return
	}
	node.data.selected = on
	kit.Emit(node, kit.EvChange, nil, evSelect, kit.Btof(on))
}

func setActive(editor *NodeEditor, node *GraphNode) {
	for _, kid := range editor.nodes {
		kid.data.active = kid == node
	}
}

// raiseNode is node_sort: the active node draws on top and moves last.
func raiseNode(editor *NodeEditor, index int) {
	if index < 0 || index == len(editor.Kids)-1 {
		return
	}
	base := editor.Kids[index]
	kids := editor.Kids
	copy(kids[index:], kids[index+1:])
	kids[len(kids)-1] = base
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
	kit.Emit(editor, kit.EvChange, nil, evLinks+2, float64(index))
}

func viewAll(editor *NodeEditor) {
	d := &editor.data
	if len(editor.Kids) == 0 {
		d.zoom = 1
		d.panx = float32(editor.W) * 0.5
		d.pany = float32(editor.H) * 0.5

		return
	}
	x0, y0 := float32(1e30), float32(1e30)
	x1, y1 := float32(-1e30), float32(-1e30)

	for _, kid := range editor.nodes {
		g := &kid.data
		x0 = min(x0, g.x)
		y0 = min(y0, g.y)
		x1 = max(x1, g.x+g.width)
		y1 = max(y1, g.y+nodeHeight(kid))
	}
	rd := kit.RendererOf(editor)
	margin := 2 * float32(rd.Unit())
	bw := (x1 - x0) * rd.Scale()
	bh := (y1 - y0) * rd.Scale()
	z := min((float32(editor.W)-2*margin)/max(1, bw),
		(float32(editor.H)-2*margin)/max(1, bh))
	d.zoom = kit.ClampF(z, 0.09, 1) // space_node_view_flag: don't zoom past 1
	d.panx = float32(editor.W)*0.5 - (x0+x1)*0.5*scaleOf(editor)
	d.pany = float32(editor.H)*0.5 - (y0+y1)*0.5*scaleOf(editor)
}

func zoomAt(editor *NodeEditor, factor float32, x, y int) {
	d := &editor.data
	gx := gxOf(editor, float32(x))
	gy := gyOf(editor, float32(y))
	d.zoom = kit.ClampF(d.zoom*factor, 0.09, 2.31) // SpaceNode v2d min/max zoom
	d.panx = float32(x-editor.X) - gx*scaleOf(editor)
	d.pany = float32(y-editor.Y) - gy*scaleOf(editor)
	kit.Relayout(editor)
	kit.Invalidate(editor)
}

func segmentsCross(a, b, c, d [2]float32) bool {
	d1 := (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
	d2 := (b[0]-a[0])*(d[1]-a[1]) - (b[1]-a[1])*(d[0]-a[0])
	d3 := (d[0]-c[0])*(a[1]-c[1]) - (d[1]-c[1])*(a[0]-c[0])
	d4 := (d[0]-c[0])*(b[1]-c[1]) - (d[1]-c[1])*(b[0]-c[0])

	return (d1 > 0) != (d2 > 0) && (d3 > 0) != (d4 > 0)
}

// cutLinks is NODE_OT_links_cut: remove the links the stroke crosses.
func cutLinks(editor *NodeEditor) {
	d := &editor.data
	links := linksGet(editor)

	keep := make([]indexedLink, 0, len(links))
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
func addLink(editor *NodeEditor, from, out, to, in int) {
	if from == to || !compatible(linkPorts(editor, indexedLink{from, out, to, in})) {
		return
	}
	links := linksGet(editor)
	w := 0

	for _, l := range links {
		if l.To != to || l.In != in {
			links[w] = l
			w++
		}
	}
	if w < maxLinks {
		links = append(links[:w], indexedLink{from, out, to, in})
		w++
	}
	linksSet(editor, links[:w])
}

func removeInputLink(editor *NodeEditor, to, in int) {
	links := linksGet(editor)
	w := 0

	for _, l := range links {
		if l.To != to || l.In != in {
			links[w] = l
			w++
		}
	}
	linksSet(editor, links[:w])
}

// setInputValue writes an input's value item.
func setInputValue(node *GraphNode, k int, v float64) {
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
	node.Items[so.Item] = buf
	kit.Invalidate(node.Parent)
	kit.Emit(node, kit.EvChange, nil, evValue, float64(k))
}

// Press starts a view or graph interaction at the pointer.
func (editor *NodeEditor) Press(e *kit.InputEvent) int {
	d := &editor.data
	d.pressX, d.curX = e.X, e.X
	d.pressY, d.curY = e.Y, e.Y
	d.startPanx, d.startPany, d.startZoom = d.panx, d.pany, d.zoom
	d.shift = kit.EvShift(e)
	d.hit = nil

	if e.Mods&kit.Button2 != 0 { // VIEW2D_OT_pan, Ctrl: VIEW2D_OT_zoom
		if kit.EvCtrl(e) {
			d.mode = modeZoom
		} else {
			d.mode = modePan
		}

		return 1
	}
	if e.Mods&kit.Button3 != 0 { // kit.Ctrl+RMB: NODE_OT_links_cut
		if kit.EvCtrl(e) {
			d.mode = modeCut
		} else {
			d.mode = modeNone
		}
		d.ncut = 0

		return 1
	}

	ni, input, k, ok := socketAt(editor, e.X, e.Y)
	if ok { // NODE_OT_link
		d.mode = modeLink
		grabSocket(editor, ni, k, input)
		kit.Invalidate(editor)

		return 1
	}

	if ni, k, ok := fieldAt(editor, e.X, e.Y); ok { // a node's number field
		d.hit = editor.node(ni)
		so, _ := sockGet(d.hit, true, k)
		d.mode = modeValue
		d.valueSock = k
		d.valueStart = cAtof(so.Value)

		return 1
	}

	if i := nodeAt(editor, e.X, e.Y); i >= 0 { // NODE_OT_select, then translate
		return pressNode(editor, i, e)
	}
	d.mode = modeBox // tweak on empty space: box select; a click deselects

	return 1
}

// editorLinkGrab records the fixed end of a dragged link.
func editorLinkGrab(editor *NodeEditor, node, k int, input bool) {
	d := &editor.data
	d.pickedFrom = -1
	d.linkNode, d.linkSock = node, k
	d.linkFromOutput = !input
}

// Drag updates the active interaction from pointer motion.
func (editor *NodeEditor) Drag(e *kit.InputEvent) int {
	d := &editor.data

	d.curX, d.curY = e.X, e.Y
	switch d.mode {
	case modePan:
		kit.Relayout(editor)
		d.panx = d.startPanx + float32(e.Dx)
		d.pany = d.startPany + float32(e.Dy)
	case modeZoom:
		f := float32(math.Pow(1.005, float64(e.Dx-e.Dy)))
		d.zoom, d.panx, d.pany = d.startZoom, d.startPanx, d.startPany
		zoomAt(editor, f, d.pressX, d.pressY)
	case modeMove:
		dragNodes(editor, e)
	case modeValue:
		node := d.hit
		so, _ := sockGet(node, true, d.valueSock)
		isInt := so.Type == "int"
		// numedit_but_NUM: floats 0.01 per pixel (Shift: a tenth), ints 1/16
		fac := 0.01
		if isInt {
			fac = 1.0 / 16.0
		} else if kit.EvShift(e) {
			fac = 0.001
		}
		v := d.valueStart + float64(e.Dx)*fac
		if kit.EvCtrl(e) {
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
	kit.Invalidate(editor)

	return 1
}

func dragNodes(editor *NodeEditor, e *kit.InputEvent) {
	kit.Relayout(editor)

	s := scaleOf(editor)
	for _, node := range editor.nodes {
		if node.IsSelected() {
			nx := node.data.dragX0 + float32(e.Dx)/s
			ny := node.data.dragStart + float32(e.Dy)/s
			if kit.EvCtrl(e) { // snapping to the grid
				nx = float32(math.Round(float64(nx/nodeDY))) * nodeDY
				ny = float32(math.Round(float64(ny/nodeDY))) * nodeDY
			}
			node.data.x, node.data.y = nx, ny
		}
	}
}

// Release completes the current link, selection, move or cut action.
func (editor *NodeEditor) Release(e *kit.InputEvent) int {
	d := &editor.data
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
			for _, kid := range editor.nodes {
				if kid.IsSelected() {
					kit.Emit(kid, kit.EvChange, nil, evMoved, 0)
				}
			}
		} else if d.hit != nil && !d.shift { // a click selects only that node
			for _, kid := range editor.nodes {
				selectNode(kid, kid == d.hit)
			}
		}
	case modeBox:
		releaseBox(editor, e)
	case modeCut:
		cutLinks(editor)
	}
	kit.Invalidate(editor)

	return 1
}

// Cancel restores dragged positions, view, input value or a picked-up link.
func (editor *NodeEditor) Cancel() {
	d := &editor.data
	switch d.mode {
	case modeMove:
		for _, kid := range editor.nodes {
			kid.data.x = kid.data.dragX0
			kid.data.y = kid.data.dragStart
		}
	case modePan, modeZoom:
		d.panx, d.pany, d.zoom = d.startPanx, d.startPany, d.startZoom
	case modeValue:
		setInputValue(d.hit, d.valueSock, d.valueStart)
	case modeLink:
		if d.pickedFrom >= 0 { // node_link_cancel: the graph as it was
			addLink(editor, d.pickedFrom, d.pickedOut, d.pickedTo, d.pickedIn)
		}
	}
	d.mode = modeNone
	kit.Relayout(editor)
	kit.Invalidate(editor)
}

// Wheel zooms about the pointer or pans for smooth or modified scrolling.
func (editor *NodeEditor) Wheel(e *kit.InputEvent) int {
	d := &editor.data
	step := 2 * float32(kit.RendererOf(editor).Unit()) // view2d scroll step

	switch {
	case e.WheelY != 0: // MOUSEPAN (view_pan_invoke)
		if kit.EvShift(e) {
			d.panx += e.WheelY
		} else {
			d.pany += e.WheelY
		}
	case kit.EvCtrl(e): // VIEW2D_OT_scroll_right / left
		d.panx += float32(e.Delta) * step
	case kit.EvShift(e): // VIEW2D_OT_scroll_up / down
		d.pany += float32(e.Delta) * step
	default: // VIEW2D_OT_zoom_in / out about the cursor
		f := float32(0.8)
		if e.Delta > 0 {
			f = 1.25
		}
		zoomAt(editor, f, e.X, e.Y)
	}
	kit.Relayout(editor)
	kit.Invalidate(editor)

	return 1
}

// editorGesture is MOUSEZOOM about the fingers or the pointer.
func editorGesture(editor *NodeEditor, e *kit.InputEvent, kind int, amount float32) int {
	if kind != gestureMagnify {
		return 0
	}
	zoomAt(editor, 1+amount, e.X, e.Y)

	return 1
}

// Key handles selection, framing, collapse and delete requests.
func (editor *NodeEditor) Key(e *kit.InputEvent) int {
	k := e.Keysym
	mode := editor.data.mode
	if kit.KeysymIs(k, "x") || kit.KeysymIs(k, "Delete") {
		if mode == modeLink || mode == modeValue {
			return 1 // the drag holds node indices a delete would shift
		}
		kit.Emit(editor, kit.EvChange, nil, evDelete, 0) // NODE_OT_delete

		return 1
	}
	if kit.KeysymIs(k, "a") { // NODE_OT_select_all, Alt: deselect
		for _, kid := range editor.nodes {
			selectNode(kid, !kit.EvAlt(e))
		}
		kit.Invalidate(editor)

		return 1
	}
	if kit.KeysymIs(k, "Home") { // NODE_OT_view_all
		editor.ViewAll()

		return 1
	}
	if kit.KeysymIs(k, "h") && !kit.EvCtrl(e) { // NODE_OT_hide_toggle
		for _, kid := range editor.nodes {
			if kid.IsSelected() {
				toggleCollapse(kid)
			}
		}
		kit.Invalidate(editor)

		return 1
	}

	return 0
}

// Destroy clears the editor’s view and interaction state.
func (widget *NodeEditor) Destroy() {
	for _, in := range widget.data.inputs {
		in.connect(nil)
		in.pending = false
	}
	widget.data = nodeEdit{}
}

// Accept limits the canvas to graph nodes with sockets and graph coordinates.
func (*NodeEditor) Accept(child *kit.Base) bool {
	return kit.Is[*GraphNode](child)
}

// Detach drops links to the departing node and shifts later child indices down.
func (editor *NodeEditor) Detach(child *kit.Base) {
	d := &editor.data
	if d.mode == modeLink || (d.mode == modeValue && d.hit == child.Widget) {
		d.mode = modeNone
	}
	if d.hit == child.Widget {
		d.hit = nil
	}
	idx := slices.Index(editor.Kids, child)
	links := linksGet(editor)
	if idx < 0 || len(links) == 0 {
		return
	}

	keep := links[:0]
	for _, l := range links {
		if l.From == idx || l.To == idx {
			continue
		}
		if l.From > idx {
			l.From--
		}
		if l.To > idx {
			l.To--
		}
		keep = append(keep, l)
	}
	editor.data.dropped = len(links) != len(keep)
	editor.data.pendingLinks = keep
}

// Detached resolves remapped socket indices against the updated child list.
func (widget *NodeEditor) Detached(*kit.Base) {
	d := &widget.data
	if d.pendingLinks == nil {
		return
	}
	links, notify := d.pendingLinks, d.dropped
	d.pendingLinks = nil
	linksSetEx(widget, links, notify)
}

// Measure defaults to 20 by 14 UI units and caps custom height at 1000 units.
func (n *NodeEditor) Measure(rd *kit.Renderer) (int, int) {
	u := rd.Unit()
	h := n.HeightUnits
	if h > 0 {
		if h > 1000 {
			h = 1000
		}

		return 20 * u, int(h * float32(u))
	}

	return 20 * u, 14 * u
}

// Arrange frames the initial view and places widget bodies in window coordinates.
func (n *NodeEditor) Arrange(rd *kit.Renderer) {
	d := &n.data
	measureBodies(n, rd)
	if d.panx < -1e29 && n.W > 0 {
		zoom := d.zoom
		viewAll(n)
		if d.zoom != zoom {
			measureBodies(n, rd)
		}
	}

	for _, kid := range n.nodes {
		x, y, w, h := GraphNodeScreenRect(n, kid)
		if kid.H != kit.IRound(h) {
			kit.Invalidate(n)
		}
		kit.Arrange(kid, kit.IRound(x), kit.IRound(y), kit.IRound(w), kit.IRound(h), rd)
	}
}

func measureBodies(editor *NodeEditor, rd *kit.Renderer) {
	prev := rd.ViewScale
	s := scaleOf(editor)
	rd.ViewScale = s

	for _, kid := range editor.nodes {
		g := &kid.data
		g.bodyHeight = 0
		body := kit.BaseOf(kid.Child(0))
		if body == nil {
			continue
		}
		body.SetLayoutHidden(kid.Collapsed || s <= .3)
		if body.Visible() && !kid.Collapsed {
			_, h := kit.Natural(body, rd)
			g.bodyHeight = float32(h) / s
		}
	}
	rd.ViewScale = prev
}

// Hit gives the topmost node's interactive descendants priority over the canvas.
func (n *NodeEditor) Hit(x, y int) *kit.Base {
	if i := nodeAt(n, x, y); i >= 0 {
		kid := n.node(i)
		if body := kit.BaseOf(kid.Child(0)); body != nil && !kid.Collapsed {
			if target := kit.Hit(body, x, y); target != nil {
				return target
			}
		}
	}

	return &n.Base
}

// CursorAt requests the move cursor only while panning.
func (n *NodeEditor) CursorAt(x, y int) int {
	if n.data.mode == modePan {
		return kit.CursorMove
	}

	return kit.CursorDefault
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
	i = exponentEnd(s, i)
	v, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil {
		return 0
	}

	return v
}

// GraphNode holds sockets, a widget body and geometry in graph coordinates.
type GraphNode struct {
	kit.Base
	kit.LabelText
	kit.ColorField
	kit.Disclosure

	Items []string
	data  gnode
}

// WidgetInfo exposes the node as an accessibility group.
func (*GraphNode) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "graphnode", A11yRole: kit.RoleGroup, Flags: kit.ClsCollapsible}
}

// Accept allows one widget tree in place of kit_nodes.c's serialized controls.
func (widget *GraphNode) Accept(*kit.Base) bool {
	return len(widget.Kids) == 0
}

// Arrange places the body after the output sockets and before the inputs.
func (n *GraphNode) Arrange(rd *kit.Renderer) {
	editor := kit.As[*NodeEditor](n.Parent)
	body := kit.BaseOf(n.Child(0))
	if body == nil || !body.Visible() || n.Collapsed || editor == nil {
		return
	}
	s := scaleOf(editor)
	margin := kit.IRound(nodeDYS * s)
	top := nodeDY + .75*nodeDYS + float32(sockCount(n, false))*(nodeDY+nodeItemSpacingY)
	if inlineOutput(n) {
		top = nodeDY + nodeDYS/2
	}
	h := kit.IRound(n.data.bodyHeight * s)
	prev := rd.ViewScale
	rd.ViewScale = s
	kit.Arrange(body, n.X+margin, n.Y+kit.IRound(top*s), max(0, n.W-2*margin), h, rd)
	rd.ViewScale = prev
}

func toggleCollapse(n *GraphNode) {
	collapsed := !n.Collapsed
	n.SetCollapsed(collapsed)
	kit.Emit(n, kit.EvChange, nil, evCollapse, kit.Btof(collapsed))
}

// NodeEditor edits linked graph nodes in a pannable, zoomable view.
type NodeEditor struct {
	kit.Base
	Items []string
	data  nodeEdit
}

// Draw renders the graph clipped to the editor viewport.
func (n *NodeEditor) Draw(r *kit.Renderer) {
	editorDraw(r, n)
}

// DrawTree draws the graph including its child nodes in a single editor pass.
func (n *NodeEditor) DrawTree(r *kit.Renderer) {
	editorDraw(r, n)
}

// Gesture zooms around the gesture position by a factor of 1+a on magnification.
func (n *NodeEditor) Gesture(e *kit.InputEvent, k int, a float32) int {
	return editorGesture(n, e, k, a)
}

// WidgetInfo identifies an interactive group handling buttons and drags.
func (*NodeEditor) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "nodeeditor",
		A11yRole: kit.RoleGroup,
		Flags:    kit.ClsInteractive | kit.ClsButtons | kit.ClsDrags,
	}
}

func (e *NodeEditor) node(i int) *GraphNode {
	return e.Kids[i].Widget.(*GraphNode)
}

func (e *NodeEditor) nodes(yield func(int, *GraphNode) bool) {
	for i, child := range e.Kids {
		if !yield(i, child.Widget.(*GraphNode)) {
			return
		}
	}
}

func drawNodeFrame(rd *kit.Renderer, node *GraphNode, x, y, w, h, hh, s float32) {
	g := &node.data
	rad := float32(basisRad) * s
	selected := node.IsSelected()
	// node_draw_shadow
	shadow := [4]float32{0, 0, 0, 0.25}
	rd.RoundBox(x-1*s, y+1*s, w+2*s, h+2*s, rad+s, kit.CnrAll, shadow)
	// body (TH_NODE) and header (the node class color)
	body := kit.RGBA(rd.Theme.NodeBody)
	head := node.Color
	head[3] = 1
	rd.RoundBox(x, y, w, h, rad, kit.CnrAll, body)
	corners := kit.CnrTL | kit.CnrTR
	if node.Collapsed {
		corners = kit.CnrAll
	}
	rd.RoundBox(x, y, w, hh, rad, corners, head)
	// the outline: node_outline, or select / active
	var line [4]float32

	switch {
	case g.active && selected:
		line = kit.RGBA(rd.Theme.NodeActive)
	case selected:
		line = kit.RGBA(rd.Theme.NodeSelected)
	default:
		line = kit.RGBA(rd.Theme.NodeOutline)
	}
	wb := gpu.WidgetBase{
		Rect:    [4]float32{x, y, w, h},
		Rad:     rad,
		Radi:    rad - 1,
		Corners: kit.CnrAll,
		Outline: line,
	}
	if selected {
		wb.Pixelsize = 1.5 * rd.Scale()
	} else {
		wb.Pixelsize = 1
	}
	rd.R.WidgetBase(&wb)
}

func drawNodeSockets(rd *kit.Renderer, editor *NodeEditor, node *GraphNode, index int, x, w, hh, s float32) {
	// sockets and their rows
	for pass := range 2 {
		input := pass == 1

		count := sockCount(node, input)
		for k := range count {
			so, _ := sockGet(node, input, k)
			cy := sy(editor, socketY(node, input, k))
			if !node.Collapsed && s > 0.3 {
				m := float32(nodeDYS) * s // content margin
				row := kit.R(int(x+m), int(cy-hh*0.5), int(w-2*m), int(hh))
				drawSocketLabel(rd, editor, index, k, input, so, row)
			}
			sx0 := x + w
			if input {
				sx0 = x
			}
			drawSocket(rd, sx0, cy, so.Type, s)
		}
	}
}

func drawSocketLabel(rd *kit.Renderer, editor *NodeEditor, index, k int, input bool, so Sock, row kit.Rect) {
	_, linked := inputLinked(editor, index, k)
	if input && so.Value != "" && !linked {
		drawInputField(rd, row, so.Name, so.Value)
	} else {
		lc := rd.Theme.Text
		align := kit.AlignRight
		if input {
			align = kit.AlignLeft
		}
		rd.TextInPad(row, so.Name, lc, align, false, 0)
	}
}

func grabSocket(editor *NodeEditor, ni, k int, input bool) {
	d := &editor.data
	if input {
		if old, linked := inputLinked(editor, ni, k); linked {
			// pick up the link from the input: drag it from its output
			d.linkNode, d.linkSock = old.From, old.Out
			d.linkFromOutput = true
			d.pickedFrom, d.pickedOut = old.From, old.Out
			d.pickedTo, d.pickedIn = old.To, old.In
			removeInputLink(editor, ni, k)
		} else {
			editorLinkGrab(editor, ni, k, input)
		}
	} else {
		editorLinkGrab(editor, ni, k, input)
	}
}

func pressNode(editor *NodeEditor, i int, e *kit.InputEvent) int {
	d := &editor.data
	node := editor.node(i)
	g := &node.data
	cx, cy, size := nodeChevron(node, sx(editor, g.x), sy(editor, g.y), scaleOf(editor))
	if kit.FAbs(float32(e.X)-cx) < size/2 && kit.FAbs(float32(e.Y)-cy) < size/2 {
		toggleCollapse(node)
		d.mode = modeNone
		kit.Invalidate(editor)

		return 1
	}
	if kit.EvShift(e) {
		selectNode(node, !node.IsSelected() || !g.active)
	} else if !node.IsSelected() {
		for _, kid := range editor.nodes {
			selectNode(kid, kid == node)
		}
	}
	if node.IsSelected() {
		setActive(editor, node)
	}
	raiseNode(editor, i)
	d.hit = node
	d.mode = modeMove

	for _, kid := range editor.nodes { // remember where they began
		kid.data.dragX0 = kid.data.x
		kid.data.dragStart = kid.data.y
	}
	kit.Invalidate(editor)

	return 1
}

func releaseBox(editor *NodeEditor, e *kit.InputEvent) {
	d := &editor.data
	if !e.Dragged {
		for _, kid := range editor.nodes {
			selectNode(kid, false)
		}

		return
	}
	x0 := gxOf(editor, float32(min(d.pressX, e.X)))
	x1 := gxOf(editor, float32(max(d.pressX, e.X)))
	y0 := gyOf(editor, float32(min(d.pressY, e.Y)))

	y1 := gyOf(editor, float32(max(d.pressY, e.Y)))
	for _, kid := range editor.nodes {
		g := &kid.data
		in := g.x < x1 && g.x+g.width > x0 && g.y < y1 && g.y+nodeHeight(kid) > y0
		if in {
			selectNode(kid, true)
		} else if !d.shift {
			selectNode(kid, false)
		}
	}
}

func exponentEnd(s string, i int) int {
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

	return i
}
