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
		g.Rowspan = maxi(1, iv)
	case "columnspan":
		g.Columnspan = maxi(1, iv)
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
	if n.Class != frameClass || index < 0 || index >= gridMax {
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
		return iround(1.25 * float32(Unit()))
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
			maxw = maxi(maxw, cw+padSum(g.Padx)+width)
			height += ch + padSum(g.Pady)
		} else {
			maxh = maxi(maxh, ch+padSum(g.Pady)+height)
			width += cw + padSum(g.Padx)
		}
	}
	return maxi(maxw, width), maxi(maxh, height)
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
				minExp = mini(minExp, (cavityW-childW)/num)
			}
		} else {
			cavityW -= childW
			if c.Geom.Expand != 0 {
				num++
			}
		}
	}
	if num != 0 {
		minExp = mini(minExp, cavityW/num)
	}
	return maxi(0, minExp)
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
				minExp = mini(minExp, (cavityH-childH)/num)
			}
		} else {
			cavityH -= childH
			if c.Geom.Expand != 0 {
				num++
			}
		}
	}
	if num != 0 {
		minExp = mini(minExp, cavityH/num)
	}
	return maxi(0, minExp)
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
			fh = clampi(fh, 0, ch)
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
			fw = clampi(fw, 0, cw)
			fy = cy
			if g.Side == 2 {
				fx = cx
				cx += fw
			} else {
				fx = cx + cw - fw
			}
			cw -= fw
		}
		aw := maxi(0, fw-padSum(g.Padx))
		ah := maxi(0, fh-padSum(g.Pady))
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
			c0, r0 := clampi(g.Column, 0, gridMax-1), clampi(g.Row, 0, gridMax-1)
			cs := clampi(g.Columnspan, 1, gridMax-c0)
			rs := clampi(g.Rowspan, 1, gridMax-r0)
			ncols = maxi(ncols, c0+cs)
			nrows = maxi(nrows, r0+rs)
			cw, ch := rd.childReq(c)
			cw += padSum(g.Padx)
			ch += padSum(g.Pady)
			if pass == 0 && cs == 1 {
				colw[c0] = maxi(colw[c0], cw)
			}
			if pass == 0 && rs == 1 {
				rowh[r0] = maxi(rowh[r0], ch)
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
		colw[k] = maxi(colw[k], d.colMin[k])
	}
	for k := 0; k < nrows; k++ {
		rowh[k] = maxi(rowh[k], d.rowMin[k])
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
		c0, r0 := clampi(g.Column, 0, gridMax-1), clampi(g.Row, 0, gridMax-1)
		c1, r1 := mini(nc, c0+g.Columnspan), mini(nr, r0+g.Rowspan)
		cx, cy := colx[c0]+g.Padx[0], rowy[r0]+g.Pady[0]
		cw := maxi(0, colx[c1]-colx[c0]-padSum(g.Padx))
		ch := maxi(0, rowy[r1]-rowy[r0]-padSum(g.Pady))
		rw, rh := rd.childReq(c)
		st := g.Sticky
		ww := rw
		if st&AnchorW != 0 && st&AnchorE != 0 {
			ww = cw
		} else {
			ww = mini(rw, cw)
		}
		hh := rh
		if st&AnchorN != 0 && st&AnchorS != 0 {
			hh = ch
		} else {
			hh = mini(rh, ch)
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
	w, h := maxi(pw, gw), maxi(ph, gh)
	if frameHeaderH(n) != 0 {
		w = maxi(w, int(rd.TextWidth(n.Text, false))+2*Unit())
	}
	return w + l + r, h + t + b
}

func (rd *Renderer) frameArrange(n *Node) {
	l, t, r, b := frameInsets(n)
	x0, y0 := n.X+l, n.Y+t
	w := maxi(0, n.W-l-r)
	h := maxi(0, n.H-t-b)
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

// -- radio button ------------------------------------------------------

func radioPress(n *Node, e *InputEvent) int {
	if n.Value == 0 {
		n.SetValue(1) // a radio only ever turns itself on
	}
	return 1
}

func (rd *Renderer) radioMeasure(n *Node) (int, int) {
	return Unit() + int(rd.TextWidth(n.Label, false)) + Pad(), Unit()
}

func (rd *Renderer) radioDraw(n *Node) {
	r := n.nodeRect()
	st := 0
	if !n.Enabled() {
		st = STDisabled
	} else if n.Hovered() {
		st = STHover
	}
	if n.Value != 0 {
		st |= STSelect
	}
	var w WCol
	WidgetState(&w, &rd.Theme.Option, st)
	w.Roundness = 0.5 // round option box
	box := r
	rd.WidgetOptionbut(&w, &box, st&^STSelect) // no checkmark: a dot instead
	if n.Value != 0 {
		s := float32(r.H())
		cx := float32(r.Xmin) + s*0.5 - (s-2*Px())/6
		cy := float32(r.Ymin) + s*0.5
		dot := RGBA(w.Item)
		rd.R.Circle(cx, cy, s*0.14, 0, dot)
	}
	tc := rd.Theme.Option.Text
	if !n.Enabled() {
		tc[3] /= 2
	}
	box.Xmin -= Pad() / 2
	rd.TextIn(box, n.Label, tc, AlignLeft, false)
}

func radioToText(n *Node) (string, bool) {
	if n.Value != 0 {
		return "1", true
	}
	return "0", true
}

// radioBehaviour is the radio class.
type radioBehaviour struct{}

func (radioBehaviour) ClassName() string { return "radio" }
func (radioBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.radioMeasure(n)
}
func (radioBehaviour) Draw(rd *Renderer, n *Node)       { rd.radioDraw(n) }
func (radioBehaviour) Press(n *Node, e *InputEvent) int { return radioPress(n, e) }
func (radioBehaviour) ToText(n *Node) (string, bool)    { return radioToText(n) }

var radioClass = NewClass(radioBehaviour{}, ClassMeta{A11yRole: RoleRadio, Flags: ClsInteractive})

// -- canvas (display list) --------------------------------------------

// Canvas item types (BK_ITEM_*).
const (
	ItemRect = iota
	ItemOval
	ItemLine
	ItemPolygon
	ItemText
	ItemArc
	ItemImage
	ItemRoundrect
	ItemEffect
	ItemPass
	ItemShadow
)

// Image fit modes (BK_FIT_*).
const (
	FitFill = iota
	FitContain
	FitCover
	FitNone
	FitScaleDown
)

// CanvasItem is BKCanvasItem. Go owns the coords slice and the text; a
// gpu.Pixmap replaces the C's rgba/imbuf/src image references.
type CanvasItem struct {
	ID                  int
	Type                int
	Coords              []float32
	Fill, Outline       [4]float32
	Width, Radius, Size float32
	Start, Extent       float32
	Text                string
	Anchor              int
	Pixmap              *gpu.Pixmap // image items, and an effect's fallback
	RGBA                []byte      // straight RGBA pixels, iw*ih*4 (copied)
	IW, IH              int
	Hidden              int
	TextFlags           int
	ClipOn              int
	Clip                [4]float32
	Family              string
	Fit                 int
	Frame               int
	NoHit               int
	Fade                float32
	Effect              int
	EffectInputs        []int
	EffectFloats        []float32
	NEffectFloats       int
	EffectTarget        int
}

func itemIsImage(it *CanvasItem) bool {
	return it.Type == ItemImage || it.Type == ItemEffect
}

type cItem struct {
	it     CanvasItem
	coords []float32
	img    *gpu.Pixmap
	fx     []float32
}

type canvasData struct {
	items      []cItem
	idx        map[int]int
	idxValid   bool
	damagedPx  int64
	allDamaged bool
	hitItems   bool
}

func canvasInit(n *Node) { n.Ext = &canvasData{} }
func canvasFree(n *Node) { n.Ext = nil }

func canvasOf(n *Node) *canvasData { return n.Ext.(*canvasData) }

// canvasFind is canvas_find: the item's position, -1 when absent.
func canvasFind(d *canvasData, id int) int {
	if !d.idxValid {
		d.idx = make(map[int]int, len(d.items))
		for i := range d.items {
			if _, ok := d.idx[d.items[i].it.ID]; !ok {
				d.idx[d.items[i].it.ID] = i // duplicate id: the first one wins
			}
		}
		d.idxValid = true
	}
	if i, ok := d.idx[id]; ok && i < len(d.items) && d.items[i].it.ID == id {
		return i
	}
	return -1
}

func pixmapFromRGBA(rgba []byte, iw, ih int) *gpu.Pixmap {
	if iw <= 0 || ih <= 0 || len(rgba) < iw*ih*4 {
		return nil
	}
	px := make([]uint32, iw*ih)
	for i := 0; i < iw*ih; i++ {
		a := uint32(rgba[4*i+3])
		if a == 255 {
			px[i] = 0xFF000000 | uint32(rgba[4*i])<<16 | uint32(rgba[4*i+1])<<8 | uint32(rgba[4*i+2])
			continue
		}
		// x * a / 255, rounded (imb_premultiply_rgba)
		r := uint32(rgba[4*i])*a + 128
		g := uint32(rgba[4*i+1])*a + 128
		b := uint32(rgba[4*i+2])*a + 128
		r = (r + (r >> 8)) >> 8
		g = (g + (g >> 8)) >> 8
		b = (b + (b >> 8)) >> 8
		px[i] = a<<24 | r<<16 | g<<8 | b
	}
	return &gpu.Pixmap{W: iw, H: ih, Format: gpu.PixmapARGB, PX: px}
}

// citemAssign is citem_assign: copy `item`, reusing its coordinate buffer.
func citemAssign(c *cItem, item *CanvasItem) {
	c.it = *item
	c.coords = append(c.coords[:0], item.Coords...)
	c.it.Coords = c.coords
	c.it.RGBA = nil
	c.it.Pixmap = nil
	nf := 0
	if (item.Type == ItemEffect || item.Type == ItemPass) && len(item.EffectFloats) > 0 {
		nf = clampi(item.NEffectFloats, 0, len(item.EffectFloats))
	}
	if nf > 0 {
		c.fx = append(c.fx[:0], item.EffectFloats[:nf]...)
	} else {
		c.fx = c.fx[:0]
	}
	c.it.EffectFloats = c.fx
	c.it.NEffectFloats = nf
	sources := 0
	if item.Pixmap != nil {
		sources++
	}
	if len(item.RGBA) > 0 {
		sources++
	}
	if !itemIsImage(item) || sources != 1 {
		c.img = nil
	} else if item.Pixmap != nil {
		c.img = item.Pixmap
	} else {
		c.img = pixmapFromRGBA(item.RGBA, item.IW, item.IH)
	}
}

// citemImageBox is citem_image_box: an image item's box in canvas space.
func citemImageBox(ci *cItem, b *[4]float32) bool {
	it := &ci.it
	p := it.Coords
	if len(p) >= 4 {
		b[0] = fminf(p[0], p[2])
		b[1] = fminf(p[1], p[3])
		b[2] = fabsf(p[2] - p[0])
		b[3] = fabsf(p[3] - p[1])
		return b[2] > 0 && b[3] > 0
	}
	if len(p) < 2 || ci.img == nil || ci.img.W <= 0 || ci.img.H <= 0 {
		return false
	}
	w, h := ci.img.W, ci.img.H
	b[0] = p[0] - float32(anchorOff(it.Anchor, w, AnchorW, AnchorE))
	b[1] = p[1] - float32(anchorOff(it.Anchor, h, AnchorN, AnchorS))
	b[2] = float32(w)
	b[3] = float32(h)
	return true
}

func fabsf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// citemBBoxEx is citem_bbox_ex; tight is where the item is (hits), not
// where it may draw (damage).
func (rd *Renderer) citemBBoxEx(ci *cItem, b *[4]float32, tight bool) bool {
	it := &ci.it
	p := it.Coords
	if len(p) < 2 {
		return false
	}
	x0, x1, y0, y1 := p[0], p[0], p[1], p[1]
	for k := 2; k+1 < len(p); k += 2 {
		x0 = fminf(x0, p[k])
		x1 = fmaxf(x1, p[k])
		y0 = fminf(y0, p[k+1])
		y1 = fmaxf(y1, p[k+1])
	}
	var m float32
	if tight {
		if it.Type == ItemLine {
			m = fmaxf(it.Width*0.5, 3)
		}
	} else {
		m = 1
		if it.Width > 0 {
			m = it.Width
		}
		m += 3
	}
	if it.Type == ItemShadow && !tight {
		m = 3*it.Width + 2 // a Gaussian's reach (3 sigma)
	}
	if it.Type == ItemText {
		// an empty string still has a degenerate box, as the C
		size := it.Size
		if size <= 0 {
			size = rd.FontSize()
		}
		tw := rd.canvasTextWidth(it, it.Text, size)
		var x, base float32
		textItemOrigin(it, p, 0, 0, size, tw, &x, &base)
		if tight {
			x0, x1 = x, x+tw
			y0, y1 = base-size*0.85, base+size*0.25
			m = 0
		} else {
			x0, x1 = x-size, x+tw+size
			y0, y1 = base-size*1.5, base+size*0.75
			m = 2
		}
	} else if itemIsImage(it) {
		var ib [4]float32
		if !citemImageBox(ci, &ib) {
			return false
		}
		x0, y0 = ib[0], ib[1]
		x1, y1 = ib[0]+ib[2], ib[1]+ib[3]
		m = 2
	}
	b[0], b[1], b[2], b[3] = x0-m, y0-m, x1+m, y1+m
	return true
}

func (rd *Renderer) canvasTextWidth(it *CanvasItem, s string, size float32) float32 {
	if w, ok := gpu.MeasureText(it.Family, it.TextFlags, size, s); ok {
		return w
	}
	return float32(len(s)) * size * 0.55
}

func canvasAllDamaged(n *Node) bool {
	d := canvasOf(n)
	if d.allDamaged {
		return true
	}
	ctx := n.Ctx()
	return ctx != nil && ctx.FullDirty
}

func canvasDamageAll(n *Node) {
	canvasOf(n).allDamaged = true
	invalidate(n)
}

func (rd *Renderer) canvasDamage(n *Node, ci *cItem) {
	if canvasAllDamaged(n) {
		return
	}
	ctx := n.Ctx()
	var b [4]float32
	if ctx == nil || n.W <= 0 || n.H <= 0 || !rd.citemBBoxEx(ci, &b, false) {
		canvasDamageAll(n)
		return
	}
	ox := float32(n.X - n.ScrollX)
	oy := float32(n.Y - n.Scroll)
	x0 := maxi(n.X, int(floorf(ox+b[0])))
	y0 := maxi(n.Y, int(floorf(oy+b[1])))
	x1 := mini(n.X+n.W, int(math.Ceil(float64(ox+b[2]))))
	y1 := mini(n.Y+n.H, int(math.Ceil(float64(oy+b[3]))))
	if x1 > x0 && y1 > y0 {
		d := canvasOf(n)
		d.damagedPx += int64(x1-x0) * int64(y1-y0)
		if d.damagedPx*2 > int64(n.W)*int64(n.H) {
			canvasDamageAll(n)
			return
		}
		ctx.dirtyRect(R(x0, y0, x1-x0, y1-y0))
	}
}

func (rd *Renderer) canvasStore(n *Node, item *CanvasItem, replace bool) {
	if n.Class != canvasClass {
		return
	}
	d := canvasOf(n)
	i := -1
	if replace {
		i = canvasFind(d, item.ID)
	}
	if i < 0 {
		d.items = append(d.items, cItem{})
		i = len(d.items) - 1
		d.idxValid = false
	} else {
		rd.canvasDamage(n, &d.items[i]) // where it was
	}
	citemAssign(&d.items[i], item)
	rd.canvasDamage(n, &d.items[i]) // where it is
}

// CanvasSetItem is BK_canvas_set_item: insert or replace by id.
func CanvasSetItem(n *Node, item *CanvasItem) { nodeRD(n).canvasStore(n, item, true) }

// CanvasAddItem is BK_canvas_add_item: no id lookup.
func CanvasAddItem(n *Node, item *CanvasItem) { nodeRD(n).canvasStore(n, item, false) }

// citemImageSame replaces citem_image_same. The C compares the source
// file's path; Go has no src decoding (ARCHITECTURE deviation 40), so a
// borrowed pixmap's pointer is the identity. Copied RGBA buffers always
// redraw, as the C's rgba/video buffers do.
func citemImageSame(c *cItem, it *CanvasItem) bool {
	return it.Pixmap != nil && len(it.RGBA) == 0 && c.img == it.Pixmap &&
		c.it.Fit == it.Fit && c.it.Frame == it.Frame && c.it.Fade == it.Fade
}

func citemSame(c *cItem, it *CanvasItem) bool {
	o := &c.it
	// an image that is the same is not redrawn either; buffers always are
	if it.Type == ItemEffect || it.Type == ItemPass ||
		(itemIsImage(it) && !citemImageSame(c, it)) ||
		o.Type != it.Type || o.ID != it.ID ||
		len(o.Coords) != len(it.Coords) || o.Hidden != it.Hidden || o.Anchor != it.Anchor ||
		o.TextFlags != it.TextFlags || o.ClipOn != it.ClipOn || o.Family != it.Family ||
		o.Width != it.Width || o.Radius != it.Radius || o.Size != it.Size ||
		o.Start != it.Start || o.Extent != it.Extent || o.NoHit != it.NoHit ||
		o.Fill != it.Fill || o.Outline != it.Outline || o.Clip != it.Clip ||
		o.Text != it.Text {
		return false
	}
	for k := range o.Coords {
		if o.Coords[k] != it.Coords[k] {
			return false
		}
	}
	return true
}

// CanvasPutItem is BK_canvas_put_item: overwrite at index (index == count
// appends), then truncate.
func CanvasPutItem(n *Node, index int, item *CanvasItem) {
	if n.Class != canvasClass {
		return
	}
	d := canvasOf(n)
	rd := nodeRD(n)
	index = clampi(index, 0, len(d.items))
	if index == len(d.items) {
		d.items = append(d.items, cItem{})
	} else if canvasAllDamaged(n) {
		// redrawn anyway: assign without comparing
	} else if citemSame(&d.items[index], item) {
		return // the same item: nothing to redraw
	} else {
		rd.canvasDamage(n, &d.items[index]) // where it was
	}
	citemAssign(&d.items[index], item)
	rd.canvasDamage(n, &d.items[index]) // where it is
	d.idxValid = false                  // ids may have changed
}

// CanvasTruncate is BK_canvas_truncate.
func CanvasTruncate(n *Node, count int) {
	if n.Class != canvasClass {
		return
	}
	d := canvasOf(n)
	rd := nodeRD(n)
	for i := maxi(0, count); i < len(d.items); i++ {
		rd.canvasDamage(n, &d.items[i])
	}
	if count < 0 {
		count = 0
	}
	if count < len(d.items) {
		for i := count; i < len(d.items); i++ {
			d.items[i] = cItem{} // release dropped refs, as citem_free
		}
		d.items = d.items[:count]
	}
	d.idxValid = false
}

// CanvasDelete is BK_canvas_delete; id < 0 drops all.
func CanvasDelete(n *Node, id int) {
	d := canvasOf(n)
	rd := nodeRD(n)
	if id < 0 {
		d.items = d.items[:0]
		d.idxValid = false
		invalidate(n)
		return
	}
	for {
		i := canvasFind(d, id)
		if i < 0 {
			return
		}
		rd.canvasDamage(n, &d.items[i])
		copy(d.items[i:], d.items[i+1:])
		d.items[len(d.items)-1] = cItem{} // release the dropped ref
		d.items = d.items[:len(d.items)-1]
		d.idxValid = false
	}
}

// CanvasRaise is BK_canvas_raise.
func CanvasRaise(n *Node, id int, toTop bool) {
	d := canvasOf(n)
	i := canvasFind(d, id)
	if i < 0 {
		return
	}
	tmp := d.items[i]
	d.items = append(d.items[:i], d.items[i+1:]...)
	if toTop {
		d.items = append(d.items, tmp)
	} else {
		d.items = append(d.items, cItem{})
		copy(d.items[1:], d.items[:len(d.items)-1])
		d.items[0] = tmp
	}
	d.idxValid = false
	rd := nodeRD(n)
	if toTop {
		rd.canvasDamage(n, &d.items[len(d.items)-1])
	} else {
		rd.canvasDamage(n, &d.items[0])
	}
}

// CanvasCount is BK_canvas_count.
func CanvasCount(n *Node) int { return len(canvasOf(n).items) }

func (rd *Renderer) canvasMeasure(n *Node) (int, int) { return 10 * Unit(), 5 * Unit() }

func drawPolyline(r *gpu.Raster, pts []float32, npts int, ox, oy float32, c [4]float32,
	width float32, closed bool) {
	for k := 0; k+1 < npts; k++ {
		r.Line(ox+pts[2*k], oy+pts[2*k+1], ox+pts[2*k+2], oy+pts[2*k+3], width, c)
	}
	if closed && npts > 2 {
		r.Line(ox+pts[2*npts-2], oy+pts[2*npts-1], ox+pts[0], oy+pts[1], width, c)
	}
}

func citemImageAlpha(it *CanvasItem) float32 {
	return 1 - clampf(it.Fade, 0, 1)
}

func (rd *Renderer) citemImageResolve(ci *cItem, ox, oy float32, out *[4]float32) bool {
	if !(citemImageAlpha(&ci.it) > 0) || ci.img == nil {
		return false
	}
	var b [4]float32
	if !citemImageBox(ci, &b) {
		return false
	}
	b[0] += ox
	b[1] += oy
	c := rd.Clip
	if b[0]+b[2] <= float32(c[0]) || b[0] >= float32(c[2]) ||
		b[1]+b[3] <= float32(c[1]) || b[1] >= float32(c[3]) {
		return false
	}
	*out = b
	return true
}

// canvasItemDraw is canvas_item_draw: draw one item into the raster.
func (rd *Renderer) canvasItemDraw(ci *cItem, ox, oy float32) {
	r := rd.R
	it := &ci.it
	if it.Hidden != 0 {
		return
	}
	p := it.Coords
	lw := it.Width
	if lw <= 0 {
		lw = 1
	}
	fill := it.Fill[3] > 0
	outline := it.Outline[3] > 0
	switch it.Type {
	case ItemRect, ItemRoundrect:
		if len(p) < 4 {
			return
		}
		x0 := fminf(p[0], p[2])
		y0 := fminf(p[1], p[3])
		w := fabsf(p[2] - p[0])
		h := fabsf(p[3] - p[1])
		if (it.Type == ItemRoundrect || it.Radius > 0) && fill && !outline {
			r.RoundRect(ox+x0, oy+y0, w, h, it.Radius, it.Fill)
		} else if it.Type == ItemRoundrect || it.Radius > 0 {
			wb := gpu.WidgetBase{
				Rect:      [4]float32{ox + x0, oy + y0, w, h},
				Rad:       it.Radius,
				Radi:      fmaxf(0, it.Radius-lw),
				Corners:   CnrAll,
				Pixelsize: lw,
			}
			if fill {
				wb.Inner1, wb.Inner2 = it.Fill, it.Fill
			}
			if outline {
				wb.Outline = it.Outline
			}
			r.WidgetBase(&wb)
		} else {
			if fill {
				r.FillRect(ox+x0, oy+y0, w, h, it.Fill)
			}
			if outline {
				r.FrameRect(ox+x0, oy+y0, w, h, lw, it.Outline)
			}
		}
	case ItemShadow:
		if len(p) < 8 || !fill {
			return
		}
		shape := [4]float32{ox + fminf(p[0], p[2]), oy + fminf(p[1], p[3]),
			fabsf(p[2] - p[0]), fabsf(p[3] - p[1])}
		box := [4]float32{ox + fminf(p[4], p[6]), oy + fminf(p[5], p[7]),
			fabsf(p[6] - p[4]), fabsf(p[7] - p[5])}
		r.BoxShadow(shape, it.Radius, it.Width, it.Fill, box, it.Size)
	case ItemOval:
		if len(p) < 4 {
			return
		}
		cx := ox + (p[0]+p[2])*0.5
		cy := oy + (p[1]+p[3])*0.5
		rx := fabsf(p[2]-p[0]) * 0.5
		ry := fabsf(p[3]-p[1]) * 0.5
		if fill {
			r.Ellipse(cx, cy, rx, ry, 0, it.Fill)
		}
		if outline {
			r.Ellipse(cx, cy, rx, ry, lw, it.Outline)
		}
	case ItemLine:
		c := it.Outline
		if it.Fill[3] > 0 {
			c = it.Fill
		}
		drawPolyline(r, p, len(p)/2, ox, oy, c, lw, false)
	case ItemPolygon:
		np := len(p) / 2
		if np >= 3 && fill {
			pts := make([][2]float32, np)
			for k := 0; k < np; k++ {
				pts[k] = [2]float32{ox + p[2*k], oy + p[2*k+1]}
			}
			r.Polygon(pts, it.Fill)
		}
		if outline {
			drawPolyline(r, p, np, ox, oy, it.Outline, lw, true)
		}
	case ItemArc:
		if len(p) < 4 {
			return
		}
		cx := ox + (p[0]+p[2])*0.5
		cy := oy + (p[1]+p[3])*0.5
		rx := fabsf(p[2]-p[0]) * 0.5
		ry := fabsf(p[3]-p[1]) * 0.5
		const seg = 48
		var pts [seg + 2][2]float32
		pts[0] = [2]float32{cx, cy}
		for k := 0; k <= seg; k++ {
			a := (it.Start + it.Extent*float32(k)/seg) * 3.14159265 / 180
			pts[k+1] = [2]float32{cx + rx*float32(math.Cos(float64(a))),
				cy - ry*float32(math.Sin(float64(a)))}
		}
		if fill {
			r.Polygon(pts[:], it.Fill)
		}
		if outline {
			for k := 1; k <= seg; k++ {
				r.Line(pts[k][0], pts[k][1], pts[k+1][0], pts[k+1][1], lw, it.Outline)
			}
		}
	case ItemText:
		if it.Text == "" || len(p) < 2 {
			return
		}
		c := it.Outline
		if it.Fill[3] > 0 {
			c = it.Fill
		}
		size := it.Size
		if size <= 0 {
			size = rd.FontSize()
		}
		tw := float32(0)
		if it.Anchor&AnchorW == 0 { // the width only moves centred / right text
			tw = rd.canvasTextWidth(it, it.Text, size)
		}
		var x, y float32
		textItemOrigin(it, p, ox, oy, size, tw, &x, &y)
		r.SetFont(it.Family, it.TextFlags)
		r.DrawText(floorf(x+0.5), floorf(y+0.5), it.Text, size, c)
	case ItemEffect, ItemImage:
		var b [4]float32
		if rd.citemImageResolve(ci, ox, oy, &b) {
			r.DrawImage(b[0], b[1], b[2], b[3], ci.img, nil, citemImageAlpha(it), 0)
		}
	}
}

func (rd *Renderer) canvasDraw(n *Node) {
	if n.Flags&NFHasBG != 0 {
		rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), n.Color)
	}
	d := canvasOf(n)
	d.damagedPx = 0
	d.allDamaged = false
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	ox := float32(n.X - n.ScrollX)
	oy := float32(n.Y - n.Scroll)
	clip := rd.Clip
	region := maxi(0, clip[2]-clip[0]) * maxi(0, clip[3]-clip[1])
	small := region*4 < n.W*n.H // a damage rectangle, not the canvas
	for i := range d.items {
		ci := &d.items[i]
		it := &ci.it
		if it.Type == ItemPass { // effects and passes wait for the GPU phase
			continue
		}
		var b [4]float32
		if small && rd.citemBBoxEx(ci, &b, false) &&
			(ox+b[2] < float32(clip[0]) || ox+b[0] >= float32(clip[2]) ||
				oy+b[3] < float32(clip[1]) || oy+b[1] >= float32(clip[3])) {
			continue // entirely outside the region being redrawn
		}
		if it.ClipOn != 0 { // overflow: hidden / scroll containers
			rd.ClipPush(int(floorf(ox+it.Clip[0])), int(floorf(oy+it.Clip[1])),
				int(math.Ceil(float64(it.Clip[2]))), int(math.Ceil(float64(it.Clip[3]))))
			rd.canvasItemDraw(ci, ox, oy)
			rd.ClipPop()
		} else {
			rd.canvasItemDraw(ci, ox, oy)
		}
	}
	rd.ClipPop()
}

// canvasArrange places place-managed children at canvas coordinates,
// scrolled with the items.
func (rd *Renderer) canvasArrange(n *Node) {
	for _, c := range n.Kids {
		if geomManaged(c, GeomPlace) {
			rd.doPlace(c, n.X-n.ScrollX, n.Y-n.Scroll, n.W, n.H)
		} else {
			c.X, c.Y, c.W, c.H = 0, 0, 0, 0
		}
	}
}

// canvasHit is canvas_hit: children first; then the canvas itself, or
// only inside an item when `hititems` is set.
func canvasHit(n *Node, x, y int) *Node {
	f := kidsHit(n, x, y)
	if f != nil || n.Flags&NFEvents == 0 {
		return f
	}
	d := canvasOf(n)
	if !d.hitItems {
		return n
	}
	px := float32(x - (n.X - n.ScrollX))
	py := float32(y - (n.Y - n.Scroll))
	rd := nodeRD(n)
	for i := len(d.items) - 1; i >= 0; i-- {
		it := &d.items[i].it
		var b [4]float32
		if it.Hidden == 0 && it.NoHit == 0 && rd.citemBBoxEx(&d.items[i], &b, true) &&
			px >= b[0] && px < b[2] && py >= b[1] && py < b[3] {
			if it.ClipOn != 0 && (px < it.Clip[0] || px >= it.Clip[0]+it.Clip[2] ||
				py < it.Clip[1] || py >= it.Clip[1]+it.Clip[3]) {
				continue
			}
			return n
		}
	}
	return nil
}

func canvasSetNum(n *Node, key string, v float64) bool {
	if key == "hititems" {
		canvasOf(n).hitItems = v != 0
		return true
	}
	return false
}

// canvasBehaviour is the canvas class.
type canvasBehaviour struct{ frameTreeBehaviour }

func (canvasBehaviour) ClassName() string { return "canvas" }
func (canvasBehaviour) Init(n *Node)      { canvasInit(n) }
func (canvasBehaviour) Free(n *Node)      { canvasFree(n) }
func (canvasBehaviour) SetNum(n *Node, key string, v float64) bool {
	return canvasSetNum(n, key, v)
}
func (canvasBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.canvasMeasure(n)
}
func (canvasBehaviour) Arrange(rd *Renderer, n *Node) { rd.canvasArrange(n) }
func (canvasBehaviour) Draw(rd *Renderer, n *Node)    { rd.canvasDraw(n) }
func (canvasBehaviour) Hit(n *Node, x, y int) *Node   { return canvasHit(n, x, y) }

var canvasClass = NewClass(canvasBehaviour{}, ClassMeta{})

func init() {
	RegisterClass(frameClass)
	RegisterClass(radioClass)
	RegisterClass(canvasClass)
}
