// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/text"
)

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
		TrianglesFunc:        s.drawTriangles,
		BorrowTriangles:      true,
		LinesFunc:            s.drawLines,
		PointsFunc:           s.drawPoints,
		TextFunc:             s.drawText,
		lcdTextFunc:          s.drawLCDText,
		MeshFunc:             s.drawMesh,
		SetTextResourcesFunc: s.setTextResources,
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
		EndFrameFunc: func() error {
			if s.Target != nil {
				return s.Target.EndFrame()
			}

			return nil
		},
	}

	return s.sink
}

// ExecuteCommand replays one command through the standard CPU raster sink.
func (s *SoftwareBackend) ExecuteCommand(c DrawingCommand) error {
	if s == nil {
		return nil
	}

	s.Sink()

	return s.sink.ExecuteCommand(c)
}

func (s *SoftwareBackend) setTextResources(resources *text.Resources) {
	if s.Target != nil {
		s.Target.SetTextResources(resources)
	}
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

func (s *SoftwareBackend) drawPoints(co [][2]float32, colors [][4]float32, size float32) {
	if s.Target == nil || len(colors) < len(co) {
		return
	}

	s.stats.Points += len(co)
	s.Target.Points(co, colors, size)
}

func (s *SoftwareBackend) drawLCDText(x, y float32, run *text.Run, rgba [4]float32) {
	s.stats.Texts++
	if s.Target != nil && !s.NoText {
		s.Target.drawTextRunKeep(x, y, run, rgba, false)
	}
}

func (s *SoftwareBackend) drawText(x, y float32, content string, size float32, rgba [4]float32) {
	s.stats.Texts++
	if s.Target == nil || s.NoText {
		return
	}

	s.Target.DrawText(x, y, content, size, rgba)
}

func (s *SoftwareBackend) drawMesh(vtx []MeshVertex, idx []uint32, tex *Texture, flags int, ox, oy float32) {
	if s.Target == nil {
		return
	}

	s.stats.Meshes++
	s.Target.Mesh32(vtx, idx, tex, flags, nil, ox, oy)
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
	touched []int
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
	a.touched = append(a.touched, i)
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

	minx := int(floorf(min(a[0], b[0], c[0])))
	miny := int(floorf(min(a[1], b[1], c[1])))
	maxx := int(ceilf(max(a[0], b[0], c[0])))
	maxy := int(ceilf(max(a[1], b[1], c[1])))
	x0, x1 := scalar.Clamp(minx, t.cx0, t.cx1), scalar.Clamp(maxx, t.cx0, t.cx1)
	y0, y1 := scalar.Clamp(miny, t.cy0, t.cy1), scalar.Clamp(maxy, t.cy0, t.cy1)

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

			s.accumulate(py*t.w+px, cov, col)
		}
	}
}

func (s *SoftwareBackend) accumulate(i int, cov float32, col [4]float32) {
	s.touch(i)

	a := &s.acc

	a.cov[i] += cov

	aw := cov * col[3]

	a.col[4*i+0] += col[0] * aw
	a.col[4*i+1] += col[1] * aw
	a.col[4*i+2] += col[2] * aw
	a.col[4*i+3] += aw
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

	for _, i := range a.touched {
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

		cov := min(sumCov, 1)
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
