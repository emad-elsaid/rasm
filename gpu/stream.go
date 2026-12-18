// An attached Sink receives drawing primitives instead of rasterized pixels.

// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"cmp"
	"math"
	"slices"
)

// vec2 is a screen-space position.
type vec2 = [2]float32

// Clipped views share scissor state and idle triangle storage.
type sinkState struct {
	rect  [4]int
	valid bool
	spare streamBatch
	peak  int
}

func sinkFunc(s Sink) *FuncSink {
	f, _ := s.(*FuncSink)

	return f
}

// AttachSink directs drawing to s and releases the previous software frame for a non-nil sink.
func (r *Raster) AttachSink(s Sink) {
	if s != nil {
		r.cpu = nil
		r.stream = &sinkState{}
	} else if r.sink != nil {
		r.stream = nil
		r.Invalidate()
	}
	r.sink = s
	if s != nil {
		if state, ok := s.(alphaSink); ok {
			state.SetAlpha(r.alpha != 0)
		}
		s.Font(r.fontFamily, r.textFlags(r.fontFlags))
	}
}

// DetachSink stops forwarding drawing commands.
func (r *Raster) DetachSink() {
	r.AttachSink(nil)
}

// SinkAttached reports whether a drawing sink is active.
func (r *Raster) SinkAttached() bool {
	return r.sink != nil
}

// clipEmpty reports a clip that cannot draw; the sink has no empty-scissor
// representation (w/h <= 0 means "no clip"), so emission must skip.
func (r *Raster) clipEmpty() bool {
	return r.cx0 >= r.cx1 || r.cy0 >= r.cy1
}

// endSinkFrame closes the frame the sink saw begun in BeginFrame.
func (r *Raster) endSinkFrame() {
	if r.sink != nil {
		s := r.stream
		if s.peak < cap(s.spare.col)/4 {
			s.spare = streamBatch{}
		}
		s.peak = 0
		r.sink.EndFrame()
	}
}

// emitClip reports whether the same sink remains attached after the scissor callback.
func (r *Raster) emitClip() bool {
	if r.sink == nil {
		return false
	}
	c := [4]int{r.cx0, r.cy0, r.cx1 - r.cx0, r.cy1 - r.cy0}
	if c[0] == 0 && c[1] == 0 && c[2] == r.w && c[3] == r.h {
		c = [4]int{}
	}
	if r.stream.valid && r.stream.rect == c {
		return true
	}

	return r.setSinkScissor(c)
}

func (r *Raster) setSinkScissor(c [4]int) bool {
	state := r.stream
	state.rect, state.valid = c, true
	r.sink.Scissor(c[0], c[1], c[2], c[3])

	return r.stream == state
}

// streamBatch builds one sink primitive list.
type streamBatch struct {
	co  [][2]float32
	col [][4]float32
}

func (b *streamBatch) tri(a, c, d vec2, ca, cc, cd [4]float32) {
	b.co = append(b.co, a, c, d)
	b.col = append(b.col, ca, cc, cd)
}

func (b *streamBatch) quad(a, c, d, e vec2, col [4]float32) {
	b.tri(a, c, d, col, col, col)
	b.tri(a, d, e, col, col, col)
}

func (r *Raster) takeBatch() streamBatch {
	if r.stream == nil {
		return streamBatch{}
	}
	b := r.stream.spare
	r.stream.spare = streamBatch{}

	return b
}

func (r *Raster) emitBatch(b *streamBatch) {
	if len(b.co) < 3 || r.clipEmpty() || !r.emitClip() {
		return
	}
	r.emitRawBatch(b)
}

func (r *Raster) emitRawBatch(b *streamBatch) {
	if len(b.co) < 3 || r.sink == nil {
		return
	}
	state := r.stream
	f := sinkFunc(r.sink)
	borrow := f != nil && f.BorrowTriangles
	r.sink.Triangles(b.co, b.col)
	if borrow && int64(cap(b.co))*8+int64(cap(b.col))*16 <= maxScratchBytes {
		state.peak = max(state.peak, len(b.col))
		state.spare = streamBatch{co: b.co[:0], col: b.col[:0]}
	}
}

func lerp4(a, b [4]float32, t float32) [4]float32 {
	var c [4]float32
	for k := range 4 {
		c[k] = a[k] + (b[k]-a[k])*t
	}

	return c
}

// curveSegs bounds chord error by r*angle²/8 while preserving small shapes' sampling density.
func curveSegs(radius float32, sweep, density float64, minimum int) int {
	if !(radius > 0) {
		return minimum
	}
	const tolerance = 1.0 / 1024
	const fanBudget = (1 << 20) / (3 * 24) // 1 MiB of position and color triples
	r := float64(radius)
	n := min(r*density, sweep*math.Sqrt(r/(8*tolerance)))

	return max(minimum, int(math.Ceil(min(n, fanBudget))))
}

func arcSegs(rad float32) int {
	return curveSegs(rad, math.Pi/2, 6, 2)
}

// roundedPath samples a rounded box outline in order: four arcs joined by
// the straight edges, y down. Square corners keep their exact point.
func roundedPath(x, y, w, h, rad float32, corners, segs int) []vec2 {
	if w <= 0 || h <= 0 {
		return nil
	}
	rad = clampf(rad, 0, fminf(w, h)*0.5)
	var rr [4]float32
	if corners&CornerTopLeft != 0 {
		rr[0] = rad
	}
	if corners&CornerTopRight != 0 {
		rr[1] = rad
	}
	if corners&CornerBottomRight != 0 {
		rr[2] = rad
	}
	if corners&CornerBottomLeft != 0 {
		rr[3] = rad
	}
	centers := [4]vec2{
		{x + rr[0], y + rr[0]},
		{x + w - rr[1], y + rr[1]},
		{x + w - rr[2], y + h - rr[2]},
		{x + rr[3], y + h - rr[3]},
	}
	starts := [4]float32{float32(math.Pi), 1.5 * float32(math.Pi), 0, 0.5 * float32(math.Pi)}
	p := make([]vec2, 0, 4*(segs+1))
	step := (float32(math.Pi) * 0.5) / float32(segs)

	for c := range 4 {
		cx, cy, rr2 := centers[c][0], centers[c][1], rr[c]
		if rr2 <= 0 {
			for i := 0; i <= segs; i++ {
				p = append(p, vec2{cx, cy})
			}
			continue
		}

		a := starts[c]
		for i := 0; i <= segs; i++ {
			ang := a + step*float32(i)
			p = append(p, vec2{
				cx + rr2*float32(math.Cos(float64(ang))),
				cy + rr2*float32(math.Sin(float64(ang))),
			})
		}
	}

	return p
}

func circleSegs(rx, ry float32) int {
	return curveSegs(fmaxf(rx, ry), 2*math.Pi, 12, 16)
}

// ellipsePath samples an ellipse, n points, no duplicate end.
func ellipsePath(cx, cy, rx, ry float32, n int) []vec2 {
	p := make([]vec2, n)
	for i := range n {
		a := 2 * float32(math.Pi) * float32(i) / float32(n)
		p[i] = vec2{
			cx + rx*float32(math.Cos(float64(a))),
			cy + ry*float32(math.Sin(float64(a))),
		}
	}

	return p
}

// fan emits a triangle fan from center to a convex path.
func (b *streamBatch) fan(path []vec2, center vec2, cc [4]float32, cols [][4]float32) {
	n := len(path)
	if n < 3 {
		return
	}

	for i := range n {
		c1, c2 := cc, cc
		if cols != nil {
			c1, c2 = cols[i], cols[(i+1)%n]
		}
		b.tri(center, path[i], path[(i+1)%n], cc, c1, c2)
	}
}

// ribbon emits the band between two matching paths.
func (b *streamBatch) ribbon(outer, inner []vec2, col [4]float32) {
	n := len(outer)
	if n != len(inner) || n < 2 {
		return
	}

	for i := range n {
		j := (i + 1) % n
		b.tri(outer[i], inner[i], inner[j], col, col, col)
		b.tri(outer[i], inner[j], outer[j], col, col, col)
	}
}

// fringe emits the swept 1px band below a shape's bottom boundary: the
// emboss region of the widget shader.
func (b *streamBatch) fringe(path []vec2, cy, dy float32, col [4]float32) {
	n := len(path)
	if n < 2 {
		return
	}

	for i := range n {
		j := (i + 1) % n
		a, c := path[i], path[j]
		if a[1] < cy && c[1] < cy {
			continue
		}
		b.quad(a, c, vec2{c[0], c[1] + dy}, vec2{a[0], a[1] + dy}, col)
	}
}

// -- primitive emission ---------------------------------------------------

func (r *Raster) streamFillRect(x, y, w, h float32, rgba [4]float32) {
	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok {
		return
	}
	if !(rgba[3] > 0) {
		return
	}
	b := r.takeBatch()
	b.quad(vec2{x, y}, vec2{x + w, y}, vec2{x + w, y + h}, vec2{x, y + h}, rgba)
	r.emitBatch(&b)
}

func (r *Raster) streamRoundRect(x, y, w, h, radius float32, rgba [4]float32) {
	if w <= 0 || h <= 0 {
		return
	}
	rad := fminf(radius, fminf(w, h)*0.5)
	if rad <= 0.25 {
		r.streamFillRect(x, y, w, h, rgba)

		return
	}
	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok {
		return
	}
	if !(rgba[3] > 0) {
		return
	}
	path := roundedPath(x, y, w, h, rad, CornerAll, arcSegs(rad))
	b := r.takeBatch()
	b.fan(path, vec2{x + w*0.5, y + h*0.5}, rgba, nil)
	r.emitBatch(&b)
}

func (r *Raster) streamCircle(cx, cy, radius, lineWidth float32, rgba [4]float32) {
	if radius <= 0 {
		return
	}
	ext := radius + fmaxf(lineWidth, 0) + 1
	if _, _, _, _, ok := r.clipBox(cx-ext, cy-ext, cx+ext, cy+ext); !ok {
		return
	}
	if !(rgba[3] > 0) {
		return
	}
	segs := circleSegs(radius, radius)
	b := r.takeBatch()
	if lineWidth > 0 {
		half := lineWidth * 0.5
		ro, ri := radius+half, fmaxf(radius-half, 0)
		no := curveSegs(ro, 2*math.Pi, 6, 16)
		outer := ellipsePath(cx, cy, ro, ro, no)
		inner := ellipsePath(cx, cy, ri, ri, no)
		b.ribbon(outer, inner, rgba)
	} else {
		b.fan(ellipsePath(cx, cy, radius, radius, segs), vec2{cx, cy}, rgba, nil)
	}
	r.emitBatch(&b)
}

func (r *Raster) streamEllipse(cx, cy, rx, ry, lineWidth float32, rgba [4]float32) {
	rx, ry = absf(rx), absf(ry)
	if rx <= 0 || ry <= 0 {
		return
	}
	if absf(rx-ry) < 1e-3 {
		r.streamCircle(cx, cy, rx, lineWidth, rgba)

		return
	}
	ext := fmaxf(lineWidth, 0) + 1
	if _, _, _, _, ok := r.clipBox(cx-rx-ext, cy-ry-ext, cx+rx+ext, cy+ry+ext); !ok {
		return
	}
	if !(rgba[3] > 0) {
		return
	}
	b := r.takeBatch()
	if lineWidth > 0 {
		half := lineWidth * 0.5
		no := circleSegs(rx, ry)
		outer, inner := ellipseRing(cx, cy, rx, ry, half, no)
		b.ribbon(outer, inner, rgba)
	} else {
		b.fan(ellipsePath(cx, cy, rx, ry, circleSegs(rx, ry)), vec2{cx, cy}, rgba, nil)
	}
	r.emitBatch(&b)
}

// ellipseRing samples the band half pixels either side of an ellipse along
// its normal, the first-order distance the CPU coverage uses.
func ellipseRing(cx, cy, rx, ry, half float32, n int) (outer, inner []vec2) {
	outer = make([]vec2, n)

	inner = make([]vec2, n)
	for i := range n {
		a := 2 * float32(math.Pi) * float32(i) / float32(n)
		ca, sa := float32(math.Cos(float64(a))), float32(math.Sin(float64(a)))
		px, py := cx+rx*ca, cy+ry*sa
		nx, ny := ca/rx, sa/ry
		l := sqrtf(nx*nx + ny*ny)
		if l == 0 {
			l = 1
		}
		nx, ny = nx/l, ny/l
		outer[i] = vec2{px + nx*half, py + ny*half}
		inner[i] = vec2{px - nx*half, py - ny*half}
	}

	return outer, inner
}

// streamLine emits axis-aligned quads, one-pixel diagonal lines or capsule fans for thicker diagonals.
func (r *Raster) streamLine(x1, y1, x2, y2, width float32, rgba [4]float32) {
	if width <= 0 {
		width = 1
	}
	if y1 == y2 {
		xa, xb := fminf(x1, x2), fmaxf(x1, x2)
		r.streamFillRect(xa, y1-(width-1)*0.5, fmaxf(xb-xa, 1), width, rgba)

		return
	}
	if x1 == x2 {
		ya, yb := fminf(y1, y2), fmaxf(y1, y2)
		r.streamFillRect(x1-(width-1)*0.5, ya, width, fmaxf(yb-ya, 1), rgba)

		return
	}
	ax, ay, bx, by := x1+0.5, y1+0.5, x2+0.5, y2+0.5
	hw := width * 0.5
	if _, _, _, _, ok := r.clipBox(
		fminf(ax, bx)-hw-1, fminf(ay, by)-hw-1,
		fmaxf(ax, bx)+hw+1, fmaxf(ay, by)+hw+1); !ok {
		return
	}
	if !(rgba[3] > 0) {
		return
	}
	if width <= 1 {
		if !r.emitClip() {
			return
		}
		r.sink.Lines([][2]float32{{ax, ay}, {bx, by}},
			[][4]float32{rgba, rgba})

		return
	}
	segs := curveSegs(hw, 2*math.Pi, 24, 16)
	nx, ny := lineNormal(ax, ay, bx, by)
	b := r.takeBatch()

	for i := range segs {
		a := 2 * float32(math.Pi) * float32(i) / float32(segs)
		n := 2 * float32(math.Pi) * float32(i+1) / float32(segs)
		p := vec2{ax + hw*float32(math.Cos(float64(a))), ay + hw*float32(math.Sin(float64(a)))}
		q := vec2{ax + hw*float32(math.Cos(float64(n))), ay + hw*float32(math.Sin(float64(n)))}
		b.tri(vec2{ax, ay}, p, q, rgba, rgba, rgba)
	}

	for i := range segs {
		a := 2 * float32(math.Pi) * float32(i) / float32(segs)
		n := 2 * float32(math.Pi) * float32(i+1) / float32(segs)
		p := vec2{bx + hw*float32(math.Cos(float64(a))), by + hw*float32(math.Sin(float64(a)))}
		q := vec2{bx + hw*float32(math.Cos(float64(n))), by + hw*float32(math.Sin(float64(n)))}
		b.tri(vec2{bx, by}, p, q, rgba, rgba, rgba)
	}
	b.quad(vec2{ax + nx*hw, ay + ny*hw}, vec2{bx + nx*hw, by + ny*hw},
		vec2{bx - nx*hw, by - ny*hw}, vec2{ax - nx*hw, ay - ny*hw}, rgba)
	r.emitBatch(&b)
}

// lineNormal is the unit normal of a segment.
func lineNormal(ax, ay, bx, by float32) (float32, float32) {
	vx, vy := bx-ax, by-ay
	l := sqrtf(vx*vx + vy*vy)
	if l == 0 {
		return 0, 1
	}

	return -vy / l, vx / l
}

// -- widget emission ------------------------------------------------------

func (r *Raster) streamWidget(x, y, w, h, radius float32, corners int,
	innerTop, innerBottom, outline *[4]float32, outlineWidth float32, emboss *[4]float32,
) {
	if w <= 0 || h <= 0 {
		return
	}
	hw, hh := w*0.5, h*0.5
	rad := clampf(radius, 0, fminf(hw, hh))
	ow := float32(0)
	if outline != nil {
		ow = fmaxf(outlineWidth, 0)
	}
	hasEmboss := emboss != nil && emboss[3] > 0
	emb := float32(1)
	if hasEmboss {
		emb = 2
	}
	if _, _, _, _, ok := r.clipBox(x-1, y-1, x+w+1, y+h+emb); !ok {
		return
	}
	top := innerTop
	if top == nil {
		top = innerBottom
	}
	bot := innerBottom
	if bot == nil {
		bot = innerTop
	}
	segs := arcSegs(rad)
	outer := roundedPath(x, y, w, h, rad, corners, segs)
	center := vec2{x + hw, y + hh}
	if hasEmboss {
		b := r.takeBatch()
		b.fringe(outer, y+hh, 1, *emboss)
		r.emitBatch(&b)
	}
	if top != nil {
		r.streamWidgetFill(outer, center, top, bot, y, h)
	}
	if outline != nil && outline[3] > 0 && ow > 0 {
		if w-2*ow > 0 && h-2*ow > 0 {
			inner := roundedPath(x+ow, y+ow, w-2*ow, h-2*ow, rad-ow, corners, segs)
			b := r.takeBatch()
			b.ribbon(outer, inner, *outline)
			r.emitBatch(&b)
		} else {
			// The band covers the whole shape.
			b := r.takeBatch()
			b.fan(outer, center, *outline, nil)
			r.emitBatch(&b)
		}
	}
}

func (r *Raster) streamWidgetFill(outer []vec2, center vec2, top, bot *[4]float32, y, h float32) {
	cols := make([][4]float32, len(outer))

	gradient := bot != nil && *top != *bot
	for i, p := range outer {
		if gradient {
			t := clampf((p[1]-y)/h, 0, 1)
			cols[i] = lerp4(*top, *bot, t)
		} else {
			cols[i] = *top
		}
	}
	cc := cols[0]
	if gradient {
		cc = lerp4(*top, *bot, clampf((center[1]-y)/h, 0, 1))
	}
	b := r.takeBatch()
	b.fan(outer, center, cc, cols)
	r.emitBatch(&b)
}

func (r *Raster) streamWidgetBase(p *WidgetBase) {
	x, y, w, h := p.Rect[0], p.Rect[1], p.Rect[2], p.Rect[3]
	if w <= 0 || h <= 0 {
		return
	}

	px1 := p.Pixelsize
	if !(px1 > 0) {
		px1 = 1
	}

	hw, hh := w*0.5, h*0.5
	rad := clampf(p.Rad, 0, fminf(hw, hh))
	hwi, hhi := hw-px1, hh-px1
	radi := clampf(p.Radi, 0, fmaxf(0, fminf(hwi, hhi)))

	hasInner := p.Inner1[3] > 0 || p.Inner2[3] > 0 || p.AlphaChecker
	hasOutline := p.Outline[3] > 0
	hasEmboss := p.Emboss[3] > 0
	if !hasInner && !hasOutline && !hasEmboss {
		return
	}

	if _, _, _, _, ok := r.clipBox(x-1, y-1, x+w+1, y+h+px1+1); !ok {
		return
	}

	segs := arcSegs(fmaxf(rad, radi))
	outer := roundedPath(x, y, w, h, rad, p.Corners, segs)
	inner := roundedPath(x+px1, y+px1, w-2*px1, h-2*px1, radi, p.Corners, segs)
	if hasInner && (w-2*px1 <= 0 || h-2*px1 <= 0) {
		hasInner = false
	}

	if hasEmboss {
		b := r.takeBatch()
		b.fringe(outer, y+hh, px1, p.Emboss)
		r.emitBatch(&b)
	}

	if hasInner {
		// CPU order: the checker (or plain background), then the inner
		// color, then the outline ribbon.
		if p.AlphaChecker {
			r.streamChecker(p, inner, px1, radi)
		}

		r.streamBaseFill(p, inner, px1)
	}
	if hasOutline && px1 > 0 {
		if w-2*px1 > 0 && h-2*px1 > 0 {
			b := r.takeBatch()
			b.ribbon(outer, inner, p.Outline)
			r.emitBatch(&b)
		} else {
			b := r.takeBatch()
			b.fan(outer, vec2{x + hw, y + hh}, p.Outline, nil)
			r.emitBatch(&b)
		}
	}
}

func (r *Raster) streamChecker(p *WidgetBase, inner []vec2, px1, radi float32) {
	x, y, w, h := p.Rect[0], p.Rect[1], p.Rect[2], p.Rect[3]
	hw, hh := w*0.5, h*0.5
	hwi, hhi := hw-px1, hh-px1
	mean := [4]float32{130.0 / 255, 130.0 / 255, 130.0 / 255, 1}
	base := r.takeBatch()
	base.fan(inner, vec2{x + hw, y + hh}, mean, nil)
	r.emitBatch(&base)

	cells := r.takeBatch()
	iw, ih := w-2*px1, h-2*px1
	ix, iy := x+px1, y+px1
	// Clip to the frame but keep the original per-pixel lattice: the
	// checker parity is tied to x/y, not to the clipped corner.
	x0f, y0f := ix, iy
	x1f, y1f := ix, iy
	if cx0, cy0, cx1, cy1, ok := r.clipBox(ix, iy, ix+iw, iy+ih); ok {
		x0f += float32(math.Ceil(float64(float32(cx0) - ix)))
		y0f += float32(math.Ceil(float64(float32(cy0) - iy)))
		x1f += float32(math.Ceil(float64(float32(cx1) - ix)))
		y1f += float32(math.Ceil(float64(float32(cy1) - iy)))
	} else {
		x1f = x0f
		y1f = y0f
	}

	// one cell per pixel, so the 8 px checker reaches the rounded edge;
	// the mean base above covers the sub-pixel fringe
	for sy := y0f; sy < y1f; sy++ {
		for sx := x0f; sx < x1f; sx++ {
			c := vec2{sx + 0.5, sy + 0.5}
			if sdWidgetBox(c[0], c[1], x+hw, y+hh, hwi, hhi, radi, p.Corners) > 0 {
				continue
			}
			cell := (int((sx-x)/8) + int((sy-y)/8)) & 1
			g := float32(100) / 255
			if cell != 0 {
				g = float32(160) / 255
			}
			cells.quad(vec2{sx, sy}, vec2{sx + 1, sy}, vec2{sx + 1, sy + 1},
				vec2{sx, sy + 1}, [4]float32{g, g, g, 1})
		}
	}
	r.emitBatch(&cells)
}

func (r *Raster) streamBaseFill(p *WidgetBase, inner []vec2, px1 float32) {
	x, y, w, h := p.Rect[0], p.Rect[1], p.Rect[2], p.Rect[3]
	cc := p.Inner1
	ctr := vec2{x + w*0.5, y + h*0.5}
	cols := make([][4]float32, len(inner))
	if p.Inner1 != p.Inner2 {
		shade := func(q vec2) [4]float32 {
			var t float32
			if p.ShadeHorizontal {
				t = clampf((q[0]-(x+px1))/fmaxf(1, w-2*px1), 0, 1)
			} else {
				t = clampf((q[1]-(y+px1))/fmaxf(1, h-2*px1), 0, 1)
			}

			return lerp4(p.Inner1, p.Inner2, t)
		}

		cc = shade(ctr)
		for i, q := range inner {
			cols[i] = shade(q)
		}
	} else {
		for i := range cols {
			cols[i] = p.Inner1
		}
	}
	if cc[3] > 0 {
		b := r.takeBatch()
		b.fan(inner, ctr, cc, cols)
		r.emitBatch(&b)
	}
}

// -- polygon / gradient / color helpers -----------------------------------

type polyEdge struct{ a, c vec2 }

// evenOddTris decomposes a polygon (even-odd) into trapezoid triangles at
// every vertex and self-intersection row, so concave and crossing outlines
// fill as the CPU does.
func evenOddTris(pts []vec2, emit func(a, b, c vec2)) {
	n := len(pts)
	if n < 3 {
		return
	}

	edges, ys := polygonBands(pts)
	type crossing struct{ xm, xt, xb float32 }
	var cr []crossing

	for k := 0; k+1 < len(ys); k++ {
		y0, y1 := ys[k], ys[k+1]
		if !(y1 > y0) {
			continue
		}
		ym := (y0 + y1) * 0.5
		cr = cr[:0]

		for _, e := range edges {
			ay, by := e.a[1], e.c[1]
			if !((ay <= ym && by > ym) || (by <= ym && ay > ym)) {
				continue
			}
			cr = append(cr, crossing{
				xm: edgeX(e, ym),
				xt: edgeX(e, y0),
				xb: edgeX(e, y1),
			})
		}
		if len(cr) < 2 {
			continue
		}
		slices.SortFunc(cr, func(a, b crossing) int { return cmp.Compare(a.xm, b.xm) })

		for p := 0; p+1 < len(cr); p += 2 {
			a, b := cr[p], cr[p+1]
			if b.xm <= a.xm {
				continue
			}
			emit(vec2{a.xt, y0}, vec2{b.xt, y0}, vec2{b.xb, y1})
			emit(vec2{a.xt, y0}, vec2{b.xb, y1}, vec2{a.xb, y1})
		}
	}
}

func edgeX(e polyEdge, y float32) float32 {
	if e.c[1] == e.a[1] {
		return e.a[0]
	}

	return e.a[0] + (y-e.a[1])*(e.c[0]-e.a[0])/(e.c[1]-e.a[1])
}

func segCrossY(e, f polyEdge) (float32, bool) {
	x1, y1, x2, y2 := e.a[0], e.a[1], e.c[0], e.c[1]
	x3, y3, x4, y4 := f.a[0], f.a[1], f.c[0], f.c[1]
	den := (x1-x2)*(y3-y4) - (y1-y2)*(x3-x4)
	if den == 0 {
		return 0, false
	}
	t := ((x1-x3)*(y3-y4) - (y1-y3)*(x3-x4)) / den
	u := ((x1-x3)*(y1-y2) - (y1-y3)*(x1-x2)) / den
	if !(t > 0 && t < 1 && u > 0 && u < 1) {
		return 0, false
	}

	return y1 + t*(y2-y1), true
}

func (r *Raster) streamPolygon(pts [][2]float32, rgba [4]float32) {
	if len(pts) < 3 || !(rgba[3] > 0) {
		return
	}
	minx, maxx := pts[0][0], pts[0][0]

	miny, maxy := pts[0][1], pts[0][1]
	for _, p := range pts[1:] {
		minx, maxx = fminf(minx, p[0]), fmaxf(maxx, p[0])
		miny, maxy = fminf(miny, p[1]), fmaxf(maxy, p[1])
	}
	if _, _, _, _, ok := r.clipBox(minx, miny, maxx, maxy); !ok {
		return
	}
	b := r.takeBatch()
	evenOddTris(pts, func(a, c, d vec2) { b.tri(a, c, d, rgba, rgba, rgba) })
	r.emitBatch(&b)
}

func (r *Raster) streamTriangles(co [][2]float32, col [][4]float32) {
	if r.sink == nil || r.clipEmpty() {
		return
	}
	n := min(len(co), len(col))
	if n < 3 {
		return
	}
	if r.emitClip() {
		r.sink.Triangles(co[:n], col[:n])
	}
}

func (r *Raster) streamPoints(co [][2]float32, col [][4]float32, size float32) {
	if r.sink == nil || len(co) == 0 || len(col) < len(co) ||
		r.clipEmpty() {
		return
	}
	if r.emitClip() {
		r.sink.Points(co, col, size)
	}
}

func gradColor(x, y, w, h float32, tl, tr, br, bl [4]float32, px, py float32) [4]float32 {
	u := clampf((px-x)/w, 0, 1)
	v := clampf((py-y)/h, 0, 1)
	left := lerp4(tl, bl, v)
	right := lerp4(tr, br, v)

	return lerp4(left, right, u)
}

func (r *Raster) streamGradient(x, y, w, h float32, tl, tr, br, bl [4]float32) {
	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok {
		return
	}
	const grid = 8
	b := r.takeBatch()
	at := func(i, j int) vec2 {
		return vec2{x + w*float32(i)/grid, y + h*float32(j)/grid}
	}

	col := func(i, j int) [4]float32 {
		p := at(i, j)

		return gradColor(x, y, w, h, tl, tr, br, bl, p[0], p[1])
	}
	for j := range grid {
		for i := range grid {
			p00, p10 := at(i, j), at(i+1, j)
			p11, p01 := at(i+1, j+1), at(i, j+1)
			c00, c10, c11, c01 := col(i, j), col(i+1, j), col(i+1, j+1), col(i, j+1)
			b.tri(p00, p10, p11, c00, c10, c11)
			b.tri(p00, p11, p01, c00, c11, c01)
		}
	}
	r.emitBatch(&b)
}

func (r *Raster) streamHSVCircle(cx, cy, radius, value float32) {
	if radius <= 0 {
		return
	}
	if _, _, _, _, ok := r.clipBox(cx-radius-1, cy-radius-1, cx+radius+1, cy+radius+1); !ok {
		return
	}
	n := circleSegs(radius, radius)
	inv2pi := float32(0.15915494309189535)
	at := func(px, py float32) [4]float32 {
		dx, dy := px-cx, py-cy
		dist := sqrtf(dx*dx + dy*dy)
		hue := atan2f(dx, -dy)*inv2pi + 0.5
		rgb := hsvToRGBf(hue, fminf(dist/radius, 1), value)

		return [4]float32{rgb[0], rgb[1], rgb[2], 1}
	}
	// Hue stays constant along each radius while saturation varies linearly.
	const rings = 6
	prev := ellipsePath(cx, cy, 0, 0, n)
	b := r.takeBatch()

	for k := 1; k <= rings; k++ {
		f := float32(k) / rings

		path := ellipsePath(cx, cy, radius*f, radius*f, n)
		for i := range n {
			j := (i + 1) % n
			c00, c10 := at(prev[i][0], prev[i][1]), at(prev[j][0], prev[j][1])
			c11, c01 := at(path[j][0], path[j][1]), at(path[i][0], path[i][1])
			b.tri(prev[i], prev[j], path[j], c00, c10, c11)
			b.tri(prev[i], path[j], path[i], c00, c11, c01)
		}
		prev = path
	}
	r.emitBatch(&b)
}

func (r *Raster) streamSphere(cx, cy, radius float32, light [3]float32, rgba [4]float32) {
	if radius <= 0 {
		return
	}
	if _, _, _, _, ok := r.clipBox(cx-radius-1, cy-radius-1, cx+radius+1, cy+radius+1); !ok {
		return
	}
	shade := sphereShader(cx, cy, radius, light, rgba)
	gx0 := int(floorf(cx - radius))
	gy0 := int(floorf(cy - radius))
	gx1 := int(ceilf(cx + radius))
	gy1 := int(ceilf(cy + radius))
	if x0, y0, x1, y1, ok := r.clipBox(float32(gx0), float32(gy0), float32(gx1), float32(gy1)); ok {
		gx0, gy0, gx1, gy1 = x0, y0, x1, y1
	}
	b := r.takeBatch()

	for gy := gy0; gy < gy1; gy++ {
		for gx := gx0; gx < gx1; gx++ {
			x0, y0 := float32(gx), float32(gy)
			c00 := shade(x0, y0)
			c10 := shade(x0+1, y0)
			c11 := shade(x0+1, y0+1)
			c01 := shade(x0, y0+1)
			if c00[3] == 0 && c10[3] == 0 && c11[3] == 0 && c01[3] == 0 {
				continue
			}
			p00, p10 := vec2{x0, y0}, vec2{x0 + 1, y0}
			p11, p01 := vec2{x0 + 1, y0 + 1}, vec2{x0, y0 + 1}
			b.tri(p00, p10, p11, c00, c10, c11)
			b.tri(p00, p11, p01, c00, c11, c01)
		}
	}
	r.emitBatch(&b)
}

func sphereShader(cx, cy, radius float32, light [3]float32, rgba [4]float32) func(float32, float32) [4]float32 {
	L := light
	length := sqrtf(L[0]*L[0] + L[1]*L[1] + L[2]*L[2])
	if length > 0 {
		L[0] /= length
		L[1] /= length
		L[2] /= length
	} else {
		L[2] = 1
	}
	H := [3]float32{L[0], L[1], L[2] + 1}
	hl := sqrtf(H[0]*H[0] + H[1]*H[1] + H[2]*H[2])
	if hl > 0 {
		H[0] /= hl
		H[1] /= hl
		H[2] /= hl
	}
	// a 1px grid of sampled vertices: the shading is nonlinear (^16
	// specular), so rings alias; cells outside the disc are skipped
	return func(px, py float32) [4]float32 {
		nx := (px - cx) / radius
		ny := -(py - cy) / radius
		d2 := nx*nx + ny*ny
		if d2 > 1 {
			return [4]float32{}
		}
		nz := sqrtf(fmaxf(0, 1-d2))
		diff := fmaxf(0, nx*L[0]+ny*L[1]+nz*L[2])
		spec := fmaxf(0, nx*H[0]+ny*H[1]+nz*H[2])
		spec *= spec
		spec *= spec
		spec = spec * spec * spec * spec

		var c [4]float32
		for k := range 3 {
			c[k] = rgba[k]*(0.12+0.88*diff) + 0.6*spec
		}
		c[3] = rgba[3]

		return c
	}
}

// -- shadow emission (approximate rings) ----------------------------------

// streamShadowCells emits one quad per covered pixel to preserve the exact falloff and box mask.
func (r *Raster) streamShadowCells(bbox [4]float32, rgba [4]float32,
	alphaAt func(px, py float32) float32,
) {
	x0, y0, x1, y1, ok := r.clipBox(bbox[0], bbox[1], bbox[0]+bbox[2], bbox[1]+bbox[3])
	if !ok {
		return
	}
	b := r.takeBatch()

	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			a := alphaAt(float32(px)+0.5, float32(py)+0.5)
			if !(a > 0) {
				continue
			}
			c := rgba
			c[3] = rgba[3] * a
			if !(c[3] > 0) {
				continue
			}
			b.quad(vec2{float32(px), float32(py)}, vec2{float32(px + 1), float32(py)},
				vec2{float32(px + 1), float32(py + 1)}, vec2{float32(px), float32(py + 1)}, c)
		}
	}
	r.emitBatch(&b)
}

func sdBoxMask(px, py float32, box [4]float32, boxRadius float32) (float32, bool) {
	bhw, bhh := fmaxf(box[2], 0)*0.5, fmaxf(box[3], 0)*0.5
	bcx, bcy := box[0]+bhw, box[1]+bhh
	brad := clampf(boxRadius, 0, fminf(bhw, bhh))
	db := sdWidgetBox(px, py, bcx, bcy, bhw, bhh, brad, CornerAll)
	if db <= -0.5 { // inside the box: the box covers the shadow
		return 0, false
	}

	return clampf(0.5+db, 0, 1), true
}

func (r *Raster) streamShadow(x, y, w, h, radius, size, alpha float32) {
	if size <= 0 || alpha <= 0 {
		return
	}
	shape := [4]float32{x, y + size*0.25, w, h}
	box := [4]float32{x, y, w, h}
	hw, hh := w*0.5, h*0.5
	rad := clampf(radius, 0, fminf(hw, hh))
	cx, cy := x+hw, y+size*0.25+hh
	reach := size + 1
	bbox := [4]float32{x - reach, shape[1] - reach, w + 2*reach, h + 2*reach}
	r.streamShadowCells(bbox, [4]float32{0, 0, 0, alpha}, func(px, py float32) float32 {
		mask, ok := sdBoxMask(px, py, box, radius)
		if !ok {
			return 0
		}
		d := sdWidgetBox(px, py, cx, cy, hw, hh, rad, CornerAll)
		if d >= size {
			return 0
		}
		t := 1 - clampf(d/size, 0, 1)

		return t * t * (3 - 2*t) * mask
	})
}

func (r *Raster) streamBoxShadow(shape [4]float32, radius, sigma float32, rgba [4]float32,
	box [4]float32, boxRadius float32,
) {
	sigma = fmaxf(sigma, 0)
	if shape[2] <= 0 || shape[3] <= 0 || rgba[3] <= 0 {
		return
	}
	reach := 3*sigma + 1
	bbox := [4]float32{
		shape[0] - reach, shape[1] - reach,
		shape[2] + 2*reach, shape[3] + 2*reach,
	}
	hw, hh := shape[2]*0.5, shape[3]*0.5
	cx, cy := shape[0]+hw, shape[1]+hh
	rad := clampf(radius, 0, fminf(hw, hh))
	r.streamShadowCells(bbox, rgba, func(px, py float32) float32 {
		mask, ok := sdBoxMask(px, py, box, boxRadius)
		if !ok {
			return 0
		}
		if sigma < 0.25 {
			return clampf(0.5-sdWidgetBox(px, py, cx, cy, hw, hh, rad, CornerAll), 0, 1) * mask
		}

		return shadowGauss(px-cx, py-cy, hw, hh, rad, sigma) * mask
	})
}

// -- images, meshes, text ------------------------------------------------

// streamImage emits the image quad with its average color: the sink
// contract carries no texture. A host extension (see ARCHITECTURE.md)
// would carry the pixmap or texture coordinates.
func (r *Raster) streamImage(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
	if img == nil || img.W <= 0 || img.H <= 0 || !(alpha > 0) {
		return
	}
	if _, _, _, _, ok := r.clipBox(x, y, x+w, y+h); !ok {
		return
	}
	if !r.emitClip() {
		return
	}
	if f := sinkFunc(r.sink); f == nil || f.ImageFunc != nil {
		r.sink.Image(x, y, w, h, img, src, alpha, flags)

		return
	}
	if !pixmapStorageOK(img) {
		return // the CPU draws nothing from short storage
	}
	c, ok := fallbackColor(img, src)
	if !ok {
		return
	}
	c[3] = clampf(c[3]*alpha, 0, 1)
	if c[3] <= 0 {
		return
	}
	b := r.takeBatch()
	b.quad(vec2{x, y}, vec2{x + w, y}, vec2{x + w, y + h}, vec2{x, y + h}, c)
	r.emitBatch(&b)
}

func fallbackColor(img *Pixmap, src *[4]float32) ([4]float32, bool) {
	sx, sy, sw, sh := 0, 0, img.W, img.H
	if src != nil {
		sx = min(max(int(src[0]), 0), img.W)
		sy = min(max(int(src[1]), 0), img.H)
		sw = min(max(int(src[2]), 0), img.W-sx)
		sh = min(max(int(src[3]), 0), img.H-sy)
	}
	var c [4]float32
	if img.Format == PixmapARGB {
		if img.PX == nil || sw <= 0 || sh <= 0 {
			return [4]float32{}, false // the CPU draws nothing without pixels
		}
		var sr, sg, sb, sa uint64
		n := 0
		stepX := max(1, sw/16)

		stepY := max(1, sh/16)
		for py := sy; py < sy+sh; py += stepY {
			for px := sx; px < sx+sw; px += stepX {
				v := img.PX[py*img.W+px]
				a := uint64(v >> 24)
				sr += uint64((v>>16)&0xFF) << 8
				sg += uint64((v>>8)&0xFF) << 8
				sb += uint64(v&0xFF) << 8
				sa += a
				n++
			}
		}
		if n == 0 || sa == 0 { // fully transparent: nothing to emit
			return [4]float32{}, false
		}
		c[0] = clampf(float32((sr+sa/2)/sa)/255, 0, 1)
		c[1] = clampf(float32((sg+sa/2)/sa)/255, 0, 1)
		c[2] = clampf(float32((sb+sa/2)/sa)/255, 0, 1)
		c[3] = float32(sa/uint64(n)) / 255
	} else {
		c = [4]float32{0.5, 0.5, 0.5, 1} // NV12 placeholder without an Image sink
	}

	return c, true
}

func (r *Raster) streamMesh(vtx []MeshVertex, idx []uint16, tex, flags int, clip *[4]float32, ox, oy float32) {
	r.streamMeshIdx(vtx, len(idx), func(i int) int { return int(idx[i]) }, tex, flags, clip, ox, oy)
}

func (r *Raster) streamMesh32(vtx []MeshVertex, idx []uint32, tex, flags int, clip *[4]float32, ox, oy float32) {
	r.streamMeshIdx(vtx, len(idx), func(i int) int { return clampIndex(uint64(idx[i])) }, tex, flags, clip, ox, oy)
}

// streamMeshIdx emits a mesh through the sink: the textured path uses the
// Mesh extension (texture id, UVs, flags), untextured meshes keep the plain
// triangle list.
func (r *Raster) streamMeshIdx(vtx []MeshVertex, n int, at func(int) int,
	tex, flags int, clip *[4]float32, ox, oy float32,
) {
	if len(vtx) == 0 || n < 3 || r.sink == nil {
		return
	}
	t := meshTex(tex)
	f := sinkFunc(r.sink)
	textured := t != nil && (f == nil || f.MeshFunc != nil)
	cx0, cy0, cx1, cy1 := r.meshClip(clip, ox, oy)
	if cx0 >= cx1 || cy0 >= cy1 {
		return
	}
	state := r.stream
	if clip != nil {
		if !r.setSinkScissor([4]int{cx0, cy0, cx1 - cx0, cy1 - cy0}) {
			return
		}
	} else if !r.emitClip() {
		return
	}
	if textured {
		ids := meshIndices(len(vtx), n, at)
		if len(ids) >= 3 {
			r.sink.Mesh(vtx, ids, tex, flags, ox, oy)
		}
	} else {
		b := r.takeBatch()

		for i := 0; i+2 < n; i += 3 {
			a, c, d := at(i), at(i+1), at(i+2)
			if a >= len(vtx) || c >= len(vtx) || d >= len(vtx) {
				continue
			}
			va, vc, vd := vtx[a], vtx[c], vtx[d]
			b.tri(vec2{va.X + ox, va.Y + oy}, vec2{vc.X + ox, vc.Y + oy},
				vec2{vd.X + ox, vd.Y + oy}, colUnpack(va.Col), colUnpack(vc.Col), colUnpack(vd.Col))
		}
		// raw: the per-mesh box scissor set above must survive emitClip
		r.emitRawBatch(&b)
	}
	if clip != nil && r.stream == state {
		r.stream.valid = false
		r.emitClip()
	}
}

func (r *Raster) streamText(x, y float32, text string, size float32, rgba [4]float32) {
	if r.sink == nil || !(rgba[3] > 0) || r.clipEmpty() {
		return
	}
	if r.emitClip() {
		r.sink.Text(x, y, text, size, rgba)
	}
}

// -- software sink --------------------------------------------------------

// SoftwareStats counts what a SoftwareBackend consumed.
type SoftwareStats struct {
	Frames, Triangles, Lines, Points, Texts, Scissors, Meshes int
}

// SoftwareBackend consumes the stream into a Raster, so the stream output can
// be compared pixel by pixel with the CPU raster. Triangles are rasterized
// with exact per-pixel area coverage and composited once per sink call
// (shared edges never double-blend); that is the documented equivalent of
// the GPU's analytic shaders. Lines use the raster's 1px line path, points
// its discs. Text draws with the target's current font unless NoText.
// Target must be a raster with no sink of its own.
type SoftwareBackend struct {
	Target *Raster
	NoText bool

	stats SoftwareStats
	sink  *FuncSink
	acc   softAcc
}

// NewSoftwareBackend wraps target in a Sink implementation.
func NewSoftwareBackend(target *Raster) *SoftwareBackend {
	return &SoftwareBackend{Target: target}
}

// Stats returns the consumed primitive counts.
func (s *SoftwareBackend) Stats() SoftwareStats {
	return s.stats
}

// Sink returns the callbacks to install with Raster.AttachSink.
func (s *SoftwareBackend) Sink() Sink {
	if s.sink != nil && s.sink.TrianglesFunc != nil {
		return s.sink
	}
	s.sink = &FuncSink{
		SampleFunc: func(x, y int) (uint32, bool) {
			return s.Target.Sample(x, y)
		},
		ClearRectFunc: s.clearRect,
		BeginFrameFunc: func(w, h int) {
			if s.Target == nil {
				return
			}
			s.Target.BeginFrame(w, h)
			s.Target.SetClip(0, 0, 0, 0)
			s.stats.Frames++
		},
		ScissorFunc: func(x, y, w, h int) {
			if s.Target == nil {
				return
			}
			s.stats.Scissors++
			s.Target.SetClip(x, y, w, h)
		},
		TrianglesFunc:   s.drawTriangles,
		BorrowTriangles: true,
		LinesFunc:       s.drawLines,
		PointsFunc: func(co [][2]float32, colors [][4]float32, size float32) {
			if s.Target == nil || len(colors) < len(co) {
				return
			}
			s.stats.Points += len(co)
			s.Target.Points(co, colors, size)
		},
		FontFunc: func(family string, flags int) {
			if s.Target != nil {
				s.Target.SetFont(family, flags)
			}
		},
		SetAlphaFunc: func(on bool) {
			if s.Target != nil {
				s.Target.SetAlpha(on)
			}
		},
		ImageFunc: func(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
			if s.Target != nil {
				s.Target.imageKeep(x, y, w, h, img, src, alpha, flags, s.Target.alpha != 0)
			}
		},
		TextFunc: func(x, y float32, text string, size float32, rgba [4]float32) {
			s.stats.Texts++
			if s.Target == nil || s.NoText {
				return
			}
			s.Target.DrawText(x, y, text, size, rgba)
		},
		MeshFunc: func(vtx []MeshVertex, idx []uint32, tex int, flags int, ox, oy float32) {
			if s.Target == nil {
				return
			}
			s.stats.Meshes++
			s.Target.Mesh32(vtx, idx, tex, flags, nil, ox, oy)
		},
		EndFrameFunc: func() {
			if s.Target != nil {
				s.Target.EndFrame()
			}
		},
	}

	return s.sink
}

func (s *SoftwareBackend) clearRect(x, y, w, h int, rgba [4]float32) {
	if s.Target == nil || w <= 0 || h <= 0 {
		return
	}
	// Clear replaces pixels without blending.
	c := paintFrom(s.Target.alpha, rgba)
	var px uint32
	if rgba[3] > 0 {
		px = c.rgb
	} // a transparent clear is a true zero, as the CPU's Clear

	x0, x1 := max(x, s.Target.cx0), min(addSat(x, w), s.Target.cx1)
	y0, y1 := max(y, s.Target.cy0), min(addSat(y, h), s.Target.cy1)

	for py := y0; py < y1; py++ {
		row := s.Target.row(py)
		for col := x0; col < x1; col++ {
			row[col] = px
		}
	}
}

func (s *SoftwareBackend) drawLines(co [][2]float32, colors [][4]float32) {
	if s.Target == nil || len(colors) < len(co) {
		return
	}

	s.stats.Lines += len(co) / 2
	for i := 0; i+1 < len(co); i += 2 {
		s.Target.lineKeep(co[i][0]-0.5, co[i][1]-0.5,
			co[i+1][0]-0.5, co[i+1][1]-0.5, 1, colors[i], s.Target.alpha != 0)
	}
}

func (s *SoftwareBackend) drawTriangles(co [][2]float32, colors [][4]float32) {
	if s.Target == nil || len(co) < 3 || len(colors) < len(co) {
		return
	}
	s.stats.Triangles += len(co) / 3
	s.triangles(co, colors)
}

// softAcc is the per-call coverage/color accumulator, sparse by stamp.
type softAcc struct {
	w, h    int
	stamp   []uint32
	cov     []float32
	col     []float32 // 4 per pixel, area*alpha weighted
	touched []int32
	cur     uint32
}

func (s *SoftwareBackend) beginBatch(t *Raster) {
	n := t.w * t.h
	a := &s.acc
	if a.w != t.w || a.h != t.h || cap(a.stamp) < n {
		a.w, a.h = t.w, t.h
		a.stamp = make([]uint32, n)
		a.cov = make([]float32, n)
		a.col = make([]float32, 4*n)
		a.cur = 0
	}
	a.cur++
	if a.cur == 0 {
		clear(a.stamp)
		a.cur = 1
	}
	a.touched = a.touched[:0]
}

func (s *SoftwareBackend) touch(i int) {
	a := &s.acc
	if a.stamp[i] == a.cur {
		return
	}
	a.stamp[i] = a.cur
	a.cov[i] = 0
	a.col[4*i+0], a.col[4*i+1], a.col[4*i+2], a.col[4*i+3] = 0, 0, 0, 0
	a.touched = append(a.touched, int32(i))
}

func (s *SoftwareBackend) triangles(co [][2]float32, colors [][4]float32) {
	t := s.Target
	s.beginBatch(t)

	n := len(co)
	for i := 0; i+2 < n; i += 3 {
		s.triangle(co[i], co[i+1], co[i+2], colors[i], colors[i+1], colors[i+2])
	}
	s.composite()
}

func pixelEdge(a, b vec2, x, y float32) (outside, partial bool) {
	e0 := edgeFn(a[0], a[1], b[0], b[1], x, y)
	e1 := edgeFn(a[0], a[1], b[0], b[1], x+1, y)
	e2 := edgeFn(a[0], a[1], b[0], b[1], x+1, y+1)
	e3 := edgeFn(a[0], a[1], b[0], b[1], x, y+1)

	return e0 < 0 && e1 < 0 && e2 < 0 && e3 < 0, e0 < 0 || e1 < 0 || e2 < 0 || e3 < 0
}

func (s *SoftwareBackend) triangle(a, b, c vec2, ca, cb, cc [4]float32) {
	t := s.Target
	area := edgeFn(a[0], a[1], b[0], b[1], c[0], c[1])
	if area == 0 || area != area {
		return
	}
	if area < 0 {
		b, c = c, b
		cb, cc = cc, cb
		area = -area
	}
	minx := int(floorf(fminf(a[0], fminf(b[0], c[0]))))
	miny := int(floorf(fminf(a[1], fminf(b[1], c[1]))))
	maxx := int(ceilf(fmaxf(a[0], fmaxf(b[0], c[0]))))
	maxy := int(ceilf(fmaxf(a[1], fmaxf(b[1], c[1]))))
	x0, x1 := clampi(minx, t.cx0, t.cx1), clampi(maxx, t.cx0, t.cx1)
	y0, y1 := clampi(miny, t.cy0, t.cy1), clampi(maxy, t.cy0, t.cy1)
	if x0 >= x1 || y0 >= y1 {
		return
	}
	inv := 1 / area

	for py := y0; py < y1; py++ {
		fy := float32(py)

		for px := x0; px < x1; px++ {
			fx := float32(px)
			cov := triangleCoverage(a, b, c, px, py)
			if cov <= 0 {
				continue
			}

			// barycentric color at the pixel center
			cx, cy := fx+0.5, fy+0.5
			w0 := edgeFn(b[0], b[1], c[0], c[1], cx, cy) * inv
			w1 := edgeFn(c[0], c[1], a[0], a[1], cx, cy) * inv
			w2 := 1 - w0 - w1

			var col [4]float32
			for k := range 4 {
				col[k] = ca[k]*w0 + cb[k]*w1 + cc[k]*w2
			}
			i := py*t.w + px
			s.touch(i)
			a2 := &s.acc
			a2.cov[i] += cov
			aw := cov * col[3]
			a2.col[4*i+0] += col[0] * aw
			a2.col[4*i+1] += col[1] * aw
			a2.col[4*i+2] += col[2] * aw
			a2.col[4*i+3] += aw
		}
	}
}

func triangleCoverage(a, b, c vec2, px, py int) float32 {
	fx, fy := float32(px), float32(py)
	outside, crossesBC := pixelEdge(b, c, fx, fy)
	if outside {
		return 0
	}
	outside, crossesCA := pixelEdge(c, a, fx, fy)
	if outside {
		return 0
	}
	outside, crossesAB := pixelEdge(a, b, fx, fy)
	if outside {
		return 0
	}

	if crossesBC || crossesCA || crossesAB {
		return pixelCoverage(px, py, a, b, c)
	}

	return 1
}

func (s *SoftwareBackend) composite() {
	t := s.Target
	a := &s.acc
	keep := t.alpha != 0
	pixels := t.Pixels()

	for _, v := range a.touched {
		i := int(v)
		sumCov := a.cov[i]
		aw := a.col[4*i+3] // sum of area*alpha
		if !(aw > 0) || !(sumCov > 0) {
			continue
		}
		var c [4]float32
		c[0] = a.col[4*i+0] / aw
		c[1] = a.col[4*i+1] / aw
		c[2] = a.col[4*i+2] / aw
		c[3] = aw / sumCov // the weight-averaged straight alpha
		cov := fminf(sumCov, 1)
		putCov(&pixels[i], paintFrom(keepAlpha(keep), c), cov, keep)
	}
}

// pixelCoverage is the exact area of the pixel square inside the triangle.
func pixelCoverage(px, py int, a, b, c vec2) float32 {
	fx, fy := float32(px), float32(py)
	sq := [4]vec2{{fx, fy}, {fx + 1, fy}, {fx + 1, fy + 1}, {fx, fy + 1}}
	var bufs [2][10]vec2
	cur := sq[:]

	which := 0
	for _, e := range [3][2]vec2{{a, b}, {b, c}, {c, a}} {
		out := bufs[which][:0]
		out = clipHalfPlane(cur, out, e[0], e[1])
		if len(out) < 3 {
			return 0
		}
		cur = out
		which ^= 1
	}

	return polyArea(cur)
}

func clipHalfPlane(in, out []vec2, a, b vec2) []vec2 {
	n := len(in)

	j := n - 1
	for i := range n {
		pi, pj := in[i], in[j]
		fi := edgeFn(a[0], a[1], b[0], b[1], pi[0], pi[1])
		fj := edgeFn(a[0], a[1], b[0], b[1], pj[0], pj[1])
		if fi >= 0 {
			if fj < 0 {
				out = append(out, crossPoint(pj, pi, fj, fi))
			}
			out = append(out, pi)
		} else if fj >= 0 {
			out = append(out, crossPoint(pj, pi, fj, fi))
		}
		j = i
	}

	return out
}

func crossPoint(pj, pi vec2, fj, fi float32) vec2 {
	t := fj / (fj - fi)

	return vec2{pj[0] + (pi[0]-pj[0])*t, pj[1] + (pi[1]-pj[1])*t}
}

func polyArea(p []vec2) float32 {
	var s float32

	j := len(p) - 1
	for i := range p {
		s += p[j][0]*p[i][1] - p[i][0]*p[j][1]
		j = i
	}

	return absf(s) * 0.5
}

func polygonBands(pts []vec2) ([]polyEdge, []float32) {
	n := len(pts)

	edges := make([]polyEdge, n)
	for i := range pts {
		edges[i] = polyEdge{pts[i], pts[(i+1)%n]}
	}

	ys := make([]float32, 0, n*2)
	for _, p := range pts {
		ys = append(ys, p[1])
	}

	for i := range n {
		for j := i + 1; j < n; j++ {
			if j == i || (i+1)%n == j || (j+1)%n == i {
				continue
			}
			if y, ok := segCrossY(edges[i], edges[j]); ok {
				ys = append(ys, y)
			}
		}
	}
	slices.Sort(ys)

	return edges, ys
}

func meshIndices(count, n int, at func(int) int) []uint32 {
	ids := make([]uint32, 0, n)
	for i := 0; i+2 < n; i += 3 {
		a, c, d := at(i), at(i+1), at(i+2)
		if a >= count || c >= count || d >= count {
			continue
		}
		ids = append(ids, uint32(a), uint32(c), uint32(d))
	}

	return ids
}
