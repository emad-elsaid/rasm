// Frames with Tk's geometry managers (pack, grid, place)
// and the canvas display list. Faithful port of kit/intern/kit_frame.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"math"
	"slices"
)

// -- geometry managers (Tk pack/grid/place, Qt layouts) ---------------

// Geometry managers (BK_GEOM_*).
const (
	GeomNone = iota
	GeomPack
	GeomGrid
	GeomPlace
)

// Anchors (BK_ANCHOR_*).
const (
	AnchorN = 1
	AnchorS = 2
	AnchorW = 4
	AnchorE = 8
)

const (
	hasW  = 1
	hasH  = 2
	hasRW = 4
	hasRH = 8
)

func geomEnsure(n *Node) *Geom {
	if n.Geom == nil {
		n.Geom = &Geom{Rowspan: 1, Columnspan: 1}
	}

	return n.Geom
}

// SetGeomManager is BK_geom_set_manager.
func (n *Node) SetGeomManager(manager int) {
	geomEnsure(n).Manager = manager
	Relayout(n)
}

// GeomManager is BK_geom_manager.
func (n *Node) GeomManager() int {
	if n.Geom == nil {
		return GeomNone
	}

	return n.Geom.Manager
}

// GeomSet is BK_geom_set: a geometry-manager property, relayout on change.
func GeomSet(n *Node, key string, v float64) {
	fresh := n.Geom == nil
	g := geomEnsure(n)
	old := *g
	iv := int(math.Floor(v + 0.5))
	g.setGeometry(key, v, iv)
	if fresh || old != *g {
		Relayout(n)
	}
}

func (g *Geom) setGeometry(key string, v float64, iv int) {
	switch key {
	case "side":
		g.Side = iv
	case "fill":
		g.Fill = iv
	case "expand":
		g.Expand = iv
	case "anchor":
		g.Anchor = iv

	case "padx0":
		g.Padx[0] = iv
	case "padx1":
		g.Padx[1] = iv
	case "pady0":
		g.Pady[0] = iv
	case "pady1":
		g.Pady[1] = iv
	case "ipadx":
		g.Ipadx = iv
	case "ipady":
		g.Ipady = iv

	case "row":
		g.Row = iv
	case "column":
		g.Column = iv
	case "rowspan":
		g.Rowspan = max(1, iv)
	case "columnspan":
		g.Columnspan = max(1, iv)
	case "sticky":
		g.Sticky = iv
	case "reqwidth":
		g.Reqw = iv
	case "reqheight":
		g.Reqh = iv
	default:
		g.setPlacement(key, v, iv)
	}
}

func (g *Geom) setPlacement(key string, v float64, iv int) {
	switch key {
	case "x":
		g.X = float32(v)
	case "y":
		g.Y = float32(v)
	case "relx":
		g.Relx = float32(v)
	case "rely":
		g.Rely = float32(v)
	case "width":
		g.Width = float32(v)
		g.Has |= hasW
	case "height":
		g.Height = float32(v)
		g.Has |= hasH
	case "relwidth":
		g.Relwidth = float32(v)
		g.Has |= hasRW
	case "relheight":
		g.Relheight = float32(v)
		g.Has |= hasRH
	case "reset_place":
		g.X, g.Y, g.Relx, g.Rely = 0, 0, 0, 0
		g.Has = 0

	case "clipx":
		g.Clip[0] = iv
		g.HasClip = true
	case "clipy":
		g.Clip[1] = iv
		g.HasClip = true
	case "clipw":
		g.Clip[2] = iv
		g.HasClip = true
	case "cliph":
		g.Clip[3] = iv
		g.HasClip = true
	case "noclip":
		g.HasClip = false
	}
}

// GeomGet is BK_geom_get.
func GeomGet(n *Node, key string) float64 {
	g := n.Geom
	if g == nil {
		return 0
	}

	switch key {
	case "manager":
		return float64(g.Manager)
	case "side":
		return float64(g.Side)
	case "fill":
		return float64(g.Fill)
	case "expand":
		return float64(g.Expand)
	case "anchor":
		return float64(g.Anchor)
	case "row":
		return float64(g.Row)
	case "column":
		return float64(g.Column)
	case "rowspan":
		return float64(g.Rowspan)
	case "columnspan":
		return float64(g.Columnspan)
	case "sticky":
		return float64(g.Sticky)
	case "reqwidth":
		return float64(g.Reqw)
	case "reqheight":
		return float64(g.Reqh)
	}

	return 0
}

func (rd *Renderer) childReq(c *Node) (int, int) {
	w, h := Natural(c, rd)
	if c.Geom != nil {
		w += 2 * c.Geom.Ipadx
		h += 2 * c.Geom.Ipady
	}

	return w, h
}

// anchorOff is anchor_off: the offset inside spare space for an anchor.
func anchorOff(anchor, extra, loBit, hiBit int) int {
	lo, hi := anchor&loBit != 0, anchor&hiBit != 0
	if lo && !hi {
		return 0
	}
	if hi && !lo {
		return extra
	}

	return extra / 2
}

// textItemOrigin is text_item_origin: a text item's baseline from its anchor.
func textItemOrigin(it *CanvasItem, p []float32, ox, oy, size, tw float32) (x, y float32) {
	asc := size * 0.72
	x = ox + p[0] - float32(anchorOff(it.Anchor, int(tw), AnchorW, AnchorE))
	y = oy + p[1] + asc - float32(anchorOff(it.Anchor, int(asc), AnchorN, AnchorS))

	return x, y
}

// -- frame -------------------------------------------------------------

const gridMax = 64

type frameData struct {
	colWeight, rowWeight [gridMax]float32
	colMin, rowMin       [gridMax]int
}

// Frame lays out children using pack, grid, or place geometry.
type Frame struct {
	Base
	data frameData
}

// WidgetInfo returns the frame widget's class metadata.
func (*Frame) WidgetInfo() Metadata {
	return Metadata{Name: "frame"}
}

// Destroy clears grid weights and minimum sizes.
func (w *Frame) Destroy() {
	w.data = frameData{}
}

// FrameGridWeight is BK_frame_grid_weight.
func FrameGridWeight(n *Node, columnAxis, index int, weight float64, minsize int) {
	if !Is[*Frame](n) || index < 0 || index >= gridMax {
		return
	}
	d := &n.Widget.(*Frame).data
	if columnAxis != 0 {
		d.colWeight[index] = float32(weight)
		d.colMin[index] = minsize
	} else {
		d.rowWeight[index] = float32(weight)
		d.rowMin[index] = minsize
	}
	Relayout(n)
}

func frameHeaderH(n *Node) int {
	if n.Text != "" {
		return IRound(1.25 * float32(RendererOf(n).Unit()))
	}

	return 0
}

func frameInsets(n *Node) (l, t, r, b int) {
	p := n.Padding

	return p, p + frameHeaderH(n), p, p
}

func geomManaged(c *Node, manager int) bool {
	return c.Visible() && c.Geom != nil && c.Geom.Manager == manager
}

func padSum(p [2]int) int {
	return p[0] + p[1]
}

// packRequest is Tk ComputePackRequest.
func (rd *Renderer) packRequest(n *Node) (int, int) {
	width, height, maxw, maxh := 0, 0, 0, 0

	for _, c := range n.Kids {
		if !geomManaged(c, GeomPack) {
			continue
		}
		cw, ch := rd.childReq(c)
		g := c.Geom
		if g.Side <= 1 { // top / bottom
			maxw = max(maxw, cw+padSum(g.Padx)+width)
			height += ch + padSum(g.Pady)
		} else {
			maxh = max(maxh, ch+padSum(g.Pady)+height)
			width += cw + padSum(g.Padx)
		}
	}

	return max(maxw, width), max(maxh, height)
}

func (rd *Renderer) xExpansion(n *Node, from, cavityW int) int {
	num, minExp := 0, cavityW

	for _, c := range n.Kids[from:] {
		if !geomManaged(c, GeomPack) {
			continue
		}
		cw, _ := rd.childReq(c)
		childW := cw + padSum(c.Geom.Padx)
		if c.Geom.Side <= 1 {
			if num != 0 {
				minExp = min(minExp, (cavityW-childW)/num)
			}
		} else {
			cavityW -= childW
			if c.Geom.Expand != 0 {
				num++
			}
		}
	}
	if num != 0 {
		minExp = min(minExp, cavityW/num)
	}

	return max(0, minExp)
}

func (rd *Renderer) yExpansion(n *Node, from, cavityH int) int {
	num, minExp := 0, cavityH

	for _, c := range n.Kids[from:] {
		if !geomManaged(c, GeomPack) {
			continue
		}
		_, ch := rd.childReq(c)
		childH := ch + padSum(c.Geom.Pady)
		if c.Geom.Side >= 2 {
			if num != 0 {
				minExp = min(minExp, (cavityH-childH)/num)
			}
		} else {
			cavityH -= childH
			if c.Geom.Expand != 0 {
				num++
			}
		}
	}
	if num != 0 {
		minExp = min(minExp, cavityH/num)
	}

	return max(0, minExp)
}

func packAxis(origin, available, size int, leading bool) (int, int, int) {
	size = ClampI(size, 0, available)
	if leading {
		return origin, size, origin + size
	}

	return origin + available - size, size, origin
}

// doPack is Tk ArrangePacking.
func (rd *Renderer) doPack(n *Node, x0, y0, w, h int) {
	cx, cy, cw, ch := x0, y0, w, h

	for i, c := range n.Kids {
		if !geomManaged(c, GeomPack) {
			continue
		}
		g := c.Geom
		rw, rh := rd.childReq(c)
		var fx, fy, fw, fh int
		if g.Side <= 1 {
			fw = cw
			fh = rh + padSum(g.Pady)
			if g.Expand != 0 {
				fh += rd.yExpansion(n, i, ch)
			}
			fx = cx
			fy, fh, cy = packAxis(cy, ch, fh, g.Side == 0)
			ch -= fh
		} else {
			fw = rw + padSum(g.Padx)
			fh = ch
			if g.Expand != 0 {
				fw += rd.xExpansion(n, i, cw)
			}
			fy = cy
			fx, fw, cx = packAxis(cx, cw, fw, g.Side == 2)
			cw -= fw
		}

		aw := max(0, fw-padSum(g.Padx))
		ah := max(0, fh-padSum(g.Pady))
		ww := rw
		if g.Fill&1 != 0 || rw > aw {
			ww = aw
		}
		hh := rh
		if g.Fill&2 != 0 || rh > ah {
			hh = ah
		}

		x := fx + g.Padx[0] + anchorOff(g.Anchor, aw-ww, AnchorW, AnchorE)
		y := fy + g.Pady[0] + anchorOff(g.Anchor, ah-hh, AnchorN, AnchorS)
		Arrange(c, x, y, ww, hh, rd)
	}
}

func growGridSpan(sizes []int, need, pass int) {
	if pass == 0 {
		if len(sizes) == 1 {
			sizes[0] = max(sizes[0], need)
		}

		return
	}
	if len(sizes) == 1 {
		return
	}

	sum := 0
	for _, size := range sizes {
		sum += size
	}
	if sum < need {
		sizes[len(sizes)-1] += need - sum
	}
}

func (rd *Renderer) gridSizes(n *Node) (colw, rowh [gridMax]int, ncols, nrows int) {
	d := &n.Widget.(*Frame).data
	// single-span children first, then spanning ones grow the last cell
	for pass := range 2 {
		for _, c := range n.Kids {
			if !geomManaged(c, GeomGrid) {
				continue
			}
			g := c.Geom
			c0, r0 := ClampI(g.Column, 0, gridMax-1), ClampI(g.Row, 0, gridMax-1)
			cs := ClampI(g.Columnspan, 1, gridMax-c0)
			rs := ClampI(g.Rowspan, 1, gridMax-r0)
			ncols = max(ncols, c0+cs)
			nrows = max(nrows, r0+rs)
			cw, ch := rd.childReq(c)
			growGridSpan(colw[c0:c0+cs], cw+padSum(g.Padx), pass)
			growGridSpan(rowh[r0:r0+rs], ch+padSum(g.Pady), pass)
		}
	}

	for k := range ncols {
		colw[k] = max(colw[k], d.colMin[k])
	}

	for k := range nrows {
		rowh[k] = max(rowh[k], d.rowMin[k])
	}

	return colw, rowh, ncols, nrows
}

func (rd *Renderer) gridRequest(n *Node) (int, int) {
	colw, rowh, nc, nr := rd.gridSizes(n)

	rw, rh := 0, 0
	for k := range nc {
		rw += colw[k]
	}

	for k := range nr {
		rh += rowh[k]
	}

	return rw, rh
}

func distribute(sizes []int, weights []float32, extra int) {
	total := float32(0)
	for _, w := range weights[:len(sizes)] { // only the used columns weigh
		total += w
	}
	if extra <= 0 || total <= 0 {
		return
	}
	given, last := 0, -1

	for k := range sizes {
		if weights[k] > 0 {
			add := int(float32(extra) * weights[k] / total)
			sizes[k] += add
			given += add
			last = k
		}
	}
	if last >= 0 {
		sizes[last] += extra - given // rounding remainder
	}
}

func (rd *Renderer) doGrid(n *Node, x0, y0, w, h int) {
	d := &n.Widget.(*Frame).data
	colw, rowh, nc, nr := rd.gridSizes(n)
	if nc == 0 {
		return
	}

	sw, sh := 0, 0
	for k := range nc {
		sw += colw[k]
	}

	for k := range nr {
		sh += rowh[k]
	}
	distribute(colw[:nc], d.colWeight[:], w-sw)
	distribute(rowh[:nr], d.rowWeight[:], h-sh)
	var colx, rowy [gridMax + 1]int

	colx[0] = x0
	for k := range nc {
		colx[k+1] = colx[k] + colw[k]
	}

	rowy[0] = y0
	for k := range nr {
		rowy[k+1] = rowy[k] + rowh[k]
	}

	for _, c := range n.Kids {
		if !geomManaged(c, GeomGrid) {
			continue
		}
		g := c.Geom
		c0, r0 := ClampI(g.Column, 0, gridMax-1), ClampI(g.Row, 0, gridMax-1)
		c1, r1 := min(nc, c0+g.Columnspan), min(nr, r0+g.Rowspan)
		cx, cy := colx[c0]+g.Padx[0], rowy[r0]+g.Pady[0]
		cw := max(0, colx[c1]-colx[c0]-padSum(g.Padx))
		ch := max(0, rowy[r1]-rowy[r0]-padSum(g.Pady))
		rw, rh := rd.childReq(c)
		st := g.Sticky
		ww := min(rw, cw)
		if st&AnchorW != 0 && st&AnchorE != 0 {
			ww = cw
		}
		hh := min(rh, ch)
		if st&AnchorN != 0 && st&AnchorS != 0 {
			hh = ch
		}
		Arrange(c, cx+anchorOff(st, cw-ww, AnchorW, AnchorE),
			cy+anchorOff(st, ch-hh, AnchorN, AnchorS), ww, hh, rd)
	}
}

func (rd *Renderer) doPlace(c *Node, x0, y0, pw, ph int) {
	g := c.Geom
	rw, rh := rd.childReq(c)
	x := g.Relx*float32(pw) + g.X
	y := g.Rely*float32(ph) + g.Y
	ww := g.Relwidth*float32(pw) + g.Width
	hh := g.Relheight*float32(ph) + g.Height
	if g.Has&(hasW|hasRW) == 0 {
		ww = float32(rw)
	}
	if g.Has&(hasH|hasRH) == 0 {
		hh = float32(rh)
	}
	// place defaults to nw
	a := g.Anchor
	if a == 0 {
		a = AnchorN | AnchorW
	}
	x -= float32(anchorOff(a, int(ww), AnchorW, AnchorE))
	y -= float32(anchorOff(a, int(hh), AnchorN, AnchorS))
	Arrange(c, x0+int(x), y0+int(y), int(ww), int(hh), rd)
}

// Measure accounts for the header, padding, and propagated child sizes.
func (f *Frame) Measure(rd *Renderer) (int, int) {
	n := f.BaseWidget()
	l, t, r, b := frameInsets(n)
	pw, ph, gw, gh := 0, 0, 0, 0
	if n.Flags&NFNopropagate == 0 {
		pw, ph = rd.packRequest(n)
		gw, gh = rd.gridRequest(n)
	}
	width, height := max(pw, gw), max(ph, gh)
	if frameHeaderH(n) != 0 {
		width = max(width, int(rd.TextWidth(n.Text, false))+2*rd.Unit())
	}

	return width + l + r, height + t + b
}

func (rd *Renderer) frameArrange(n *Node) {
	l, t, r, b := frameInsets(n)
	x0, y0 := n.X+l, n.Y+t
	w := max(0, n.W-l-r)
	h := max(0, n.H-t-b)
	rd.doPack(n, x0, y0, w, h)
	rd.doGrid(n, x0, y0, w, h)

	for _, c := range n.Kids {
		if geomManaged(c, GeomPlace) {
			rd.doPlace(c, x0, y0, w, h)
		} else if c.Geom == nil || c.Geom.Manager == GeomNone {
			c.X, c.Y, c.W, c.H = 0, 0, 0, 0 // unmanaged: not shown (Tk)
		}
	}
}

func geomShown(c *Node) bool {
	return c.Visible() && c.Geom != nil && c.Geom.Manager != GeomNone
}

// Draw paints the frame background and optional header.
func (w *Frame) Draw(rd *Renderer) {
	n := w.BaseWidget()
	hh := frameHeaderH(n)
	if hh != 0 { // LabelFrame / QGroupBox: a Blender panel (header + body)
		rad := rd.ThemeSnapshot().PanelRoundness * 0.5 * float32(rd.Unit())
		rd.RoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rad, CnrAll,
			RGBA(rd.Theme.PanelBack))
		rd.RoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(hh), rad, CnrTL|CnrTR,
			RGBA(rd.Theme.PanelHeader))
		tr := R(n.X+int(0.4*float32(rd.Unit())), n.Y, n.W, hh)
		rd.TextIn(tr, n.Text, rd.Theme.Text, AlignLeft, false)
	} else if n.Flags&NFHasBG != 0 {
		rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), n.Color)
	}
}

// frameDrawTree is shared by frames and canvases: own drawing, then managed
// children clipped to the widget (Tk children never spill out).
func (rd *Renderer) frameDrawTree(n *Node) {
	if !n.Visible() {
		return
	}
	r := R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}
	if c, ok := n.Widget.(Drawer); ok {
		c.Draw(rd)
	}
	rd.ClipPush(n.X, n.Y, n.W, n.H+2) // children never spill out (Tk)
	drawFilteredKids(n, rd, geomShown)
	rd.ClipPop()
}

func kidsHit(n *Node, x, y int) *Node {
	for _, c := range slices.Backward(n.Kids) {
		if geomShown(c) {
			if f := Hit(c, x, y); f != nil {
				return f
			}
		}
	}

	return nil
}

// Hit checks managed children in reverse paint order before the frame.
func (w *Frame) Hit(x, y int) *Node {
	n := w.BaseWidget()
	if child := kidsHit(n, x, y); child != nil {
		return child
	}
	if n.Flags&NFEvents != 0 {
		return n
	}

	return nil
}

// Arrange applies each child's geometry manager inside the frame insets.
func (w *Frame) Arrange(rd *Renderer) {
	n := w.BaseWidget()
	rd.frameArrange(n)
}

// DrawTree paints the frame and clips managed children to its bounds.
func (w *Frame) DrawTree(rd *Renderer) {
	n := w.BaseWidget()
	rd.frameDrawTree(n)
}
