// SPDX-License-Identifier: GPL-3.0-or-later

// Package frame arranges children with pack, grid or place geometry.
package frame

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/geometry"
)

const gridMax = 64

type frameData struct {
	colWeight, rowWeight [gridMax]float32
	colMin, rowMin       [gridMax]int
}

// Frame lays out children using pack, grid, or place geometry.
type Frame struct {
	NoPropagate bool
	kit.Base
	kit.Background
	kit.Caption
	Padding int

	data frameData
}

// New creates a frame node.
func New(children ...kit.Widget) *Frame {
	w := &Frame{}
	kit.InitBase(w, &w.Background, &w.Caption)

	for _, child := range children {
		w.Add(child)
	}

	return w
}

// WidgetInfo returns the frame widget's class metadata.
func (*Frame) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "frame"}
}

// Destroy clears grid weights and minimum sizes.
func (w *Frame) Destroy() {
	w.data = frameData{}
}

// SetGridWeight sets the extra space weight and minimum size of one grid track.
func (n *Frame) SetGridWeight(columnAxis, index int, weight float64, minsize int) {
	if n == nil || index < 0 || index >= gridMax {
		return
	}
	d := &n.data
	if columnAxis != 0 {
		d.colWeight[index] = float32(weight)
		d.colMin[index] = minsize
	} else {
		d.rowWeight[index] = float32(weight)
		d.rowMin[index] = minsize
	}
	kit.Relayout(n)
}

func frameHeaderH(n *Frame) int {
	if n.Text != "" {
		return kit.IRound(1.25 * float32(kit.RendererOf(n).Unit()))
	}

	return 0
}

func frameInsets(n *Frame) (l, t, r, b int) {
	p := n.Padding

	return p, p + frameHeaderH(n), p, p
}

func padSum(p [2]int) int {
	return p[0] + p[1]
}

// packRequest is Tk ComputePackRequest.
func packRequest(rd *kit.Renderer, n *Frame) (int, int) {
	width, height, maxw, maxh := 0, 0, 0, 0

	for _, c := range n.Kids {
		if !geometry.Managed(c, kit.GeomPack) {
			continue
		}
		cw, ch := geometry.ChildSize(rd, c)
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

func xExpansion(rd *kit.Renderer, n *Frame, from, cavityW int) int {
	num, minExp := 0, cavityW

	for _, c := range n.Kids[from:] {
		if !geometry.Managed(c, kit.GeomPack) {
			continue
		}
		cw, _ := geometry.ChildSize(rd, c)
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

func yExpansion(rd *kit.Renderer, n *Frame, from, cavityH int) int {
	num, minExp := 0, cavityH

	for _, c := range n.Kids[from:] {
		if !geometry.Managed(c, kit.GeomPack) {
			continue
		}
		_, ch := geometry.ChildSize(rd, c)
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
	size = kit.ClampI(size, 0, available)
	if leading {
		return origin, size, origin + size
	}

	return origin + available - size, size, origin
}

// doPack is Tk ArrangePacking.
func doPack(rd *kit.Renderer, n *Frame, x0, y0, w, h int) {
	cx, cy, cw, ch := x0, y0, w, h

	for i, c := range n.Kids {
		if !geometry.Managed(c, kit.GeomPack) {
			continue
		}
		g := c.Geom
		rw, rh := geometry.ChildSize(rd, c)
		var fx, fy, fw, fh int
		if g.Side <= 1 {
			fw = cw
			fh = rh + padSum(g.Pady)
			if g.Expand != 0 {
				fh += yExpansion(rd, n, i, ch)
			}
			fx = cx
			fy, fh, cy = packAxis(cy, ch, fh, g.Side == 0)
			ch -= fh
		} else {
			fw = rw + padSum(g.Padx)
			fh = ch
			if g.Expand != 0 {
				fw += xExpansion(rd, n, i, cw)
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

		x := fx + g.Padx[0] + geometry.AnchorOffset(g.Anchor, aw-ww, kit.AnchorW, kit.AnchorE)
		y := fy + g.Pady[0] + geometry.AnchorOffset(g.Anchor, ah-hh, kit.AnchorN, kit.AnchorS)
		kit.Arrange(c, x, y, ww, hh, rd)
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

func gridSizes(rd *kit.Renderer, n *Frame) (colw, rowh [gridMax]int, ncols, nrows int) {
	d := &n.data
	// single-span children first, then spanning ones grow the last cell
	for pass := range 2 {
		for _, c := range n.Kids {
			if !geometry.Managed(c, kit.GeomGrid) {
				continue
			}
			g := c.Geom
			c0, r0 := kit.ClampI(g.Column, 0, gridMax-1), kit.ClampI(g.Row, 0, gridMax-1)
			cs := kit.ClampI(g.Columnspan, 1, gridMax-c0)
			rs := kit.ClampI(g.Rowspan, 1, gridMax-r0)
			ncols = max(ncols, c0+cs)
			nrows = max(nrows, r0+rs)
			cw, ch := geometry.ChildSize(rd, c)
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

func gridRequest(rd *kit.Renderer, n *Frame) (int, int) {
	colw, rowh, nc, nr := gridSizes(rd, n)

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

func doGrid(rd *kit.Renderer, n *Frame, x0, y0, w, h int) {
	d := &n.data
	colw, rowh, nc, nr := gridSizes(rd, n)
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
		if !geometry.Managed(c, kit.GeomGrid) {
			continue
		}
		g := c.Geom
		c0, r0 := kit.ClampI(g.Column, 0, gridMax-1), kit.ClampI(g.Row, 0, gridMax-1)
		c1, r1 := min(nc, c0+g.Columnspan), min(nr, r0+g.Rowspan)
		cx, cy := colx[c0]+g.Padx[0], rowy[r0]+g.Pady[0]
		cw := max(0, colx[c1]-colx[c0]-padSum(g.Padx))
		ch := max(0, rowy[r1]-rowy[r0]-padSum(g.Pady))
		rw, rh := geometry.ChildSize(rd, c)
		st := g.Sticky
		ww := min(rw, cw)
		if st&kit.AnchorW != 0 && st&kit.AnchorE != 0 {
			ww = cw
		}
		hh := min(rh, ch)
		if st&kit.AnchorN != 0 && st&kit.AnchorS != 0 {
			hh = ch
		}
		kit.Arrange(c, cx+geometry.AnchorOffset(st, cw-ww, kit.AnchorW, kit.AnchorE),
			cy+geometry.AnchorOffset(st, ch-hh, kit.AnchorN, kit.AnchorS), ww, hh, rd)
	}
}

// Measure accounts for the header, padding, and propagated child sizes.
func (n *Frame) Measure(rd *kit.Renderer) (int, int) {
	l, t, r, b := frameInsets(n)
	pw, ph, gw, gh := 0, 0, 0, 0
	if !n.NoPropagate {
		pw, ph = packRequest(rd, n)
		gw, gh = gridRequest(rd, n)
	}
	width, height := max(pw, gw), max(ph, gh)
	if frameHeaderH(n) != 0 {
		width = max(width, int(rd.TextWidth(n.Text, false))+2*rd.Unit())
	}

	return width + l + r, height + t + b
}

// Arrange applies each child's geometry manager inside the frame insets.
func (n *Frame) Arrange(rd *kit.Renderer) {
	l, t, r, b := frameInsets(n)
	x0, y0 := n.X+l, n.Y+t
	w := max(0, n.W-l-r)
	h := max(0, n.H-t-b)
	doPack(rd, n, x0, y0, w, h)
	doGrid(rd, n, x0, y0, w, h)

	for _, c := range n.Kids {
		if geometry.Managed(c, kit.GeomPlace) {
			geometry.Place(rd, c, x0, y0, w, h)
		} else if c.Geom == nil || c.Geom.Manager == kit.GeomNone {
			c.X, c.Y, c.W, c.H = 0, 0, 0, 0 // unmanaged: not shown (Tk)
		}
	}
}

// Draw paints the frame background and optional header.
func (n *Frame) Draw(rd *kit.Renderer) {
	hh := frameHeaderH(n)
	if hh != 0 { // LabelFrame / QGroupBox: a Blender panel (header + body)
		rad := rd.ThemeSnapshot().PanelRoundness * 0.5 * float32(rd.Unit())
		rd.RoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rad, kit.CnrAll,
			kit.RGBA(rd.Theme.PanelBack))
		rd.RoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(hh), rad, kit.CnrTL|kit.CnrTR,
			kit.RGBA(rd.Theme.PanelHeader))
		tr := kit.R(n.X+int(0.4*float32(rd.Unit())), n.Y, n.W, hh)
		rd.TextIn(tr, n.Text, rd.Theme.Text, kit.AlignLeft, false)
	} else if n.HasBG {
		rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), n.BG)
	}
}

// Hit checks managed children in reverse paint order before the frame.
func (w *Frame) Hit(x, y int) *kit.Base {
	n := w.BaseWidget()
	if child := geometry.Hit(n, x, y); child != nil {
		return child
	}
	if n.EventsEnabled() {
		return n
	}

	return nil
}

// DrawTree paints the frame and clips managed children to its bounds.
func (w *Frame) DrawTree(rd *kit.Renderer) {
	geometry.DrawTree(rd, &w.Base)
}

// SetPadding sets the inset between the frame and its children in pixels.
func (n *Frame) SetPadding(px int) {
	n.Stale()
	n.Padding = px
	n.Relayout()
}

// SetNoPropagate prevents child sizes from determining the frame's natural size.
func (n *Frame) SetNoPropagate(on bool) {
	n.UpdateStyle(&n.NoPropagate, on, true)
}
