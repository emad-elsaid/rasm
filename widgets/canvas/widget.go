// SPDX-License-Identifier: GPL-3.0-or-later

// Package canvas draws an ordered display list.
package canvas

import (
	"image"
	"math"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Canvas item types.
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

// Item describes a drawable shape, text run or pixmap in canvas coordinates.
type Item struct {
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

func itemIsImage(it *Item) bool {
	return it.Type == ItemImage || it.Type == ItemEffect
}

type cItem struct {
	it     Item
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

// Canvas displays an ordered list of graphics and managed child widgets.
type Canvas struct {
	caption *text.Text
	rasm.Base
	layout          frame.Layout
	BG              [4]float32
	HasBG           bool
	Scroll, ScrollX int
	data            canvasData
}

// New creates a canvas for display-list items.
func New(o rasm.Opt) *Canvas {
	n := &Canvas{}
	n.layout.InitLayout(rasm.InitBase(n))

	n.caption = text.New("", text.Opt{CaptionOf: &n.Base})
	o.Apply(n)

	return n
}

// BackgroundColor returns the canvas fill.
func (n *Canvas) BackgroundColor() [4]float32 {
	return n.BG
}

// SetBG sets the canvas fill, clearing it for zero alpha.
func (n *Canvas) SetBG(c [4]float32) {
	n.BG = c
	n.HasBG = c[3] > 0
	n.Invalidate()
}

// ScrollPos returns the vertical offset in pixels.
func (n *Canvas) ScrollPos() int {
	return n.Scroll
}

// SetScroll sets the vertical offset in pixels.
func (n *Canvas) SetScroll(px int) {
	n.Scroll = px
	n.Relayout()
	n.Invalidate()
}

// SetScrollX sets the horizontal offset in pixels.
func (n *Canvas) SetScrollX(px int) {
	n.ScrollX = px
	n.Relayout()
	n.Invalidate()
}

// WidgetInfo returns the canvas widget's class metadata.
func (*Canvas) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "canvas", Caps: rasm.CapCanvas}
}

// Detached clears geometry for a removed child.
func (w *Canvas) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// ChildLayout reports the rules for a direct child.
func (w *Canvas) ChildLayout(child rasm.Widget) frame.Item {
	return w.layout.ChildLayout(child)
}

// SetChildLayout places a child or unmanages it. Canvas accepts only place geometry.
func (w *Canvas) SetChildLayout(child rasm.Widget, item frame.Item) bool {
	if item.Manager != frame.GeomPlace && item.Manager != frame.GeomNone {
		return false
	}

	return w.layout.SetChildLayout(child, item)
}

// Destroy discards the display list and picking state.
func (w *Canvas) Destroy() {
	w.layout.Destroy()

	w.data = canvasData{}
}

// canvasFind returns the item's index or -1 if absent.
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
	for i := range iw * ih {
		a := uint32(rgba[4*i+3])
		if a == 255 {
			px[i] = 0xFF000000 | uint32(rgba[4*i])<<16 | uint32(rgba[4*i+1])<<8 | uint32(rgba[4*i+2])

			continue
		}

		// Round x * a / 255 to the nearest integer.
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

// citemAssign copies the item while reusing the coordinate buffer.
func citemAssign(c *cItem, item *Item) {
	c.it = *item
	c.coords = append(c.coords[:0], item.Coords...)
	c.it.Coords = c.coords
	c.it.RGBA = nil
	c.it.Pixmap = nil

	nf := 0
	if item.Type == ItemEffect || item.Type == ItemPass {
		nf = scalar.ClampI(item.NEffectFloats, 0, len(item.EffectFloats))
	}

	c.fx = append(c.fx[:0], item.EffectFloats[:nf]...)
	c.it.EffectFloats = c.fx
	c.it.NEffectFloats = nf

	hasPixels := len(item.RGBA) > 0

	hasPixmap := item.Pixmap != nil
	switch {
	case !itemIsImage(item) || hasPixels == hasPixmap:
		c.img = nil
	case hasPixmap:
		c.img = item.Pixmap
	default:
		c.img = pixmapFromRGBA(item.RGBA, item.IW, item.IH)
	}
}

// imageBox returns the image bounds in canvas coordinates.
func (ci *cItem) imageBox() (b [4]float32, ok bool) {
	it := &ci.it
	p := it.Coords

	if len(p) >= 4 {
		b[0] = min(p[0], p[2])
		b[1] = min(p[1], p[3])
		b[2] = scalar.FAbs(p[2] - p[0])
		b[3] = scalar.FAbs(p[3] - p[1])

		return b, b[2] > 0 && b[3] > 0
	}

	if len(p) < 2 || ci.img == nil || ci.img.W <= 0 || ci.img.H <= 0 {
		return b, false
	}

	w, h := float32(ci.img.W), float32(ci.img.H)

	b[0] = p[0] - frame.AnchorOffset(it.Anchor, w, rasm.AnchorW, rasm.AnchorE)
	b[1] = p[1] - frame.AnchorOffset(it.Anchor, h, rasm.AnchorN, rasm.AnchorS)
	b[2] = w
	b[3] = h

	return b, true
}

// citemBBoxEx returns tight bounds for hits or expanded bounds for damage.
func citemBBoxEx(rd *rasm.Renderer, ci *cItem, tight bool) ([4]float32, bool) {
	it := &ci.it
	p := it.Coords

	if len(p) < 2 {
		return [4]float32{}, false
	}

	if it.Type == ItemText {
		return canvasTextBounds(rd, it, tight), true
	}

	if itemIsImage(it) {
		b, ok := ci.imageBox()
		if !ok {
			return [4]float32{}, false
		}

		return [4]float32{b[0] - 2, b[1] - 2, b[0] + b[2] + 2, b[1] + b[3] + 2}, true
	}

	x0, x1, y0, y1 := p[0], p[0], p[1], p[1]
	for k := 2; k+1 < len(p); k += 2 {
		x0 = min(x0, p[k])
		x1 = max(x1, p[k])
		y0 = min(y0, p[k+1])
		y1 = max(y1, p[k+1])
	}

	var m float32

	switch {
	case tight:
		if it.Type == ItemLine {
			m = max(it.Width*0.5, 3)
		}
	case it.Type == ItemShadow:
		m = 3*it.Width + 2 // a Gaussian's reach (3 sigma)
	case it.Width > 0:
		m = it.Width + 3
	default:
		m = 4
	}

	return [4]float32{x0 - m, y0 - m, x1 + m, y1 + m}, true
}

func canvasTextBounds(rd *rasm.Renderer, it *Item, tight bool) [4]float32 {
	size := canvasTextSize(rd, it)
	tw := canvasTextWidth(rd, it, size)
	x, base := textItemOrigin(it, it.Coords, 0, 0, size, tw)

	if tight {
		return [4]float32{x, base - size*0.85, x + tw, base + size*0.25}
	}

	return [4]float32{x - size - 2, base - size*1.5 - 2, x + tw + size + 2, base + size*0.75 + 2}
}

func canvasTextSize(rd *rasm.Renderer, it *Item) float32 {
	if it.Size <= 0 {
		return rd.FontSize()
	}

	return it.Size
}

func canvasTextWidth(rd *rasm.Renderer, it *Item, size float32) float32 {
	return text.FontWidth(rd, it.Family, it.TextFlags, size, it.Text)
}

func canvasAllDamaged(n *Canvas) bool {
	d := &n.data
	if d.allDamaged {
		return true
	}

	ctx := n.Ctx()

	return ctx != nil && ctx.FullDirty
}

func canvasDamageAll(n *Canvas) {
	n.data.allDamaged = true
	n.Invalidate()
}

func canvasDamage(rd *rasm.Renderer, n *Canvas, ci *cItem) {
	if canvasAllDamaged(n) {
		return
	}

	ctx := n.Ctx()
	if ctx == nil || n.W <= 0 || n.H <= 0 {
		canvasDamageAll(n)

		return
	}

	b, ok := citemBBoxEx(rd, ci, false)
	if !ok {
		canvasDamageAll(n)

		return
	}

	ox := float32(n.X - n.ScrollX)
	oy := float32(n.Y - n.Scroll)
	x0 := max(n.X, int(scalar.FloorF(ox+b[0])))
	y0 := max(n.Y, int(scalar.FloorF(oy+b[1])))
	x1 := min(n.X+n.W, int(math.Ceil(float64(ox+b[2]))))
	y1 := min(n.Y+n.H, int(math.Ceil(float64(oy+b[3]))))

	if x1 <= x0 || y1 <= y0 {
		return
	}

	d := &n.data

	d.damagedPx += int64(x1-x0) * int64(y1-y0)

	if d.damagedPx*2 > int64(n.W)*int64(n.H) {
		canvasDamageAll(n)

		return
	}

	ctx.DirtyRect(rasm.Pixels(x0, y0, x1-x0, y1-y0))
}

func canvasStore(rd *rasm.Renderer, n *Canvas, item *Item, replace bool) {
	d := &n.data
	i := -1

	if replace {
		i = canvasFind(d, item.ID)
	}

	if i < 0 {
		d.items = append(d.items, cItem{})
		i = len(d.items) - 1
		d.idxValid = false
	} else {
		canvasDamage(rd, n, &d.items[i]) // where it was
	}

	citemAssign(&d.items[i], item)
	canvasDamage(rd, n, &d.items[i]) // where it is
}

// SetItem replaces the item with the same ID or adds a new one.
func (n *Canvas) SetItem(item *Item) {
	if n != nil {
		canvasStore(rasm.RendererOf(n), n, item, true)
	}
}

// AddItem appends an item without checking for duplicate IDs.
func (n *Canvas) AddItem(item *Item) {
	if n != nil {
		canvasStore(rasm.RendererOf(n), n, item, false)
	}
}

// Borrowed pixmaps compare by pointer identity.
func citemImageSame(c *cItem, it *Item) bool {
	return it.Pixmap != nil && len(it.RGBA) == 0 && c.img == it.Pixmap &&
		c.it.Fit == it.Fit && c.it.Frame == it.Frame && c.it.Fade == it.Fade
}

func citemSame(c *cItem, it *Item) bool {
	o := &c.it
	if o.Type != it.Type || o.ID != it.ID {
		return false
	}

	switch it.Type {
	case ItemEffect, ItemPass:
		return false
	case ItemImage:
		if !citemImageSame(c, it) {
			return false
		}
	}

	if o.Hidden != it.Hidden || o.NoHit != it.NoHit || o.Anchor != it.Anchor {
		return false
	}

	if o.ClipOn != it.ClipOn || o.Clip != it.Clip {
		return false
	}

	if o.Width != it.Width || o.Radius != it.Radius || o.Start != it.Start || o.Extent != it.Extent {
		return false
	}

	if o.Fill != it.Fill || o.Outline != it.Outline {
		return false
	}

	if o.Size != it.Size || o.TextFlags != it.TextFlags || o.Family != it.Family || o.Text != it.Text {
		return false
	}

	return slices.Equal(o.Coords, it.Coords)
}

// PutItem replaces the item at index or appends when index equals Count().
func (n *Canvas) PutItem(index int, item *Item) {
	if n == nil {
		return
	}

	d := &n.data
	rd := rasm.RendererOf(n)

	index = scalar.ClampI(index, 0, len(d.items))

	if index == len(d.items) {
		d.items = append(d.items, cItem{})
	} else if !canvasAllDamaged(n) {
		if citemSame(&d.items[index], item) {
			return
		}

		canvasDamage(rd, n, &d.items[index]) // where it was
	}

	citemAssign(&d.items[index], item)
	canvasDamage(rd, n, &d.items[index]) // where it is

	d.idxValid = false // ids may have changed
}

// Truncate keeps at most the first count items.
func (n *Canvas) Truncate(count int) {
	if n == nil {
		return
	}

	d := &n.data
	rd := rasm.RendererOf(n)

	count = scalar.ClampI(count, 0, len(d.items))
	for i := count; i < len(d.items); i++ {
		canvasDamage(rd, n, &d.items[i])
	}

	clear(d.items[count:])

	d.items = d.items[:count]
	d.idxValid = false
}

// Delete removes an item by ID or clears the canvas for a negative ID.
func (n *Canvas) Delete(id int) {
	d := &n.data
	rd := rasm.RendererOf(n)

	if id < 0 {
		clear(d.items) // release the dropped refs

		d.items = d.items[:0]
		d.idxValid = false

		n.Invalidate()

		return
	}

	for {
		i := canvasFind(d, id)
		if i < 0 {
			return
		}

		canvasDamage(rd, n, &d.items[i])
		copy(d.items[i:], d.items[i+1:])

		d.items[len(d.items)-1] = cItem{} // release the dropped ref
		d.items = d.items[:len(d.items)-1]
		d.idxValid = false
	}
}

// Raise moves an item to the top or bottom of the drawing order.
func (n *Canvas) Raise(id int, toTop bool) {
	d := &n.data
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

	rd := rasm.RendererOf(n)

	if toTop {
		canvasDamage(rd, n, &d.items[len(d.items)-1])
	} else {
		canvasDamage(rd, n, &d.items[0])
	}
}

// Count returns the number of items on the canvas.
func (n *Canvas) Count() int {
	return len(n.data.items)
}

// Measure requests a ten-by-five unit drawing area.
func (w *Canvas) Measure(rd *rasm.Renderer) (float32, float32) {
	return 10 * rd.LayoutUnit(), 5 * rd.LayoutUnit()
}

func drawPolyline(r *gpu.Raster, pts []float32, npts int, ox, oy float32, c [4]float32,
	width float32, closed bool,
) {
	for k := 0; k+1 < npts; k++ {
		r.Line(ox+pts[2*k], oy+pts[2*k+1], ox+pts[2*k+2], oy+pts[2*k+3], width, c)
	}

	if closed && npts > 2 {
		r.Line(ox+pts[2*npts-2], oy+pts[2*npts-1], ox+pts[0], oy+pts[1], width, c)
	}
}

func citemImageAlpha(it *Item) float32 {
	return 1 - scalar.ClampF(it.Fade, 0, 1)
}

func citemImageResolve(rd *rasm.Renderer, ci *cItem, ox, oy float32) ([4]float32, bool) {
	if !(citemImageAlpha(&ci.it) > 0) || ci.img == nil {
		return [4]float32{}, false
	}

	b, ok := ci.imageBox()
	if !ok {
		return b, false
	}

	b[0] += ox
	b[1] += oy

	c := rd.Clip
	outsideX := b[0]+b[2] <= float32(c.Min.X) || b[0] >= float32(c.Max.X)
	outsideY := b[1]+b[3] <= float32(c.Min.Y) || b[1] >= float32(c.Max.Y)

	return b, !outsideX && !outsideY
}

// canvasItemDraw draws one item into the raster.
func canvasItemDraw(rd *rasm.Renderer, caption *text.Text, ci *cItem, ox, oy float32) {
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

	switch it.Type {
	case ItemRect, ItemRoundrect:
		canvasRect(rd, it, ox, oy, lw)
	case ItemShadow:
		if len(p) < 8 || !(it.Fill[3] > 0) {
			return
		}

		shape := [4]float32{
			ox + min(p[0], p[2]), oy + min(p[1], p[3]),
			scalar.FAbs(p[2] - p[0]), scalar.FAbs(p[3] - p[1]),
		}
		box := [4]float32{
			ox + min(p[4], p[6]), oy + min(p[5], p[7]),
			scalar.FAbs(p[6] - p[4]), scalar.FAbs(p[7] - p[5]),
		}
		r.BoxShadow(shape, it.Radius, it.Width, it.Fill, box, it.Size)
	case ItemOval, ItemArc:
		canvasEllipse(rd, it, ox, oy, lw)
	case ItemLine:
		drawPolyline(r, p, len(p)/2, ox, oy, it.canvasColor(), lw, false)
	case ItemPolygon:
		canvasPolygon(rd, it, ox, oy, lw)
	case ItemText:
		canvasText(rd, caption, it, ox, oy)
	case ItemEffect, ItemImage:
		if b, ok := citemImageResolve(rd, ci, ox, oy); ok {
			r.DrawImage(b[0], b[1], b[2], b[3], ci.img, nil, citemImageAlpha(it), 0)
		}
	}
}

func (it *Item) canvasColor() [4]float32 {
	if it.Fill[3] > 0 {
		return it.Fill
	}

	return it.Outline
}

func canvasRect(rd *rasm.Renderer, it *Item, ox, oy, lw float32) {
	p := it.Coords
	if len(p) < 4 {
		return
	}

	x := ox + min(p[0], p[2])
	y := oy + min(p[1], p[3])
	w := scalar.FAbs(p[2] - p[0])
	h := scalar.FAbs(p[3] - p[1])

	r := rd.R
	fill := it.Fill[3] > 0
	outline := it.Outline[3] > 0
	rounded := it.Type == ItemRoundrect || it.Radius > 0

	if !rounded {
		if fill {
			r.FillRect(x, y, w, h, it.Fill)
		}

		if outline {
			r.FrameRect(x, y, w, h, lw, it.Outline)
		}

		return
	}

	if fill && !outline {
		r.RoundRect(x, y, w, h, it.Radius, it.Fill)

		return
	}

	wb := gpu.WidgetBase{
		Rect:      [4]float32{x, y, w, h},
		Rad:       it.Radius,
		Radi:      max(0, it.Radius-lw),
		Corners:   rasm.CnrAll,
		Pixelsize: lw,
	}
	if fill {
		wb.Inner1, wb.Inner2 = it.Fill, it.Fill
	}

	if outline {
		wb.Outline = it.Outline
	}

	r.WidgetBase(&wb)
}

func canvasPolygon(rd *rasm.Renderer, it *Item, ox, oy, lw float32) {
	r := rd.R
	p := it.Coords
	np := len(p) / 2

	if np >= 3 && it.Fill[3] > 0 {
		pts := make([][2]float32, np)
		for k := range np {
			pts[k] = [2]float32{ox + p[2*k], oy + p[2*k+1]}
		}

		r.Polygon(pts, it.Fill)
	}

	if it.Outline[3] > 0 {
		drawPolyline(r, p, np, ox, oy, it.Outline, lw, true)
	}
}

func canvasEllipse(rd *rasm.Renderer, it *Item, ox, oy, lw float32) {
	p := it.Coords
	if len(p) < 4 {
		return
	}

	r := rd.R
	fill := it.Fill[3] > 0
	outline := it.Outline[3] > 0
	cx := ox + (p[0]+p[2])*0.5
	cy := oy + (p[1]+p[3])*0.5
	rx := scalar.FAbs(p[2]-p[0]) * 0.5
	ry := scalar.FAbs(p[3]-p[1]) * 0.5

	if it.Type == ItemOval {
		if fill {
			r.Ellipse(cx, cy, rx, ry, 0, it.Fill)
		}

		if outline {
			r.Ellipse(cx, cy, rx, ry, lw, it.Outline)
		}

		return
	}

	const seg = 48

	var pts [seg + 2][2]float32

	pts[0] = [2]float32{cx, cy}

	for k := 0; k <= seg; k++ {
		a := (it.Start + it.Extent*float32(k)/seg) * 3.14159265 / 180

		pts[k+1] = [2]float32{
			cx + rx*float32(math.Cos(float64(a))),
			cy - ry*float32(math.Sin(float64(a))),
		}
	}

	if fill {
		r.Polygon(pts[:], it.Fill)
	}

	if outline {
		for k := 1; k <= seg; k++ {
			r.Line(pts[k][0], pts[k][1], pts[k+1][0], pts[k+1][1], lw, it.Outline)
		}
	}
}

func canvasText(rd *rasm.Renderer, caption *text.Text, it *Item, ox, oy float32) {
	p := it.Coords
	if it.Text == "" || len(p) < 2 {
		return
	}

	size := canvasTextSize(rd, it)
	tw := float32(0)

	if it.Anchor&rasm.AnchorW == 0 { // the width only moves centred / right text
		tw = canvasTextWidth(rd, it, size)
	}

	x, y := textItemOrigin(it, p, ox, oy, size, tw)

	run := rd.TextResources().Layout(it.Family, it.TextFlags|int(rd.TextMode()), size, it.Text)
	caption.PaintRun(rd, scalar.FloorF(x+0.5), scalar.FloorF(y+0.5), run, it.canvasColor())
}

func outsideCanvasClip(rd *rasm.Renderer, ci *cItem, ox, oy float32, clip image.Rectangle) bool {
	b, ok := citemBBoxEx(rd, ci, false)
	if !ok {
		return false
	}

	outsideX := ox+b[2] < float32(clip.Min.X) || ox+b[0] >= float32(clip.Max.X)
	outsideY := oy+b[3] < float32(clip.Min.Y) || oy+b[1] >= float32(clip.Max.Y)

	return outsideX || outsideY
}

// Draw paints the canvas background and display list.
func (n *Canvas) Draw(rd *rasm.Renderer) {
	if n.HasBG {
		rd.FillF(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), n.BG)
	}

	d := &n.data

	d.damagedPx = 0
	d.allDamaged = false

	rd.ClipPush(n.X, n.Y, n.W, n.H)

	ox := float32(n.X - n.ScrollX)
	oy := float32(n.Y - n.Scroll)

	clip := rd.Clip
	region := clip.Dx() * clip.Dy()
	small := region*4 < n.W*n.H // a damage rectangle, not the canvas

	for i := range d.items {
		ci := &d.items[i]
		it := &ci.it

		if it.Type == ItemPass { // The raster renderer skips effect passes.
			continue
		}

		if small && outsideCanvasClip(rd, ci, ox, oy, clip) {
			continue // entirely outside the region being redrawn
		}

		if it.ClipOn != 0 { // overflow: hidden / scroll containers
			rd.ClipPush(int(scalar.FloorF(ox+it.Clip[0])), int(scalar.FloorF(oy+it.Clip[1])),
				int(math.Ceil(float64(it.Clip[2]))), int(math.Ceil(float64(it.Clip[3]))))
			canvasItemDraw(rd, n.caption, ci, ox, oy)
			rd.ClipPop()
		} else {
			canvasItemDraw(rd, n.caption, ci, ox, oy)
		}
	}

	rd.ClipPop()
}

// Arrange places managed children at scrolled canvas coordinates.
func (n *Canvas) Arrange(rd *rasm.Renderer) {
	r := n.LayoutRect
	for _, c := range n.Kids {
		if c == &n.caption.Base {
			n.caption.Fit(rd)

			continue
		}

		if n.layout.Managed(c, frame.GeomPlace) {
			n.layout.Place(rd, c, r.Xmin-float32(n.ScrollX), r.Ymin-float32(n.Scroll), r.W(), r.H())
		} else {
			c.LayoutRect = rasm.Rect{}
			c.X, c.Y, c.W, c.H = 0, 0, 0, 0
		}
	}
}

// Hit checks managed children first and optionally restricts picking to items.
func (n *Canvas) Hit(x, y int) *rasm.Base {
	f := n.layout.HitManaged(x, y)
	if f != nil || !n.EventsEnabled() {
		return f
	}

	d := &n.data
	if !d.hitItems {
		return &n.Base
	}

	px := float32(x - (n.X - n.ScrollX))
	py := float32(y - (n.Y - n.Scroll))
	rd := rasm.RendererOf(n)

	for i := len(d.items) - 1; i >= 0; i-- {
		it := &d.items[i].it
		if it.Hidden != 0 || it.NoHit != 0 {
			continue
		}

		b, ok := citemBBoxEx(rd, &d.items[i], true)
		if !ok {
			continue
		}

		insideX := px >= b[0] && px < b[2]
		insideY := py >= b[1] && py < b[3]

		if !insideX || !insideY {
			continue
		}

		if it.ClipOn != 0 {
			outsideX := px < it.Clip[0] || px >= it.Clip[0]+it.Clip[2]
			outsideY := py < it.Clip[1] || py >= it.Clip[1]+it.Clip[3]

			if outsideX || outsideY {
				continue
			}
		}

		return &n.Base
	}

	return nil
}

// SetHitItems limits canvas picking to visible, hittable items when enabled.
func (w *Canvas) SetHitItems(on bool) {
	w.Stale()

	w.data.hitItems = on
}

// DrawTree paints the canvas and clips managed children to its bounds.
func (w *Canvas) DrawTree(rd *rasm.Renderer) {
	w.layout.DrawManaged(rd)
}

// textItemOrigin computes the text baseline from its anchor.
func textItemOrigin(it *Item, p []float32, ox, oy, size, tw float32) (x, y float32) {
	asc := size * 0.72

	x = ox + p[0] - frame.AnchorOffset(it.Anchor, tw, rasm.AnchorW, rasm.AnchorE)
	y = oy + p[1] + asc - frame.AnchorOffset(it.Anchor, asc, rasm.AnchorN, rasm.AnchorS)

	return x, y
}
