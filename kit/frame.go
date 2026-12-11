// Frames with Tk's geometry managers (pack, grid, place), radio buttons
// and the canvas display list. Faithful port of kit/intern/kit_frame.c.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"

	"github.com/emad-elsaid/bui-go/gpu"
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
func SetGeomManager(n *Node, manager int) {
	geomEnsure(n).Manager = manager
	relayout(n)
}

// GeomManager is BK_geom_manager.
func GeomManager(n *Node) int {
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
	case "reqwidth":
		g.Reqw = iv
	case "reqheight":
		g.Reqh = iv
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
	if fresh || old != *g { // unchanged: no relayout
		relayout(n)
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
func textItemOrigin(it *CanvasItem, p []float32, ox, oy, size, tw float32, rX, rY *float32) {
	asc := size * 0.72
	*rX = ox + p[0] - float32(anchorOff(it.Anchor, int(tw), AnchorW, AnchorE))
	*rY = oy + p[1] + asc - float32(anchorOff(it.Anchor, int(asc), AnchorN, AnchorS))
}

// -- frame -------------------------------------------------------------

const gridMax = 64

type frameData struct {
	colWeight, rowWeight [gridMax]float32
	colMin, rowMin       [gridMax]int
}

func frameInit(n *Node) { n.Ext = &frameData{} }
func frameFree(n *Node) { n.Ext = nil }

// FrameGridWeight is BK_frame_grid_weight.
func FrameGridWeight(n *Node, columnAxis, index int, weight float64, minsize int) {
	if !SameClass(n, frameClass) || index < 0 || index >= gridMax {
		return
	}
	d := n.Ext.(*frameData)
	if columnAxis != 0 {
		d.colWeight[index] = float32(weight)
		d.colMin[index] = minsize
	} else {
		d.rowWeight[index] = float32(weight)
		d.rowMin[index] = minsize
	}
	relayout(n)
}

func frameHeaderH(n *Node) int {
	if n.Text != "" {
		return IRound(1.25 * float32(Unit()))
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

func padSum(p [2]int) int { return p[0] + p[1] }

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
			fh = ClampI(fh, 0, ch)
			fx = cx
			if g.Side == 0 {
				fy = cy
				cy += fh
			} else {
				fy = cy + ch - fh
			}
			ch -= fh
		} else {
			fw = rw + padSum(g.Padx)
			fh = ch
			if g.Expand != 0 {
				fw += rd.xExpansion(n, i, cw)
			}
			fw = ClampI(fw, 0, cw)
			fy = cy
			if g.Side == 2 {
				fx = cx
				cx += fw
			} else {
				fx = cx + cw - fw
			}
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
		Arrange(c, fx+g.Padx[0]+anchorOff(g.Anchor, aw-ww, AnchorW, AnchorE),
			fy+g.Pady[0]+anchorOff(g.Anchor, ah-hh, AnchorN, AnchorS), ww, hh, rd)
	}
}

func (rd *Renderer) gridSizes(n *Node) (colw, rowh [gridMax]int, ncols, nrows int) {
	d := n.Ext.(*frameData)
	// single-span children first, then spanning ones grow the last cell
	for pass := 0; pass < 2; pass++ {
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
			cw += padSum(g.Padx)
			ch += padSum(g.Pady)
			if pass == 0 && cs == 1 {
				colw[c0] = max(colw[c0], cw)
			}
			if pass == 0 && rs == 1 {
				rowh[r0] = max(rowh[r0], ch)
			}
			if pass == 1 && cs > 1 {
				sum := 0
				for k := c0; k < c0+cs; k++ {
					sum += colw[k]
				}
				if sum < cw {
					colw[c0+cs-1] += cw - sum
				}
			}
			if pass == 1 && rs > 1 {
				sum := 0
				for k := r0; k < r0+rs; k++ {
					sum += rowh[k]
				}
				if sum < ch {
					rowh[r0+rs-1] += ch - sum
				}
			}
		}
	}
	for k := 0; k < ncols; k++ {
		colw[k] = max(colw[k], d.colMin[k])
	}
	for k := 0; k < nrows; k++ {
		rowh[k] = max(rowh[k], d.rowMin[k])
	}
	return
}

func (rd *Renderer) gridRequest(n *Node) (int, int) {
	colw, rowh, nc, nr := rd.gridSizes(n)
	rw, rh := 0, 0
	for k := 0; k < nc; k++ {
		rw += colw[k]
	}
	for k := 0; k < nr; k++ {
		rh += rowh[k]
	}
	return rw, rh
}

func distribute(sizes []int, weights []float32, extra int) {
	total := float32(0)
	for _, w := range weights {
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
	d := n.Ext.(*frameData)
	colw, rowh, nc, nr := rd.gridSizes(n)
	if nc == 0 {
		return
	}
	sw, sh := 0, 0
	for k := 0; k < nc; k++ {
		sw += colw[k]
	}
	for k := 0; k < nr; k++ {
		sh += rowh[k]
	}
	distribute(colw[:nc], d.colWeight[:], w-sw)
	distribute(rowh[:nr], d.rowWeight[:], h-sh)
	var colx, rowy [gridMax + 1]int
	colx[0] = x0
	for k := 0; k < nc; k++ {
		colx[k+1] = colx[k] + colw[k]
	}
	rowy[0] = y0
	for k := 0; k < nr; k++ {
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
		ww := rw
		if st&AnchorW != 0 && st&AnchorE != 0 {
			ww = cw
		} else {
			ww = min(rw, cw)
		}
		hh := rh
		if st&AnchorN != 0 && st&AnchorS != 0 {
			hh = ch
		} else {
			hh = min(rh, ch)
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

func (rd *Renderer) frameMeasure(n *Node) (int, int) {
	l, t, r, b := frameInsets(n)
	pw, ph, gw, gh := 0, 0, 0, 0
	if n.Flags&NFNopropagate == 0 {
		pw, ph = rd.packRequest(n)
		gw, gh = rd.gridRequest(n)
	}
	w, h := max(pw, gw), max(ph, gh)
	if frameHeaderH(n) != 0 {
		w = max(w, int(rd.TextWidth(n.Text, false))+2*Unit())
	}
	return w + l + r, h + t + b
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

func (rd *Renderer) frameDraw(n *Node) {
	hh := frameHeaderH(n)
	if hh != 0 { // LabelFrame / QGroupBox: a Blender panel (header + body)
		rad := rd.Theme.PanelRoundness * 0.5 * float32(Unit())
		rd.frameRoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rad, CnrAll,
			RGBA(rd.Theme.PanelBack))
		rd.frameRoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(hh), rad, CnrTL|CnrTR,
			RGBA(rd.Theme.PanelHeader))
		tr := R(n.X+int(0.4*float32(Unit())), n.Y, n.W, hh)
		rd.TextIn(tr, n.Text, rd.Theme.Text, AlignLeft, false)
	} else if n.Flags&NFHasBG != 0 {
		rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), n.Color)
	}
}

// frameRoundBox is bk_roundbox: fill and outline in one, corners honored.
func (rd *Renderer) frameRoundBox(x, y, w, h, rad float32, corners int, c [4]float32) {
	rd.R.WidgetBase(&gpu.WidgetBase{
		Rect: [4]float32{x, y, w, h}, Rad: rad, Radi: rad, Corners: corners,
		Inner1: c, Inner2: c, Outline: c, Pixelsize: 1,
	})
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
	n.Class.Draw(rd, n)
	rd.ClipPush(n.X, n.Y, n.W, n.H+2) // children never spill out (Tk)
	for _, c := range n.Kids {
		if geomShown(c) {
			DrawTree(c, rd)
		}
	}
	rd.ClipPop()
}

func kidsHit(n *Node, x, y int) *Node {
	for i := len(n.Kids) - 1; i >= 0; i-- {
		c := n.Kids[i]
		if geomShown(c) {
			if f := Hit(c, x, y); f != nil {
				return f
			}
		}
	}
	return nil
}

func frameHit(n *Node, x, y int) *Node {
	if f := kidsHit(n, x, y); f != nil {
		return f
	}
	if n.Flags&NFEvents != 0 {
		return n
	}
	return nil
}

// frameTreeBehaviour is the DrawTree shared by frames and canvases.
type frameTreeBehaviour struct{}

func (frameTreeBehaviour) DrawTree(rd *Renderer, n *Node) { rd.frameDrawTree(n) }

// frameBehaviour is the frame class.
type frameBehaviour struct{ frameTreeBehaviour }

func (frameBehaviour) ClassName() string { return "frame" }
func (frameBehaviour) Init(n *Node)      { frameInit(n) }
func (frameBehaviour) Free(n *Node)      { frameFree(n) }
func (frameBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.frameMeasure(n)
}
func (frameBehaviour) Arrange(rd *Renderer, n *Node) { rd.frameArrange(n) }
func (frameBehaviour) Draw(rd *Renderer, n *Node)    { rd.frameDraw(n) }
func (frameBehaviour) Hit(n *Node, x, y int) *Node   { return frameHit(n, x, y) }

var frameClass = NewClass(frameBehaviour{}, ClassMeta{})

func init() {
	RegisterClass(frameClass)
	RegisterClass(radioClass)
	RegisterClass(canvasClass)
}
