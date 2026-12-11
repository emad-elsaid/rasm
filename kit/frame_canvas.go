// Canvas display list frames (port of kit/intern/kit_frame.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"math"

	"github.com/emad-elsaid/bui-go/gpu"
)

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
		nf = ClampI(item.NEffectFloats, 0, len(item.EffectFloats))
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
		b[0] = min(p[0], p[2])
		b[1] = min(p[1], p[3])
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
		x0 = min(x0, p[k])
		x1 = max(x1, p[k])
		y0 = min(y0, p[k+1])
		y1 = max(y1, p[k+1])
	}
	var m float32
	if tight {
		if it.Type == ItemLine {
			m = max(it.Width*0.5, 3)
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
	Invalidate(n)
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
	x0 := max(n.X, int(FloorF(ox+b[0])))
	y0 := max(n.Y, int(FloorF(oy+b[1])))
	x1 := min(n.X+n.W, int(math.Ceil(float64(ox+b[2]))))
	y1 := min(n.Y+n.H, int(math.Ceil(float64(oy+b[3]))))
	if x1 > x0 && y1 > y0 {
		d := canvasOf(n)
		d.damagedPx += int64(x1-x0) * int64(y1-y0)
		if d.damagedPx*2 > int64(n.W)*int64(n.H) {
			canvasDamageAll(n)
			return
		}
		ctx.DirtyRect(R(x0, y0, x1-x0, y1-y0))
	}
}

func (rd *Renderer) canvasStore(n *Node, item *CanvasItem, replace bool) {
	if !SameClass(n, canvasClass) {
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
func CanvasSetItem(n *Node, item *CanvasItem) { RendererOf(n).canvasStore(n, item, true) }

// CanvasAddItem is BK_canvas_add_item: no id lookup.
func CanvasAddItem(n *Node, item *CanvasItem) { RendererOf(n).canvasStore(n, item, false) }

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
	if !SameClass(n, canvasClass) {
		return
	}
	d := canvasOf(n)
	rd := RendererOf(n)
	index = ClampI(index, 0, len(d.items))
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
	if !SameClass(n, canvasClass) {
		return
	}
	d := canvasOf(n)
	rd := RendererOf(n)
	for i := max(0, count); i < len(d.items); i++ {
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
	rd := RendererOf(n)
	if id < 0 {
		d.items = d.items[:0]
		d.idxValid = false
		Invalidate(n)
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
	rd := RendererOf(n)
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
	return 1 - ClampF(it.Fade, 0, 1)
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
		x0 := min(p[0], p[2])
		y0 := min(p[1], p[3])
		w := fabsf(p[2] - p[0])
		h := fabsf(p[3] - p[1])
		if (it.Type == ItemRoundrect || it.Radius > 0) && fill && !outline {
			r.RoundRect(ox+x0, oy+y0, w, h, it.Radius, it.Fill)
		} else if it.Type == ItemRoundrect || it.Radius > 0 {
			wb := gpu.WidgetBase{
				Rect:      [4]float32{ox + x0, oy + y0, w, h},
				Rad:       it.Radius,
				Radi:      max(0, it.Radius-lw),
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
		shape := [4]float32{ox + min(p[0], p[2]), oy + min(p[1], p[3]),
			fabsf(p[2] - p[0]), fabsf(p[3] - p[1])}
		box := [4]float32{ox + min(p[4], p[6]), oy + min(p[5], p[7]),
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
		r.DrawText(FloorF(x+0.5), FloorF(y+0.5), it.Text, size, c)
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
	region := max(0, clip[2]-clip[0]) * max(0, clip[3]-clip[1])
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
			rd.ClipPush(int(FloorF(ox+it.Clip[0])), int(FloorF(oy+it.Clip[1])),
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
	rd := RendererOf(n)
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

var canvasClass = NewClass(canvasBehaviour{}, ClassMeta{Caps: CapCanvas})

// CanvasSetHitItems makes each canvas item pickable.
func CanvasSetHitItems(n *Node, on bool) { SetPropNum(n, "hititems", Btof(on)) }
