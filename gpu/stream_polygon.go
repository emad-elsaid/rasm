// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"cmp"
	"slices"
)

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
		minx, maxx = min(minx, p[0]), max(maxx, p[0])
		miny, maxy = min(miny, p[1]), max(maxy, p[1])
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
