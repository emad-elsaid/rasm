// SPDX-License-Identifier: GPL-3.0-or-later

package icons

import (
	"encoding/binary"
	"image/color"
	"math"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

//go:generate go run ../cmd/iconbuild

// Icon is a comparable handle to shared artwork; the zero value denotes no icon.
type Icon struct {
	name string
	svg  interface {
		kind() int8
		artwork() artwork
	}
}

type artwork struct {
	width, height float64
	draw          func(*rasterx.Dasher, rasterx.Matrix2D)
}

type layer struct {
	data     string
	matrix   rasterx.Matrix2D
	fill     color.NRGBA
	winding  bool
	stroke   *stroke
	gradient func() any
}

type stroke struct {
	ink          color.NRGBA
	width, limit fixed.Int26_6
	join         rasterx.JoinMode
}

type iconFill struct {
	*rasterx.Filler

	matrix       rasterx.Matrix2D
	start, point fixed.Point26_6
}

type outlineScanner struct {
	rasterx.Scanner

	matrix rasterx.Matrix2D
}

// IsZero reports whether the handle has no artwork.
func (icon Icon) IsZero() bool {
	return icon.name == ""
}

// Name returns the original Blender name, or an empty string for the zero value.
func (icon Icon) Name() string {
	return icon.name
}

// IsSVG reports whether the icon has precompiled SVG artwork.
func (icon Icon) IsSVG() bool {
	return icon.svg != nil
}

// Tint returns the theme color for an icon with a preset tint.
func (icon Icon) Tint() *[4]float32 {
	if icon.svg == nil {
		return nil
	}

	kind := icon.svg.kind()
	if kind <= 0 {
		return nil
	}

	c := svgTint(kind)

	return &c
}

// SVGBitmapWithBorder adds a one-pixel black outline behind tinted artwork.
func (icon Icon) SVGBitmapWithBorder(size int, c [4]float32, border uint8) *gpu.Pixmap {
	return (*Cache)(nil).Bitmap(icon, size, c, border)
}

// DrawVector draws primitive artwork in a square at (x, y) and ignores SVGs.
func (icon Icon) DrawVector(r *gpu.Raster, x, y, size float32, c [4]float32) {
	if icon.IsSVG() || icon.IsZero() {
		return
	}

	drawVector(icon, r, x, y, size, c)
}

func drawOps(ops []op, r *gpu.Raster, x, y, size float32, c [4]float32) {
	lw := max(1, size*0.085)
	px := func(v float32) float32 { return x + v*size }
	py := func(v float32) float32 { return y + v*size }

	for _, op := range ops {
		a := op.args
		switch op.kind {
		case line:
			r.Line(px(a[0]), py(a[1]), px(a[2]), py(a[3]), lw*a[4], c)
		case triangle:
			r.Polygon([][2]float32{{px(a[0]), py(a[1])}, {px(a[2]), py(a[3])}, {px(a[4]), py(a[5])}}, c)
		case ring:
			r.Ellipse(px(a[0]), py(a[1]), a[2]*size, a[3]*size, lw*a[4], c)
		case frame:
			r.Widget(px(a[0]), py(a[1]), a[2]*size, a[3]*size, a[4]*size, gpu.CornerAll, nil, nil, &c, lw*a[5], nil)
		}
	}
}

func drawLayers(d *rasterx.Dasher, target rasterx.Matrix2D, layers []layer) {
	var path rasterx.Path

	for _, l := range layers {
		path = decodePath(path[:0], []byte(l.data))

		m := target.Mult(l.matrix)

		if l.fill.A != 0 || l.gradient != nil {
			d.Clear()
			d.SetWinding(l.winding)
			path.AddTo(&iconFill{Filler: &d.Filler, matrix: m})

			if l.gradient != nil {
				d.SetColor(l.gradient())
			} else {
				d.SetColor(l.fill)
			}

			d.Draw()
			d.SetWinding(true)
		}

		if l.stroke != nil {
			l.stroke.draw(d, path, m)
		}
	}
}

func decodePath(path rasterx.Path, data []byte) rasterx.Path {
	var last [2]fixed.Int26_6

	for len(data) != 0 {
		cmd := data[0]

		path = append(path, fixed.Int26_6(cmd))
		data = data[1:]

		// Move, line, quadratic, cubic and close store alternating x/y deltas.
		for i := range [...]int{2, 2, 4, 6, 0}[cmd] {
			delta, n := binary.Varint(data)
			if n <= 0 || delta < math.MinInt32 || delta > math.MaxInt32 {
				panic("icons: invalid generated path")
			}

			data = data[n:]

			last[i%2] += fixed.Int26_6(delta)

			path = append(path, last[i%2])
		}
	}

	return path
}

func (s *stroke) draw(d *rasterx.Dasher, path rasterx.Path, m rasterx.Matrix2D) {
	d.Clear()
	d.SetStroke(s.width, s.limit, roundCap, roundCap, nil, s.join, nil, 0)

	x, y := m.A*m.A+m.B*m.B, m.C*m.C+m.D*m.D
	eps := 1e-9 * max(x, y)

	if math.Abs(x-y) > eps || math.Abs(m.A*m.C+m.B*m.D) > eps {
		// Nonuniform scales transform the outline, not the centerline.
		scanner := d.Scanner

		d.Scanner = outlineScanner{scanner, m}
		path.AddTo(d)

		d.Scanner = scanner
	} else {
		path.AddTo(&rasterx.MatrixAdder{M: m, Adder: d})
	}

	d.SetColor(s.ink)
	d.Draw()
}

// Round each angular step before adding it to the start angle.
func roundCap(p rasterx.Adder, center, normal fixed.Point26_6) {
	p.Start(center.Add(normal))

	start := math.Atan2(float64(normal.Y), float64(normal.X))
	end := math.Atan2(float64(-normal.Y), float64(-normal.X))

	if end < start {
		end += 2 * math.Pi
	}

	steps := int((end-start)/(math.Pi/8)) + 1
	step := (end - start) / float64(steps)
	r := float64(rasterx.Length(normal))
	t := math.Tan(step / 2)
	scale := fixed.Int26_6(math.Sin(step) * (math.Sqrt(4+3*t*t) - 1) * (64.0 / 3))

	var last, tangent fixed.Point26_6

	for i := 0; i <= steps; i++ {
		angle := start + float64(step*float64(i))
		s, c := math.Sincos(angle)
		v := fixed.Point26_6{X: fixed.Int26_6(r * c), Y: fixed.Int26_6(r * s)}
		next := center.Add(v)
		d := fixed.Point26_6{X: -v.Y, Y: v.X}.Mul(scale)

		if i == 0 {
			p.Line(next)
		} else {
			p.CubeBezier(last.Add(tangent), next.Sub(d), next)
		}

		last, tangent = next, d
	}

	p.Line(center.Sub(normal))
}

func (f *iconFill) Start(p fixed.Point26_6) {
	f.start = f.transform(p)
	f.point = f.start
	f.Filler.Start(f.start)
}

func (f *iconFill) Stop(closed bool) {
	f.point = f.start
	f.Filler.Stop(closed)
}

func (f *iconFill) Line(p fixed.Point26_6) {
	f.point = f.transform(p)
	f.Filler.Line(f.point)
}

func (f *iconFill) QuadBezier(b, c fixed.Point26_6) {
	f.point = f.transform(c)
	f.Filler.QuadBezier(f.transform(b), f.point)
}

// Match rasterx's cubic sampling, rounding each product before summing on FMA CPUs.
func (f *iconFill) CubeBezier(b, c, d fixed.Point26_6) {
	a := f.point

	b, c, d = f.transform(b), f.transform(c), f.transform(d)
	f.point = d

	repeated := b == c && (a == b || c == d)
	if repeated || (a == b && c == d) {
		f.Filler.Line(d)

		return
	}

	deviation := func(p fixed.Point26_6) float32 {
		x := float32(a.X) - 2*float32(p.X) + float32(d.X)
		y := float32(a.Y) - 2*float32(p.Y) + float32(d.Y)

		return float32(x*x) + float32(y*y)
	}
	steps := 1 + int(math.Sqrt(math.Sqrt(3*float64(max(deviation(b), deviation(c))))))
	t, step := float32(0), 1/float32(steps)

	for i := 1; i < steps; i++ {
		t += step

		u := 1 - t
		wa, wb, wc, wd := u*u*u, u*u*t*3, u*(t*t)*3, t*t*t
		coord := func(a, b, c, d fixed.Int26_6) fixed.Int26_6 {
			return fixed.Int26_6(float32(float32(a)*wa) + float32(float32(b)*wb) +
				float32(float32(c)*wc) + float32(float32(d)*wd))
		}

		f.Filler.Line(fixed.Point26_6{X: coord(a.X, b.X, c.X, d.X), Y: coord(a.Y, b.Y, c.Y, d.Y)})
	}

	f.Filler.Line(d)
}

func (f *iconFill) transform(p fixed.Point26_6) fixed.Point26_6 {
	m := f.matrix
	x, y := float64(p.X), float64(p.Y)

	return fixed.Point26_6{
		X: fixed.Int26_6(float64(x*m.A) + float64(y*m.C) + m.E*64),
		Y: fixed.Int26_6(float64(x*m.B) + float64(y*m.D) + m.F*64),
	}
}

func (s outlineScanner) Start(p fixed.Point26_6) {
	s.Scanner.Start(s.matrix.TFixed(p))
}

func (s outlineScanner) Line(p fixed.Point26_6) {
	s.Scanner.Line(s.matrix.TFixed(p))
}
