// SPDX-License-Identifier: GPL-3.0-or-later

package icons

import (
	"encoding/binary"
	"image/color"
	"math"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

//go:generate go run ../cmd/iconbuild

// Icon is a comparable handle to shared artwork; the zero value denotes no icon.
type Icon struct {
	*artwork
}

// IsZero reports whether the handle has no artwork.
func (icon Icon) IsZero() bool {
	return icon.artwork == nil
}

type artwork struct {
	name          string
	kind          int
	width, height float64
	layers        []layer
	ops           []op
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

func (icon Icon) draw(d *rasterx.Dasher, target rasterx.Matrix2D) {
	var path rasterx.Path

	for _, l := range icon.layers {
		path = decodePath(path[:0], []byte(l.data))

		m := target.Mult(l.matrix)

		if l.fill.A != 0 || l.gradient != nil {
			d.Clear()
			d.SetWinding(l.winding)
			path.AddTo(&rasterx.MatrixAdder{M: m, Adder: &d.Filler})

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
	d.SetStroke(s.width, s.limit, rasterx.RoundCap, rasterx.RoundCap, nil, s.join, nil, 0)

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

type outlineScanner struct {
	rasterx.Scanner
	matrix rasterx.Matrix2D
}

func (s outlineScanner) Start(p fixed.Point26_6) {
	s.Scanner.Start(s.matrix.TFixed(p))
}

func (s outlineScanner) Line(p fixed.Point26_6) {
	s.Scanner.Line(s.matrix.TFixed(p))
}
