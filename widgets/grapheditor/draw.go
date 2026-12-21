// SPDX-License-Identifier: GPL-3.0-or-later

package grapheditor

import (
	"math"
	"strconv"

	"github.com/emad-elsaid/rasm"
)

// Draw paints labeled axes, cubic segments, tangent arms and keyframes.
func (w *GraphEditor) Draw(rd *rasm.Renderer) {
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	defer rd.ClipPop()

	rd.Fill(float32(w.X), float32(w.Y), float32(w.W), float32(w.H), rd.Theme.Curve.Inner)
	w.grid(rd)

	ink := rasm.RGBA(rd.Theme.Text)
	accent := rasm.RGBA(rd.Theme.Selection)

	accent[3] = 1

	r := float32(rd.Unit()) * 0.21

	for i := 0; i+1 < len(w.keys); i++ {
		s := w.Segment(i)
		w.stroke(rd, s, accent)
		w.handle(rd, s[0], s[1], r)
		w.handle(rd, s[3], s[2], r)
	}

	for i, k := range w.keys {
		x, y := w.Position(k.Point)
		if i == w.selected {
			rd.R.Circle(x, y, 1.65*r, 0, accent)
		}

		rd.FillF(x-r, y-r, 2*r, 2*r, ink)
	}
}

func (w *GraphEditor) grid(rd *rasm.Renderer) {
	u := rd.Unit()
	x, y, width, height := w.plot()
	line := rasm.RGBAAlpha(rd.Theme.Text, 0.15)

	ticks(w.lo.Time, w.hi.Time, int(width)/(4*u), func(t float64, label string) {
		px, _ := w.Position(Point{Time: t})
		rd.FillF(px, float32(y), 1, float32(height), line)

		box := rasm.R(int(px)-2*u, int(y+height), 4*u, u)
		rd.TextInPad(box, label, rd.Theme.Text, rasm.AlignCenter, false, 0)
	})
	ticks(w.lo.Value, w.hi.Value, int(height)/(2*u), func(v float64, label string) {
		_, py := w.Position(Point{Value: v})
		rd.FillF(float32(x), py, float32(width), 1, line)

		box := rasm.R(w.X, int(py)-u/2, int(x)-w.X, u)
		rd.TextInPad(box, label, rd.Theme.Text, rasm.AlignRight, false, u/4)
	})
}

func (w *GraphEditor) handle(rd *rasm.Renderer, p, q Point, r float32) {
	if p == q {
		return
	}

	x, y := w.Position(p)
	tx, ty := w.Position(q)
	rd.R.Line(x, y, tx, ty, rd.Px(), rasm.RGBAAlpha(rd.Theme.Text, 0.6))
	rd.R.Circle(tx, ty, r, 0, rasm.RGBA(rd.Theme.Text))
	rd.R.Circle(tx, ty, r*0.6, 0, rasm.RGBA(rd.Theme.Curve.Inner))
}

func (w *GraphEditor) stroke(rd *rasm.Renderer, s [4]Point, color [4]float32) {
	x, y := w.Position(s[0])
	ax, ay := x, y
	bx, by := w.Position(s[1])
	cx, cy := w.Position(s[2])
	dx, dy := w.Position(s[3])

	const steps = 64

	for i := 1; i <= steps; i++ {
		t := float32(i) / steps
		u := 1 - t
		cubic := func(a, b, c, d float32) float32 {
			return u*u*u*a + 3*u*u*t*b + 3*u*t*t*c + t*t*t*d
		}
		nx, ny := cubic(ax, bx, cx, dx), cubic(ay, by, cy, dy)
		rd.R.Line(x, y, nx, ny, 2*rd.Px(), color)

		x, y = nx, ny
	}
}

func ticks(lo, hi float64, count int, draw func(float64, string)) {
	if count < 1 {
		return
	}

	raw := (hi - lo) / float64(count)

	step := math.Pow(10, math.Floor(math.Log10(raw)))
	switch {
	case raw > 5*step:
		step *= 10
	case raw > 2*step:
		step *= 5
	case raw > step:
		step *= 2
	}

	first := math.Ceil(lo / step)
	for i := 0; i <= count; i++ {
		v := (first + float64(i)) * step
		if v <= hi {
			draw(v, strconv.FormatFloat(v, 'g', 6, 64))
		}
	}
}
