// SPDX-License-Identifier: GPL-3.0-or-later

// Package canvas draws an ordered display list.
package canvas

import (
	"math"
	"slices"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/geometry"
)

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

// CanvasItem stores display-list geometry and uses gpu.Pixmap for BKCanvasItem image references.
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

// Canvas displays an ordered list of graphics and managed child widgets.
type Canvas struct {
	kit.Base
	kit.Background

	kit.VerticalScroll
	kit.HorizontalScroll
	data canvasData
}

// New creates a canvas for display-list items.
func New(o Opt) *Canvas {
	n := &Canvas{}
	kit.InitBase(n, &n.Background, &n.VerticalScroll, &n.HorizontalScroll)
	o.Apply(n)

	return n
}

// WidgetInfo returns the canvas widget's class metadata.
func (*Canvas) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "canvas", Caps: kit.CapCanvas}
}

// Destroy discards the display list and picking state.
func (w *Canvas) Destroy() {
	w.data = canvasData{}
}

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
	for i := range iw * ih {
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
	if item.Type == ItemEffect || item.Type == ItemPass {
		nf = kit.ClampI(item.NEffectFloats, 0, len(item.EffectFloats))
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

// imageBox is citem_image_box: an image item's box in canvas space.
func (ci *cItem) imageBox() (b [4]float32, ok bool) {
	it := &ci.it
	p := it.Coords
	if len(p) >= 4 {
		b[0] = min(p[0], p[2])
		b[1] = min(p[1], p[3])
		b[2] = kit.FAbs(p[2] - p[0])
		b[3] = kit.FAbs(p[3] - p[1])

		return b, b[2] > 0 && b[3] > 0
	}
	if len(p) < 2 || ci.img == nil || ci.img.W <= 0 || ci.img.H <= 0 {
		return b, false
	}

	w, h := ci.img.W, ci.img.H
	b[0] = p[0] - float32(geometry.AnchorOffset(it.Anchor, w, kit.AnchorW, kit.AnchorE))
	b[1] = p[1] - float32(geometry.AnchorOffset(it.Anchor, h, kit.AnchorN, kit.AnchorS))
	b[2] = float32(w)
	b[3] = float32(h)

	return b, true
}

// citemBBoxEx returns tight bounds for hits or expanded bounds for damage.
func citemBBoxEx(rd *kit.Renderer, ci *cItem, tight bool) ([4]float32, bool) {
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

func canvasTextBounds(rd *kit.Renderer, it *CanvasItem, tight bool) [4]float32 {
	size := canvasTextSize(rd, it)
	tw := canvasTextWidth(it, size)
	x, base := textItemOrigin(it, it.Coords, 0, 0, size, tw)
	if tight {
		return [4]float32{x, base - size*0.85, x + tw, base + size*0.25}
	}

	return [4]float32{x - size - 2, base - size*1.5 - 2, x + tw + size + 2, base + size*0.75 + 2}
}

func canvasTextSize(rd *kit.Renderer, it *CanvasItem) float32 {
	if it.Size <= 0 {
		return rd.FontSize()
	}

	return it.Size
}

func canvasTextWidth(it *CanvasItem, size float32) float32 {
	if w, ok := gpu.MeasureText(it.Family, it.TextFlags|int(kit.TextMode()), size, it.Text); ok {
		return w
	}

	return float32(len(it.Text)) * size * 0.55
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
	kit.Invalidate(n)
}

func canvasDamage(rd *kit.Renderer, n *Canvas, ci *cItem) {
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
	x0 := max(n.X, int(kit.FloorF(ox+b[0])))
	y0 := max(n.Y, int(kit.FloorF(oy+b[1])))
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
	ctx.DirtyRect(kit.R(x0, y0, x1-x0, y1-y0))
}

func canvasStore(rd *kit.Renderer, n *Canvas, item *CanvasItem, replace bool) {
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

// SetItem is BK_canvas_set_item: insert or replace by id.
func (n *Canvas) SetItem(item *CanvasItem) {
	if n != nil {
		canvasStore(kit.RendererOf(n), n, item, true)
	}
}

// AddItem is BK_canvas_add_item: no id lookup.
func (n *Canvas) AddItem(item *CanvasItem) {
	if n != nil {
		canvasStore(kit.RendererOf(n), n, item, false)
	}
}

// citem_image_same uses the source path; borrowed pixmaps use pointer identity here.
func citemImageSame(c *cItem, it *CanvasItem) bool {
	return it.Pixmap != nil && len(it.RGBA) == 0 && c.img == it.Pixmap &&
		c.it.Fit == it.Fit && c.it.Frame == it.Frame && c.it.Fade == it.Fade
}

func citemSame(c *cItem, it *CanvasItem) bool {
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
func (n *Canvas) PutItem(index int, item *CanvasItem) {
	if n == nil {
		return
	}
	d := &n.data
	rd := kit.RendererOf(n)
	index = kit.ClampI(index, 0, len(d.items))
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
	d.idxValid = false                   // ids may have changed
}

// Truncate is BK_canvas_truncate.
func (n *Canvas) Truncate(count int) {
	if n == nil {
		return
	}
	d := &n.data
	rd := kit.RendererOf(n)

	count = kit.ClampI(count, 0, len(d.items))
	for i := count; i < len(d.items); i++ {
		canvasDamage(rd, n, &d.items[i])
	}

	clear(d.items[count:])
	d.items = d.items[:count]
	d.idxValid = false
}

// Delete is BK_canvas_delete; id < 0 drops all.
func (n *Canvas) Delete(id int) {
	d := &n.data
	rd := kit.RendererOf(n)
	if id < 0 {
		clear(d.items) // release the dropped refs
		d.items = d.items[:0]
		d.idxValid = false
		kit.Invalidate(n)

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

// Raise is BK_canvas_raise.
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
	rd := kit.RendererOf(n)
	if toTop {
		canvasDamage(rd, n, &d.items[len(d.items)-1])
	} else {
		canvasDamage(rd, n, &d.items[0])
	}
}

// Count is BK_canvas_count.
func (n *Canvas) Count() int {
	return len(n.data.items)
}

// Measure requests a ten-by-five unit drawing area.
func (w *Canvas) Measure(rd *kit.Renderer) (int, int) {
	return 10 * rd.Unit(), 5 * rd.Unit()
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

func citemImageAlpha(it *CanvasItem) float32 {
	return 1 - kit.ClampF(it.Fade, 0, 1)
}

func citemImageResolve(rd *kit.Renderer, ci *cItem, ox, oy float32) ([4]float32, bool) {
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
	outsideX := b[0]+b[2] <= float32(c[0]) || b[0] >= float32(c[2])
	outsideY := b[1]+b[3] <= float32(c[1]) || b[1] >= float32(c[3])

	return b, !outsideX && !outsideY
}

// canvasItemDraw is canvas_item_draw: draw one item into the raster.
func canvasItemDraw(rd *kit.Renderer, ci *cItem, ox, oy float32) {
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
			kit.FAbs(p[2] - p[0]), kit.FAbs(p[3] - p[1]),
		}
		box := [4]float32{
			ox + min(p[4], p[6]), oy + min(p[5], p[7]),
			kit.FAbs(p[6] - p[4]), kit.FAbs(p[7] - p[5]),
		}
		r.BoxShadow(shape, it.Radius, it.Width, it.Fill, box, it.Size)
	case ItemOval, ItemArc:
		canvasEllipse(rd, it, ox, oy, lw)
	case ItemLine:
		drawPolyline(r, p, len(p)/2, ox, oy, it.canvasColor(), lw, false)
	case ItemPolygon:
		canvasPolygon(rd, it, ox, oy, lw)
	case ItemText:
		canvasText(rd, it, ox, oy)
	case ItemEffect, ItemImage:
		if b, ok := citemImageResolve(rd, ci, ox, oy); ok {
			r.DrawImage(b[0], b[1], b[2], b[3], ci.img, nil, citemImageAlpha(it), 0)
		}
	}
}

func (it *CanvasItem) canvasColor() [4]float32 {
	if it.Fill[3] > 0 {
		return it.Fill
	}

	return it.Outline
}

func canvasRect(rd *kit.Renderer, it *CanvasItem, ox, oy, lw float32) {
	p := it.Coords
	if len(p) < 4 {
		return
	}

	x := ox + min(p[0], p[2])
	y := oy + min(p[1], p[3])
	w := kit.FAbs(p[2] - p[0])
	h := kit.FAbs(p[3] - p[1])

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
		Corners:   kit.CnrAll,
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

func canvasPolygon(rd *kit.Renderer, it *CanvasItem, ox, oy, lw float32) {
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

func canvasEllipse(rd *kit.Renderer, it *CanvasItem, ox, oy, lw float32) {
	p := it.Coords
	if len(p) < 4 {
		return
	}

	r := rd.R
	fill := it.Fill[3] > 0
	outline := it.Outline[3] > 0
	cx := ox + (p[0]+p[2])*0.5
	cy := oy + (p[1]+p[3])*0.5
	rx := kit.FAbs(p[2]-p[0]) * 0.5
	ry := kit.FAbs(p[3]-p[1]) * 0.5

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

func canvasText(rd *kit.Renderer, it *CanvasItem, ox, oy float32) {
	p := it.Coords
	if it.Text == "" || len(p) < 2 {
		return
	}

	size := canvasTextSize(rd, it)
	tw := float32(0)
	if it.Anchor&kit.AnchorW == 0 { // the width only moves centred / right text
		tw = canvasTextWidth(it, size)
	}
	x, y := textItemOrigin(it, p, ox, oy, size, tw)

	rd.R.SetFont(it.Family, it.TextFlags|int(kit.TextMode()))
	rd.R.DrawText(kit.FloorF(x+0.5), kit.FloorF(y+0.5), it.Text, size, it.canvasColor())
}

func outsideCanvasClip(rd *kit.Renderer, ci *cItem, ox, oy float32, clip [4]int) bool {
	b, ok := citemBBoxEx(rd, ci, false)
	if !ok {
		return false
	}
	outsideX := ox+b[2] < float32(clip[0]) || ox+b[0] >= float32(clip[2])
	outsideY := oy+b[3] < float32(clip[1]) || oy+b[1] >= float32(clip[3])

	return outsideX || outsideY
}

// Draw paints the canvas background and display list.
func (n *Canvas) Draw(rd *kit.Renderer) {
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
	region := max(0, clip[2]-clip[0]) * max(0, clip[3]-clip[1])
	small := region*4 < n.W*n.H // a damage rectangle, not the canvas

	for i := range d.items {
		ci := &d.items[i]
		it := &ci.it
		if it.Type == ItemPass { // effects and passes wait for the GPU phase
			continue
		}
		if small && outsideCanvasClip(rd, ci, ox, oy, clip) {
			continue // entirely outside the region being redrawn
		}
		if it.ClipOn != 0 { // overflow: hidden / scroll containers
			rd.ClipPush(int(kit.FloorF(ox+it.Clip[0])), int(kit.FloorF(oy+it.Clip[1])),
				int(math.Ceil(float64(it.Clip[2]))), int(math.Ceil(float64(it.Clip[3]))))
			canvasItemDraw(rd, ci, ox, oy)
			rd.ClipPop()
		} else {
			canvasItemDraw(rd, ci, ox, oy)
		}
	}
	rd.ClipPop()
}

// Arrange places managed children at scrolled canvas coordinates.
func (n *Canvas) Arrange(rd *kit.Renderer) {
	for _, c := range n.Kids {
		if geometry.Managed(c, kit.GeomPlace) {
			geometry.Place(rd, c, n.X-n.ScrollX, n.Y-n.Scroll, n.W, n.H)
		} else {
			c.X, c.Y, c.W, c.H = 0, 0, 0, 0
		}
	}
}

// Hit checks managed children first and optionally restricts picking to items.
func (n *Canvas) Hit(x, y int) *kit.Base {
	f := geometry.Hit(&n.Base, x, y)
	if f != nil || !n.EventsEnabled() {
		return f
	}
	d := &n.data
	if !d.hitItems {
		return &n.Base
	}

	px := float32(x - (n.X - n.ScrollX))
	py := float32(y - (n.Y - n.Scroll))
	rd := kit.RendererOf(n)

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
func (w *Canvas) DrawTree(rd *kit.Renderer) {
	geometry.DrawTree(rd, &w.Base)
}

// textItemOrigin is text_item_origin: a text item's baseline from its anchor.
func textItemOrigin(it *CanvasItem, p []float32, ox, oy, size, tw float32) (x, y float32) {
	asc := size * 0.72
	x = ox + p[0] - float32(geometry.AnchorOffset(it.Anchor, int(tw), kit.AnchorW, kit.AnchorE))
	y = oy + p[1] + asc - float32(geometry.AnchorOffset(it.Anchor, int(asc), kit.AnchorN, kit.AnchorS))

	return x, y
}
