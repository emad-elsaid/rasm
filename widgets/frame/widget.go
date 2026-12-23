// SPDX-License-Identifier: GPL-3.0-or-later

// Package frame arranges children with pack, grid or place
package frame

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
)

type track struct {
	weight  float32
	minimum int
}

type gridAxis struct {
	indices []uint
	sizes   []int
	weights []float32
	total   int
}

// Frame lays out children using pack, grid, or place
type Frame struct {
	NoPropagate bool
	rasm.Base
	rasm.Background
	rasm.Caption
	Padding int

	columns, rows map[uint]track
}

// New creates a frame node.
func New(children ...rasm.Widget) *Frame {
	w := &Frame{}
	rasm.InitBase(w, &w.Background, &w.Caption)

	for _, child := range children {
		w.Add(child)
	}

	return w
}

// WidgetInfo returns the frame widget's class metadata.
func (*Frame) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "frame"}
}

// Destroy clears grid weights and minimum sizes.
func (w *Frame) Destroy() {
	w.columns, w.rows = nil, nil
}

// SetGridWeight sets the extra space weight and minimum size of one grid track.
func (n *Frame) SetGridWeight(columnAxis, index int, weight float64, minsize int) {
	if n == nil || index < 0 {
		return
	}

	tracks := &n.rows
	if columnAxis != 0 {
		tracks = &n.columns
	}

	if *tracks == nil {
		*tracks = make(map[uint]track)
	}

	(*tracks)[uint(index)] = track{float32(weight), minsize}

	rasm.Relayout(n)
}

func frameHeaderH(n *Frame) int {
	if n.Text != "" {
		return core.IRound(1.25 * float32(rasm.RendererOf(n).Unit()))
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

// packRequest measures the space needed by packed children.
func packRequest(rd *rasm.Renderer, n *Frame) (int, int) {
	width, height, maxw, maxh := 0, 0, 0, 0

	for _, c := range n.Kids {
		if !Managed(c, rasm.GeomPack) {
			continue
		}

		cw, ch := ChildSize(rd, c)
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

func xExpansion(rd *rasm.Renderer, n *Frame, from, cavityW int) int {
	num, minExp := 0, cavityW

	for _, c := range n.Kids[from:] {
		if !Managed(c, rasm.GeomPack) {
			continue
		}

		cw, _ := ChildSize(rd, c)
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

func yExpansion(rd *rasm.Renderer, n *Frame, from, cavityH int) int {
	num, minExp := 0, cavityH

	for _, c := range n.Kids[from:] {
		if !Managed(c, rasm.GeomPack) {
			continue
		}

		_, ch := ChildSize(rd, c)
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
	size = core.ClampI(size, 0, available)
	if leading {
		return origin, size, origin + size
	}

	return origin + available - size, size, origin
}

// doPack allocates each child a share of the remaining space.
func doPack(rd *rasm.Renderer, n *Frame, x0, y0, w, h int) {
	cx, cy, cw, ch := x0, y0, w, h

	for i, c := range n.Kids {
		if !Managed(c, rasm.GeomPack) {
			continue
		}

		g := c.Geom
		rw, rh := ChildSize(rd, c)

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

		x := fx + g.Padx[0] + AnchorOffset(g.Anchor, aw-ww, rasm.AnchorW, rasm.AnchorE)
		y := fy + g.Pady[0] + AnchorOffset(g.Anchor, ah-hh, rasm.AnchorN, rasm.AnchorS)
		rasm.Arrange(c, x, y, ww, hh, rd)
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

// Unsigned endpoints fit even when both the index and span are MaxInt.
func gridEnds(index, span int) (uint, uint) {
	start := uint(max(0, index))

	return start, start + uint(max(1, span)-1)
}

func (a *gridAxis) collect(index, span int) {
	first, last := gridEnds(index, span)

	a.indices = append(a.indices, first, last)
}

func (a *gridAxis) prepare(config map[uint]track) {
	if len(a.indices) == 0 {
		return
	}

	last := slices.Max(a.indices)
	for i := range config {
		if i <= last {
			a.indices = append(a.indices, i)
		}
	}

	slices.Sort(a.indices)

	a.indices = slices.Compact(a.indices)
	a.sizes = make([]int, len(a.indices))
	a.weights = make([]float32, len(a.indices))
}

func (a *gridAxis) span(index, length int) (int, int) {
	first, last := gridEnds(index, length)
	i, _ := slices.BinarySearch(a.indices, first)
	j, _ := slices.BinarySearch(a.indices, last)

	return i, j + 1
}

func (a *gridAxis) measure(config map[uint]track) {
	for k, i := range a.indices {
		t := config[i]

		a.sizes[k] = max(a.sizes[k], t.minimum)
		a.weights[k] = t.weight

		a.total += a.sizes[k]
	}
}

func (a *gridAxis) positions(origin, available int) []int {
	distribute(a.sizes, a.weights, available-a.total)

	pos := make([]int, len(a.sizes)+1)

	pos[0] = origin
	for i, size := range a.sizes {
		pos[i+1] = pos[i] + size
	}

	return pos
}

func gridSizes(rd *rasm.Renderer, n *Frame) (cols, rows gridAxis) {
	for _, c := range n.Kids {
		if Managed(c, rasm.GeomGrid) {
			g := c.Geom
			cols.collect(g.Column, g.Columnspan)
			rows.collect(g.Row, g.Rowspan)
		}
	}

	cols.prepare(n.columns)
	rows.prepare(n.rows)

	// single-span children first, then spanning ones grow the last cell
	for pass := range 2 {
		for _, c := range n.Kids {
			if !Managed(c, rasm.GeomGrid) {
				continue
			}

			g := c.Geom
			c0, c1 := cols.span(g.Column, g.Columnspan)
			r0, r1 := rows.span(g.Row, g.Rowspan)
			cw, ch := ChildSize(rd, c)
			growGridSpan(cols.sizes[c0:c1], cw+padSum(g.Padx), pass)
			growGridSpan(rows.sizes[r0:r1], ch+padSum(g.Pady), pass)
		}
	}

	cols.measure(n.columns)
	rows.measure(n.rows)

	return cols, rows
}

func gridRequest(rd *rasm.Renderer, n *Frame) (int, int) {
	cols, rows := gridSizes(rd, n)

	return cols.total, rows.total
}

func distribute(sizes []int, weights []float32, extra int) {
	total := float32(0)
	for _, w := range weights[:len(sizes)] { // only the used columns weigh
		total += w
	}

	if extra <= 0 || total <= 0 {
		return
	}

	var last *int

	given := 0

	for k := range sizes {
		if weights[k] > 0 {
			add := int(float32(extra) * weights[k] / total)

			sizes[k] += add
			given += add

			last = &sizes[k]
		}
	}

	if last != nil {
		*last += extra - given // rounding remainder
	}
}

func doGrid(rd *rasm.Renderer, n *Frame, x0, y0, w, h int) {
	cols, rows := gridSizes(rd, n)
	if len(cols.indices) == 0 {
		return
	}

	colx := cols.positions(x0, w)
	rowy := rows.positions(y0, h)

	for _, c := range n.Kids {
		if !Managed(c, rasm.GeomGrid) {
			continue
		}

		g := c.Geom
		c0, c1 := cols.span(g.Column, g.Columnspan)
		r0, r1 := rows.span(g.Row, g.Rowspan)
		cx, cy := colx[c0]+g.Padx[0], rowy[r0]+g.Pady[0]
		cw := max(0, colx[c1]-colx[c0]-padSum(g.Padx))
		ch := max(0, rowy[r1]-rowy[r0]-padSum(g.Pady))
		rw, rh := ChildSize(rd, c)
		st := g.Sticky
		ww := min(rw, cw)

		if st&rasm.AnchorW != 0 && st&rasm.AnchorE != 0 {
			ww = cw
		}

		hh := min(rh, ch)
		if st&rasm.AnchorN != 0 && st&rasm.AnchorS != 0 {
			hh = ch
		}

		rasm.Arrange(c, cx+AnchorOffset(st, cw-ww, rasm.AnchorW, rasm.AnchorE),
			cy+AnchorOffset(st, ch-hh, rasm.AnchorN, rasm.AnchorS), ww, hh, rd)
	}
}

// Measure accounts for the header, padding, and propagated child sizes.
func (n *Frame) Measure(rd *rasm.Renderer) (int, int) {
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
func (n *Frame) Arrange(rd *rasm.Renderer) {
	l, t, r, b := frameInsets(n)
	x0, y0 := n.X+l, n.Y+t
	w := max(0, n.W-l-r)
	h := max(0, n.H-t-b)
	doPack(rd, n, x0, y0, w, h)
	doGrid(rd, n, x0, y0, w, h)

	for _, c := range n.Kids {
		if Managed(c, rasm.GeomPlace) {
			Place(rd, c, x0, y0, w, h)
		} else if c.Geom == nil || c.Geom.Manager == rasm.GeomNone {
			c.X, c.Y, c.W, c.H = 0, 0, 0, 0 // unmanaged children stay hidden
		}
	}
}

// Draw paints the frame background and optional header.
func (n *Frame) Draw(rd *rasm.Renderer) {
	hh := frameHeaderH(n)
	if hh != 0 {
		rad := rd.ThemeSnapshot().PanelRoundness * 0.5 * float32(rd.Unit())
		rd.RoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rad, rasm.CnrAll,
			rasm.RGBA(rd.Theme.PanelBack))
		rd.RoundBox(float32(n.X), float32(n.Y), float32(n.W), float32(hh), rad, rasm.CnrTL|rasm.CnrTR,
			rasm.RGBA(rd.Theme.PanelHeader))

		tr := rasm.R(n.X+int(0.4*float32(rd.Unit())), n.Y, n.W, hh)
		rd.TextIn(tr, n.Text, rd.Theme.Text, rasm.AlignLeft, false)
	} else if n.HasBG {
		rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), n.BG)
	}
}

// Hit checks managed children in reverse paint order before the frame.
func (w *Frame) Hit(x, y int) *rasm.Base {
	n := w.BaseWidget()
	if child := Hit(n, x, y); child != nil {
		return child
	}

	if n.EventsEnabled() {
		return n
	}

	return nil
}

// DrawTree paints the frame and clips managed children to its bounds.
func (w *Frame) DrawTree(rd *rasm.Renderer) {
	DrawTree(rd, &w.Base)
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

// ChildSize measures a child including internal padding.
func ChildSize(rd *rasm.Renderer, c *rasm.Base) (int, int) {
	w, h := rasm.Natural(c, rd)
	if c.Geom != nil {
		w += 2 * c.Geom.Ipadx
		h += 2 * c.Geom.Ipady
	}

	return w, h
}

// AnchorOffset offsets an anchored child within spare space.
func AnchorOffset(anchor, extra, loBit, hiBit int) int {
	lo, hi := anchor&loBit != 0, anchor&hiBit != 0
	if lo && !hi {
		return 0
	}

	if hi && !lo {
		return extra
	}

	return extra / 2
}

// Managed reports whether a visible child uses the manager.
func Managed(c *rasm.Base, manager int) bool {
	return c.Visible() && c.Geom != nil && c.Geom.Manager == manager
}

// Place positions a child using absolute and relative coordinates.
func Place(rd *rasm.Renderer, c *rasm.Base, x0, y0, pw, ph int) {
	g := c.Geom
	rw, rh := ChildSize(rd, c)
	x := g.Relx*float32(pw) + g.X
	y := g.Rely*float32(ph) + g.Y
	ww := g.Relwidth*float32(pw) + g.Width
	hh := g.Relheight*float32(ph) + g.Height

	if !g.HasWidth && g.Width == 0 && g.Relwidth == 0 {
		ww = float32(rw)
	}

	if !g.HasHeight && g.Height == 0 && g.Relheight == 0 {
		hh = float32(rh)
	}

	// place defaults to nw
	a := g.Anchor
	if a == 0 {
		a = rasm.AnchorN | rasm.AnchorW
	}

	x -= float32(AnchorOffset(a, int(ww), rasm.AnchorW, rasm.AnchorE))
	y -= float32(AnchorOffset(a, int(hh), rasm.AnchorN, rasm.AnchorS))
	rasm.Arrange(c, x0+int(x), y0+int(y), int(ww), int(hh), rd)
}

func geomShown(c *rasm.Base) bool {
	return c.Visible() && c.Geom != nil && c.Geom.Manager != rasm.GeomNone
}

// DrawTree paints a container and clips its managed children.
func DrawTree(rd *rasm.Renderer, n *rasm.Base) {
	if !n.Visible() {
		return
	}

	r := rasm.R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}

	if c, ok := n.Widget.(rasm.Drawer); ok {
		c.Draw(rd)
	}

	rd.ClipPush(n.X, n.Y, n.W, n.H+2) // Clip children to the container.
	rasm.DrawFilteredKids(n, rd, geomShown)
	rd.ClipPop()
}

// Hit checks managed children in reverse paint order.
func Hit(n *rasm.Base, x, y int) *rasm.Base {
	for _, c := range slices.Backward(n.Kids) {
		if geomShown(c) {
			if f := rasm.Hit(c, x, y); f != nil {
				return f
			}
		}
	}

	return nil
}
