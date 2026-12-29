// SPDX-License-Identifier: GPL-3.0-or-later

// Package frame arranges children with pack, grid or place
package frame

import (
	"image/color"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/text"
)

type track struct {
	weight  float32
	minimum int
}

type packParcel struct {
	width, childWidth, childHeight float32
}

type gridAxis struct {
	indices []uint
	sizes   []float32
	weights []float32
	total   float32
}

// Item configures a direct child's pack, grid or place manager.
type Item struct {
	Manager                    int
	Side, Fill, Expand, Anchor int
	Padx, Pady                 [2]int
	Ipadx, Ipady               int
	Row, Column                int
	Rowspan, Columnspan        int
	Sticky                     int
	X, Y                       float32
	Relx, Rely                 float32
	Width, Height              float32
	Relwidth, Relheight        float32
	HasWidth, HasHeight        bool
}

// Layout owns child geometry shared by Frame and Canvas.
type Layout struct {
	owner   *rasm.Base
	items   map[*rasm.Base]Item
	managed [GeomGrid + 1]int
}

// Frame lays out children using pack, grid, or place.
type Frame struct {
	text.Text
	rasm.Base
	rasm.Container

	Content         []rasm.Widget
	CachePaint      bool // Only for static content whose draw callbacks may be skipped.
	NoPropagate     bool
	layout          Layout
	BackgroundColor color.NRGBA
	Padding         int

	columns, rows map[uint]track
	paint         *panelPaint
}

type panelPaint struct {
	foreground, background color.NRGBA
	cache                  gpu.PaintCache
	revision               uint64
	rect                   rasm.Rect
	epoch                  *rasm.LayoutEpoch
	theme                  *theme.Theme
	scale, fontScale       float32
	shadow, direction      int
	textShadow             bool
}

// Geometry managers.
const (
	GeomNone = iota
	GeomPack
	GeomGrid
	GeomPlace
)

// InitLayout binds geometry to its owning container.
func (l *Layout) InitLayout(owner *rasm.Base) {
	l.owner = owner
}

// SetChildLayout assigns a manager to an attached child. GeomNone unmanages it.
func (l *Layout) SetChildLayout(child rasm.Widget, item Item) bool {
	c := rasm.BaseOf(child)
	if c == nil || l.owner == nil || c.Parent() != l.owner {
		return false
	}

	if item.Manager < GeomNone || item.Manager > GeomPlace {
		return false
	}

	l.count(l.items[c].Manager, -1)
	l.count(item.Manager, 1)

	if item.Manager == GeomNone {
		delete(l.items, c)
	} else {
		if l.items == nil {
			l.items = make(map[*rasm.Base]Item)
		}

		item.Rowspan = max(1, item.Rowspan)
		item.Columnspan = max(1, item.Columnspan)
		l.items[c] = item
	}

	l.owner.Relayout()

	return true
}

// ChildLayout reports the rules for a direct child.
func (l *Layout) ChildLayout(child rasm.Widget) Item {
	return l.items[rasm.BaseOf(child)]
}

// Detached forgets a removed child's geometry.
func (l *Layout) Detached(c *rasm.Base) {
	l.count(l.items[c].Manager, -1)
	delete(l.items, c)
	l.owner.Stale()
}

// Destroy releases all child references.
func (l *Layout) Destroy() {
	l.items = nil
	clear(l.managed[:])
}

func (p *panelPaint) valid(w *Frame, rd *rasm.Renderer) bool {
	if p == nil || p.revision != w.PaintRevision() || p.rect != w.LayoutRect || p.epoch != rd.LayoutEpoch() {
		return false
	}

	if p.theme != rd.ThemeSnapshot() || p.textShadow != rd.TextShadow() {
		return false
	}

	return p.scale == rd.Scale() && p.fontScale == rd.TextScale && p.shadow == rd.Shadow &&
		p.direction == rd.TextDirection && p.foreground == rd.Foreground && p.background == rd.Background
}

// Init binds the frame at its final address.
func (w *Frame) Init() {
	if w.Widget() != nil {
		return
	}

	w.layout.InitLayout(rasm.InitBase(w, w.Mixed()))
	w.Text.Meta.SetDecorative()

	for _, child := range w.Content {
		w.Add(child)
	}

	w.Content = nil
}

// ChildCount includes the heading after the layout children.
func (w *Frame) ChildCount() int {
	return w.Members().ChildCount() + 1
}

// Child returns a layout child or the trailing heading.
func (w *Frame) Child(i int) rasm.Widget {
	if i == w.Members().ChildCount() {
		return &w.Text
	}

	return w.Members().Child(i)
}

// SetBackgroundColor sets the frame fill, clearing it for zero alpha.
func (w *Frame) SetBackgroundColor(c color.NRGBA) {
	w.BackgroundColor = c
	w.Invalidate()
}

// Metadata returns the frame widget's class metadata.
func (*Frame) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "frame"}
}

// Detached clears geometry for a removed child.
func (w *Frame) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// ChildLayout reports the rules for a direct child.
func (w *Frame) ChildLayout(child rasm.Widget) Item {
	return w.layout.ChildLayout(child)
}

// SetChildLayout assigns pack, grid or place rules to a direct child.
func (w *Frame) SetChildLayout(child rasm.Widget, item Item) bool {
	return rasm.BaseOf(child) != &w.Text.Base && w.layout.SetChildLayout(child, item)
}

// Destroy clears grid weights and minimum sizes.
func (w *Frame) Destroy() {
	w.paint = nil
	w.columns, w.rows = nil, nil
	w.layout.Destroy()
}

// SetGridWeight sets the extra space weight and minimum size of one grid track.
func (w *Frame) SetGridWeight(columnAxis, index int, weight float64, minsize int) {
	if w == nil || index < 0 {
		return
	}

	tracks := &w.rows
	if columnAxis != 0 {
		tracks = &w.columns
	}

	if *tracks == nil {
		*tracks = make(map[uint]track)
	}

	(*tracks)[uint(index)] = track{float32(weight), minsize}

	w.Relayout()
}

// AnchorOffset offsets an anchored child within spare space.
func AnchorOffset(anchor int, extra float32, loBit, hiBit int) float32 {
	lo, hi := anchor&loBit != 0, anchor&hiBit != 0
	if lo && !hi {
		return 0
	}

	if hi && !lo {
		return extra
	}

	return extra / 2
}

func frameHeaderH(rd *rasm.Renderer, n *Frame) float32 {
	if n.Text.Visible() && n.TextValue() != "" {
		return 1.25 * rd.LayoutUnit()
	}

	return 0
}

func frameInsets(rd *rasm.Renderer, n *Frame) (l, t, r, b float32) {
	p := float32(n.Padding)

	return p, p + frameHeaderH(rd, n), p, p
}

func padSum(p [2]int) float32 {
	return float32(p[0] + p[1])
}

// packRequest resolves widths before distributing vertical space.
func packRequest(
	rd *rasm.Renderer,
	n *Frame,
	available float32,
	parcels []packParcel,
) (requestedWidth, requestedHeight float32) {
	var width, height, maxw, maxh float32

	for i, c := range n.ChildBases() {
		if !n.layout.Managed(c, GeomPack) {
			continue
		}

		g := n.layout.items[c]
		cw, parcel, allocated := packWidth(rd, n, i, c, available)
		ch := g.heightAt(rd, c, allocated)

		if parcels != nil {
			parcels[i] = packParcel{parcel, allocated, ch}
		}

		if g.Side <= 1 { // top / bottom
			maxw = max(maxw, cw+padSum(g.Padx)+width)

			height += ch + padSum(g.Pady)
		} else {
			maxh = max(maxh, ch+padSum(g.Pady)+height)

			width += cw + padSum(g.Padx)

			available -= parcel
		}
	}

	return max(maxw, width), max(maxh, height)
}

func packWidth(rd *rasm.Renderer, n *Frame, i int, c *rasm.Base, available float32) (request, parcel, width float32) {
	g := n.layout.items[c]

	request = g.requestWidth(rd, c)
	parcel = available

	if g.Side > 1 {
		parcel = request + padSum(g.Padx)
		if g.Expand != 0 && available < rasm.Unbounded {
			parcel += packExpansion(rd, n, i, available, nil)
		}

		parcel = min(parcel, available)
	}

	width = max(0, parcel-padSum(g.Padx))
	if g.Fill&1 == 0 || available == rasm.Unbounded {
		width = min(request, width)
	}

	return request, parcel, width
}

func packExpansion(rd *rasm.Renderer, n *Frame, from int, cavity float32, parcels []packParcel) float32 {
	num, minExp := float32(0), cavity
	horizontal := parcels == nil

	for i := from; i < n.ChildCount(); i++ {
		c := n.ChildBase(i)
		if !n.layout.Managed(c, GeomPack) {
			continue
		}

		item := n.layout.items[c]

		var size float32

		if horizontal {
			size = item.requestWidth(rd, c) + padSum(item.Padx)
		} else {
			size = parcels[i].childHeight + padSum(item.Pady)
		}

		if (item.Side <= 1) == horizontal {
			if num != 0 {
				minExp = min(minExp, (cavity-size)/num)
			}
		} else {
			cavity -= size

			if item.Expand != 0 {
				num++
			}
		}
	}

	if num != 0 {
		minExp = min(minExp, cavity/num)
	}

	return max(0, minExp)
}

func packAxis(origin, available, size float32, leading bool) (position, extent, nextOrigin float32) {
	size = scalar.Clamp(size, 0, available)
	if leading {
		return origin, size, origin + size
	}

	return origin + available - size, size, origin
}

// doPack allocates each child a share of the remaining space.
func doPack(rd *rasm.Renderer, n *Frame, x0, y0, w, h float32) {
	parcels := make([]packParcel, n.ChildCount())
	packRequest(rd, n, w, parcels)

	cx, cy, cw, ch := x0, y0, w, h

	for i, c := range n.ChildBases() {
		if !n.layout.Managed(c, GeomPack) {
			continue
		}

		g := n.layout.items[c]
		fw, ww, rh := parcels[i].width, parcels[i].childWidth, parcels[i].childHeight

		var fx, fy, fh float32

		if g.Side <= 1 {
			fh = rh + padSum(g.Pady)

			if g.Expand != 0 {
				fh += packExpansion(rd, n, i, ch, parcels)
			}

			fx = cx
			fy, fh, cy = packAxis(cy, ch, fh, g.Side == 0)

			ch -= fh
		} else {
			fh = ch
			fy = cy
			fx, fw, cx = packAxis(cx, cw, fw, g.Side == 2)

			cw -= fw
		}

		aw := max(0, fw-padSum(g.Padx))
		ah := max(0, fh-padSum(g.Pady))

		hh := rh
		if g.Fill&2 != 0 || rh > ah {
			hh = ah
		}

		x := fx + float32(g.Padx[0]) + AnchorOffset(g.Anchor, aw-ww, rasm.AnchorW, rasm.AnchorE)
		y := fy + float32(g.Pady[0]) + AnchorOffset(g.Anchor, ah-hh, rasm.AnchorN, rasm.AnchorS)
		rasm.Arrange(c, x, y, ww, hh, rd)
	}
}

func growGridSpan(sizes []float32, need float32, pass int) {
	if pass == 0 {
		if len(sizes) == 1 {
			sizes[0] = max(sizes[0], need)
		}

		return
	}

	if len(sizes) == 1 {
		return
	}

	var sum float32

	for _, size := range sizes {
		sum += size
	}

	if sum < need {
		sizes[len(sizes)-1] += need - sum
	}
}

// Unsigned endpoints fit even when both the index and span are MaxInt.
func gridEnds(index, span int) (first, last uint) {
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
	a.sizes = make([]float32, len(a.indices))
	a.weights = make([]float32, len(a.indices))
}

func (a *gridAxis) span(index, length int) (start, end int) {
	first, last := gridEnds(index, length)
	i, _ := slices.BinarySearch(a.indices, first)
	j, _ := slices.BinarySearch(a.indices, last)

	return i, j + 1
}

func (a *gridAxis) measure(config map[uint]track) {
	for k, i := range a.indices {
		t := config[i]

		a.sizes[k] = max(a.sizes[k], float32(t.minimum))
		a.weights[k] = t.weight

		a.total += a.sizes[k]
	}
}

func (a *gridAxis) positions(origin float32) []float32 {
	pos := make([]float32, len(a.sizes)+1)

	pos[0] = origin
	for i, size := range a.sizes {
		pos[i+1] = pos[i] + size
	}

	return pos
}

func gridSizes(rd *rasm.Renderer, n *Frame, width float32) (cols, rows gridAxis) {
	for _, c := range n.ChildBases() {
		if n.layout.Managed(c, GeomGrid) {
			g := n.layout.items[c]
			cols.collect(g.Column, g.Columnspan)
			rows.collect(g.Row, g.Rowspan)
		}
	}

	cols.prepare(n.columns)
	rows.prepare(n.rows)

	// single-span children first, then spanning ones grow the last cell
	for pass := range 2 {
		for _, c := range n.ChildBases() {
			if !n.layout.Managed(c, GeomGrid) {
				continue
			}

			g := n.layout.items[c]
			c0, c1 := cols.span(g.Column, g.Columnspan)
			growGridSpan(cols.sizes[c0:c1], g.requestWidth(rd, c)+padSum(g.Padx), pass)
		}
	}

	cols.measure(n.columns)

	if width < rasm.Unbounded {
		distribute(cols.sizes, cols.weights, width-cols.total)
	}

	for pass := range 2 {
		for _, c := range n.ChildBases() {
			if !n.layout.Managed(c, GeomGrid) {
				continue
			}

			g := n.layout.items[c]
			r0, r1 := rows.span(g.Row, g.Rowspan)
			_, _, h := g.gridSize(rd, c, &cols)
			growGridSpan(rows.sizes[r0:r1], h+padSum(g.Pady), pass)
		}
	}

	rows.measure(n.rows)

	return cols, rows
}

func (g Item) gridSize(rd *rasm.Renderer, c *rasm.Base, cols *gridAxis) (cell, width, height float32) {
	start, end := cols.span(g.Column, g.Columnspan)
	for _, size := range cols.sizes[start:end] {
		cell += size
	}

	cell = max(0, cell-padSum(g.Padx))
	width = cell

	if g.Sticky&rasm.AnchorW == 0 || g.Sticky&rasm.AnchorE == 0 {
		width = min(cell, g.requestWidth(rd, c))
	}

	return cell, width, g.heightAt(rd, c, width)
}

func distribute(sizes, weights []float32, extra float32) {
	total := float32(0)
	for _, w := range weights[:len(sizes)] { // only the used columns weigh
		total += w
	}

	if extra <= 0 || total <= 0 {
		return
	}

	var last *float32

	var given float32

	for k := range sizes {
		if weights[k] > 0 {
			add := extra * weights[k] / total

			sizes[k] += add
			given += add

			last = &sizes[k]
		}
	}

	if last != nil {
		*last += extra - given // rounding remainder
	}
}

func doGrid(rd *rasm.Renderer, n *Frame, x0, y0, w, h float32) {
	cols, rows := gridSizes(rd, n, w)
	if len(cols.indices) == 0 {
		return
	}

	distribute(rows.sizes, rows.weights, h-rows.total)

	colx := cols.positions(x0)
	rowy := rows.positions(y0)

	for _, c := range n.ChildBases() {
		if !n.layout.Managed(c, GeomGrid) {
			continue
		}

		g := n.layout.items[c]
		c0, _ := cols.span(g.Column, g.Columnspan)
		r0, r1 := rows.span(g.Row, g.Rowspan)
		cx, cy := colx[c0]+float32(g.Padx[0]), rowy[r0]+float32(g.Pady[0])
		cw, ww, rh := g.gridSize(rd, c, &cols)
		ch := max(0, rowy[r1]-rowy[r0]-padSum(g.Pady))
		st := g.Sticky

		hh := min(rh, ch)
		if st&rasm.AnchorN != 0 && st&rasm.AnchorS != 0 {
			hh = ch
		}

		rasm.Arrange(c, cx+AnchorOffset(st, cw-ww, rasm.AnchorW, rasm.AnchorE),
			cy+AnchorOffset(st, ch-hh, rasm.AnchorN, rasm.AnchorS), ww, hh, rd)
	}
}

// IndependentSize reports whether a child's size can change without affecting the frame request.
func (w *Frame) IndependentSize(child *rasm.Base) bool {
	if w.Widget() != w || child == &w.Text.Base {
		return false
	}

	return w.NoPropagate || w.layout.items[child].Manager == GeomPlace
}

// Layout accounts for the header, padding, and propagated child sizes.
func (w *Frame) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	if !rd.Probing() && c.MinWidth != c.MaxWidth {
		c.MaxWidth, _ = c.Clamp(rasm.NaturalW(w, rd), 0)
	}

	l, t, r, b := frameInsets(rd, w)
	available := max(0, c.MaxWidth-l-r)

	if c.MaxWidth == 0 && rd.Probing() {
		available = rasm.Unbounded
	}

	var pw, ph, gw, gh float32

	if !w.NoPropagate && w.layout.managed[GeomPack] != 0 {
		pw, ph = packRequest(rd, w, available, nil)
	}

	if !w.NoPropagate && w.layout.managed[GeomGrid] != 0 {
		cols, rows := gridSizes(rd, w, available)

		gw, gh = cols.total, rows.total
	}

	width, height = max(pw, gw), max(ph, gh)
	if frameHeaderH(rd, w) != 0 {
		width = max(width, w.Width(rd, w.TextValue())+2*rd.LayoutUnit())
	}

	return width + l + r, height + t + b
}

// Placed applies each child's geometry manager inside the frame insets.
func (w *Frame) Placed(rd *rasm.Renderer) {
	if !w.CachePaint || w.Widget() != w {
		w.paint = nil
	} else if w.paint == nil {
		w.paint = &panelPaint{}
	}

	l, t, r, b := frameInsets(rd, w)
	bounds := w.LayoutRect
	x0, y0 := bounds.Xmin+l, bounds.Ymin+t
	width := max(0, bounds.W()-l-r)
	height := max(0, bounds.H()-t-b)

	if w.layout.managed[GeomPack] != 0 {
		doPack(rd, w, x0, y0, width, height)
	}

	if w.layout.managed[GeomGrid] != 0 {
		doGrid(rd, w, x0, y0, width, height)
	}

	translate := t == 0

	for _, c := range w.ChildBases() {
		if c == &w.Text.Base {
			continue
		}

		g := w.layout.items[c]

		translate = translate && g.Manager == GeomPlace && g.Anchor == 0 && g.Rely == 0
		translate = translate && g.Y == 0 && g.Height == 0 && g.Relheight == 1

		if g.Manager == GeomPlace || g.Manager == GeomNone {
			w.layout.Place(rd, c, x0, y0, width, height)
		}
	}

	if translate {
		rasm.AllowScrollTranslation(w)
	}
}

// Draw paints the frame background and optional header.
func (w *Frame) Draw(rd *rasm.Renderer) {
	hh := scalar.IRound(w.LayoutRect.Ymin+frameHeaderH(rd, w)) - w.Y
	if hh != 0 {
		rd.Background = rd.Theme.PanelBack

		rad := rd.ThemeSnapshot().PanelRoundness * 0.5 * float32(rd.Unit())
		rd.RoundBox(float32(w.X), float32(w.Y), float32(w.W), float32(w.H), rad, rasm.CnrAll,
			colors.RGBA(rd.Theme.PanelBack))
		rd.RoundBox(float32(w.X), float32(w.Y), float32(w.W), float32(hh), rad, rasm.CnrTL|rasm.CnrTR,
			colors.RGBA(rd.Theme.PanelHeader))

		tr := rasm.Pixels(w.X+int(0.4*float32(rd.Unit())), w.Y, w.W, hh)
		w.Paint(rd, tr, w.TextValue(), rd.Theme.Text, rasm.AlignLeft, rd.Pad())
	} else if w.BackgroundColor.A > 0 {
		rd.Background = w.BackgroundColor
		rd.Fill(float32(w.X), float32(w.Y), float32(w.W), float32(w.H), w.BackgroundColor)
	}
}

// Hit checks managed children in reverse paint order before the frame.
func (w *Frame) Hit(x, y int) *rasm.Base {
	n := w.BaseWidget()
	if child := w.layout.HitManaged(x, y); child != nil {
		return child
	}

	if n.EventsEnabled() {
		return n
	}

	return nil
}

// DrawTree paints the frame and clips managed children to its bounds.
func (w *Frame) DrawTree(rd *rasm.Renderer) {
	if w.paint == nil || !w.CachePaint || rd.Ctx == nil || rd.Ctx.Trace != nil {
		w.paint.reset()
		w.layout.DrawManaged(rd)

		return
	}

	if !w.layout.drawContainer(rd) {
		return
	}

	defer rd.ClipPop()

	if rd.Clip.Empty() {
		return
	}

	w.paint.draw(w, rd)
}

// SetPadding sets the inset between the frame and its children in pixels.
func (w *Frame) SetPadding(px int) {
	w.Stale()

	w.Padding = px
	w.Relayout()
}

// SetNoPropagate prevents child sizes from determining the frame's natural size.
func (w *Frame) SetNoPropagate(on bool) {
	w.UpdateStyle(&w.NoPropagate, on, true)
}

func (p *panelPaint) reset() {
	if p != nil {
		*p = panelPaint{}
	}
}

func (p *panelPaint) draw(w *Frame, rd *rasm.Renderer) {
	if !p.valid(w, rd) {
		*p = panelPaint{
			foreground: rd.Foreground, background: rd.Background,
			revision: w.PaintRevision(), rect: w.LayoutRect, epoch: rd.LayoutEpoch(), theme: rd.ThemeSnapshot(),
			scale: rd.Scale(), fontScale: rd.TextScale,
			shadow: rd.Shadow, direction: rd.TextDirection, textShadow: rd.TextShadow(),
		}
	}

	p.cache.Draw(rd.R, func() { rasm.DrawFilteredKids(&w.Base, rd, w.layout.geomShown) })
}

// Managed reports whether a visible child uses the manager.
func (l *Layout) Managed(c *rasm.Base, manager int) bool {
	return c.Parent() == l.owner && c.Visible() && l.items[c].Manager == manager
}

// Place positions a visible child or clears hidden and unmanaged bounds without arranging descendants.
func (l *Layout) Place(rd *rasm.Renderer, c *rasm.Base, x0, y0, pw, ph float32) {
	g := l.items[c]
	if g.Manager == GeomNone || !c.Visible() {
		c.LayoutRect = rasm.Rect{}
		c.X, c.Y, c.W, c.H = 0, 0, 0, 0

		return
	}

	x := g.Relx*pw + g.X
	y := g.Rely*ph + g.Y
	ww := g.Relwidth*pw + g.Width
	hh := g.Relheight*ph + g.Height

	if !g.HasWidth && g.Width == 0 && g.Relwidth == 0 {
		ww = g.requestWidth(rd, c)
	}

	if !g.HasHeight && g.Height == 0 && g.Relheight == 0 {
		hh = g.heightAt(rd, c, ww)
	}

	// place defaults to nw
	a := g.Anchor
	if a == 0 {
		a = rasm.AnchorN | rasm.AnchorW
	}

	x -= AnchorOffset(a, ww, rasm.AnchorW, rasm.AnchorE)
	y -= AnchorOffset(a, hh, rasm.AnchorN, rasm.AnchorS)
	rasm.Arrange(c, x0+x, y0+y, ww, hh, rd)
}

// DrawManaged paints a container and clips its managed children.
func (l *Layout) DrawManaged(rd *rasm.Renderer) {
	if l.drawContainer(rd) {
		rasm.DrawFilteredKids(l.owner, rd, l.geomShown)
		rd.ClipPop()
	}
}

// HitManaged checks managed children in reverse paint order.
func (l *Layout) HitManaged(x, y int) *rasm.Base {
	n := l.owner
	for i := n.ChildCount() - 1; i >= 0; i-- {
		c := n.ChildBase(i)
		if l.geomShown(c) {
			if f := rasm.Hit(c, x, y); f != nil {
				return f
			}
		}
	}

	return nil
}

func (l *Layout) drawContainer(rd *rasm.Renderer) bool {
	n := l.owner
	if !n.Visible() {
		return false
	}

	r := rasm.Pixels(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return false
	}

	if c, ok := n.Widget().(rasm.Drawer); ok {
		c.Draw(rd)
	}

	rd.ClipPush(n.X, n.Y, n.W, n.H+2) // Clip children to the container.

	return true
}

func (l *Layout) count(manager, delta int) {
	if manager == GeomPack || manager == GeomGrid {
		l.managed[manager] += delta
	}
}

func (g Item) requestWidth(rd *rasm.Renderer, c *rasm.Base) float32 {
	return rasm.NaturalW(c, rd) + 2*float32(g.Ipadx)
}

func (g Item) heightAt(rd *rasm.Renderer, c *rasm.Base, width float32) float32 {
	_, height := rasm.NaturalAtWidth(c, rd, width)

	return height + 2*float32(g.Ipady)
}

func (l *Layout) geomShown(c *rasm.Base) bool {
	return c.Parent() == l.owner && c.Visible() && l.items[c].Manager != GeomNone
}
