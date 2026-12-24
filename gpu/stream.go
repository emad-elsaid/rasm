// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"math"
	"slices"
)

// vec2 is a screen-space position.
type vec2 = [2]float32

// Clipped views share scissor state and idle triangle storage.
type sinkState struct {
	arcs  [2][]vec2
	rect  [4]int
	valid bool
	spare streamBatch
	peak  int
}

func (s *sinkState) corners(segs int) []vec2 {
	n := 4 * (segs + 1)

	if s != nil {
		for _, points := range s.arcs {
			if len(points) == n {
				return points
			}
		}
	}

	points := make([]vec2, n)
	step := float32(math.Pi/2) / float32(segs)

	for c, start := range [...]float32{float32(math.Pi), 1.5 * float32(math.Pi), 0, 0.5 * float32(math.Pi)} {
		for i := range segs + 1 {
			sin, cos := math.Sincos(float64(start + step*float32(i)))

			points[c*(segs+1)+i] = vec2{float32(cos), float32(sin)}
		}
	}

	if s != nil && segs <= 128 {
		s.arcs[1], s.arcs[0] = s.arcs[0], points
	}

	return points
}

func sinkFunc(s Sink) *FuncSink {
	f, _ := s.(*FuncSink)

	return f
}

// streamBatch builds one sink primitive list.
type streamBatch struct {
	co  [][2]float32
	col [][4]float32
}

func (b *streamBatch) reserve(vertices int) {
	b.co = slices.Grow(b.co, vertices)
	b.col = slices.Grow(b.col, vertices)
}

func (b *streamBatch) tri(a, c, d vec2, ca, cc, cd [4]float32) {
	b.co = append(b.co, a, c, d)
	b.col = append(b.col, ca, cc, cd)
}

func (b *streamBatch) quad(a, c, d, e vec2, col [4]float32) {
	b.tri(a, c, d, col, col, col)
	b.tri(a, d, e, col, col, col)
}

func (b *streamBatch) checkerCell(box roundedBox, x, y, right, bottom float32, color [4]float32) {
	// The rounded box is convex, so four interior pixel centers cover the whole cell.
	if box.distance(x+0.5, y+0.5) <= 0 && box.distance(right-0.5, y+0.5) <= 0 &&
		box.distance(x+0.5, bottom-0.5) <= 0 && box.distance(right-0.5, bottom-0.5) <= 0 {
		b.quad(vec2{x, y}, vec2{right, y}, vec2{right, bottom}, vec2{x, bottom}, color)

		return
	}

	for sy := y; sy < bottom; sy++ {
		lo, hi := x, right
		for lo < hi && box.distance(lo+0.5, sy+0.5) > 0 {
			lo++
		}

		for hi > lo && box.distance(hi-0.5, sy+0.5) > 0 {
			hi--
		}

		if lo < hi {
			b.quad(vec2{lo, sy}, vec2{hi, sy}, vec2{hi, sy + 1}, vec2{lo, sy + 1}, color)
		}
	}
}

// fan emits a triangle fan from center to a convex path.
func (b *streamBatch) fan(path []vec2, center vec2, cc [4]float32, cols [][4]float32) {
	n := len(path)
	if n < 3 {
		return
	}

	b.reserve(3 * n)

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

	b.reserve(6 * n)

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

	b.reserve(6 * n)

	for i := range n {
		j := (i + 1) % n
		a, c := path[i], path[j]

		if a[1] < cy && c[1] < cy {
			continue
		}

		b.quad(a, c, vec2{c[0], c[1] + dy}, vec2{a[0], a[1] + dy}, col)
	}
}

func (b *streamBatch) lineCap(ax, ay, hw float32, segs int, rgba [4]float32) {
	for i := range segs {
		a := 2 * float32(math.Pi) * float32(i) / float32(segs)
		n := 2 * float32(math.Pi) * float32(i+1) / float32(segs)
		p := vec2{ax + hw*float32(math.Cos(float64(a))), ay + hw*float32(math.Sin(float64(a)))}
		q := vec2{ax + hw*float32(math.Cos(float64(n))), ay + hw*float32(math.Sin(float64(n)))}
		b.tri(vec2{ax, ay}, p, q, rgba, rgba, rgba)
	}
}

func lerp4(a, b [4]float32, t float32) [4]float32 {
	var c [4]float32

	for k := range 4 {
		c[k] = a[k] + (b[k]-a[k])*t
	}

	return c
}
