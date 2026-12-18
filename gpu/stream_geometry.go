// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"math"
)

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
