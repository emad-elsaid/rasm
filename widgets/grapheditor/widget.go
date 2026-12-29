// SPDX-License-Identifier: GPL-3.0-or-later

// Package grapheditor edits animation curves and open cubic Bézier paths.
package grapheditor

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/text"
)

type part int

// GraphEditor edits one curve with an independent time/value viewport.
type GraphEditor struct {
	rasm.Base

	caption        text.Text
	Path           bool
	Snap           Point
	OnChange       func(int, Keyframe)
	keys           []Keyframe
	lo, hi         Point
	selected       int
	target         part
	dragging       bool
	pressX, pressY int
	lastX, lastY   int
	start          Point
}

// Point uses time to the right and value upward, in application units.
type Point struct {
	Time, Value float64
}

// Keyframe stores an anchor and relative incoming and outgoing Bézier handles.
type Keyframe struct {
	Point

	In, Out Point
}

const (
	anchor part = iota
	incoming
	outgoing
)

// Init binds the grapheditor at its final address.
func (w *GraphEditor) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.Meta.SetDecorative()

	w.selected = -1
	w.hi = Point{Time: 1, Value: 1}

	if w.HeightUnits == 0 {
		w.HeightUnits = 10
	}
}

// ChildCount reports the number of inline controls.
func (*GraphEditor) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *GraphEditor) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return nil
}

// Metadata enables pointer capture for edits and panning.
func (*GraphEditor) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "grapheditor", A11yRole: a11y.RoleGroup, Flags: rasm.ClsInteractive | rasm.ClsDrags}
}

// Layout reserves the configured height in theme units.
func (w *GraphEditor) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 16 * rd.LayoutUnit(), w.HeightUnits * rd.LayoutUnit()
}

// SetKeys copies the keys, sorting by time in graph mode, and clears selection.
func (w *GraphEditor) SetKeys(keys []Keyframe) {
	w.keys = slices.Clone(keys)
	if !w.Path {
		slices.SortStableFunc(w.keys, func(a, b Keyframe) int { return cmp.Compare(a.Time, b.Time) })
	}

	w.selected = -1
	w.dragging = false
	w.Invalidate()
}

// Keys returns a detached copy in drawing order.
func (w *GraphEditor) Keys() []Keyframe {
	return slices.Clone(w.keys)
}

// Selected returns the selected key index or -1 for no selection.
func (w *GraphEditor) Selected() int {
	return w.selected
}

// Segment returns the four absolute control points starting at key i, clipping graph handles to the time interval.
func (w *GraphEditor) Segment(i int) [4]Point {
	a, b := w.keys[i], w.keys[i+1]
	c, d := a.add(a.Out), b.add(b.In)

	if !w.Path {
		c.Time = min(b.Time, max(a.Time, c.Time))
		d.Time = min(b.Time, max(a.Time, d.Time))
	}

	return [4]Point{a.Point, c, d, b.Point}
}

// SetView accepts finite, increasing lower-left and upper-right bounds.
func (w *GraphEditor) SetView(lo, hi Point) {
	span := hi.sub(lo)
	if !(span.Time > 0 && span.Value > 0) || math.IsInf(span.Time, 0) || math.IsInf(span.Value, 0) {
		return
	}

	w.lo, w.hi = lo, hi
	w.Invalidate()
}

// View returns the lower-left and upper-right graph coordinates.
func (w *GraphEditor) View() (lo, hi Point) {
	return w.lo, w.hi
}

// Position maps graph coordinates to window pixels after layout.
func (w *GraphEditor) Position(p Point) (px, py float32) {
	return w.project(w.Box(), p)
}

// At maps window pixels to graph coordinates without snapping.
func (w *GraphEditor) At(px, py int) Point {
	x, y, width, height := w.plot(w.Box())
	span := w.hi.sub(w.lo)

	return w.lo.add(
		Point{Time: (float64(px) - x) / width * span.Time, Value: (1 - (float64(py)-y)/height) * span.Value},
	)
}

// Press grabs a key or handle, or starts a background pan.
func (w *GraphEditor) Press(e *input.Event) int {
	w.pressX, w.pressY = e.X, e.Y
	w.lastX, w.lastY = e.X, e.Y
	w.dragging = true
	w.selected, w.target, w.start = w.hit(e.X, e.Y)

	if w.selected >= 0 && w.target == anchor {
		switch {
		case e.Shift() && w.selected > 0:
			w.target = incoming
		case e.Ctrl() && w.selected+1 < len(w.keys):
			w.target = outgoing
		}
	}

	w.Invalidate()

	return 1
}

// Drag translates the view or edits the grabbed point without changing its grab offset.
func (w *GraphEditor) Drag(e *input.Event) int {
	if !w.dragging {
		return 0
	}

	w.lastX, w.lastY = e.X, e.Y

	delta := w.At(e.X, e.Y).sub(w.At(w.pressX, w.pressY))
	i := w.selected

	if i < 0 {
		lo := w.start.sub(delta)
		w.SetView(lo, lo.add(w.hi.sub(w.lo)))

		return 1
	}

	p := w.start.add(delta)

	p.Time = snap(p.Time, w.Snap.Time)
	p.Value = snap(p.Value, w.Snap.Value)

	key := w.keys[i]

	if !w.Path {
		p.Time = w.boundTime(i, p.Time)
	}

	switch w.target {
	case anchor:
		key.Point = p
	case incoming:
		key.In = p.sub(key.Point)
	case outgoing:
		key.Out = p.sub(key.Point)
	}

	if key != w.keys[i] {
		w.keys[i] = key
		w.Invalidate()

		if w.OnChange != nil {
			w.OnChange(i, key)
		}
	}

	return 1
}

// Release ends the gesture and keeps the edited key selected.
func (w *GraphEditor) Release(e *input.Event) int {
	if e.X != w.lastX || e.Y != w.lastY {
		w.Drag(e)
	}

	w.dragging = false

	return 1
}

// Wheel scales both axes around the pointer.
func (w *GraphEditor) Wheel(e *input.Event) int {
	if e.Delta == 0 || w.dragging {
		return 0
	}

	at := w.At(e.X, e.Y)
	factor := math.Pow(0.8, float64(e.Delta))
	zoom := func(p Point) Point {
		d := p.sub(at)

		return at.add(Point{Time: d.Time * factor, Value: d.Value * factor})
	}
	w.SetView(zoom(w.lo), zoom(w.hi))

	return 1
}

// DrawTree paints labeled axes, cubic segments, tangent arms and keyframes.
func (w *GraphEditor) DrawTree(rd *rasm.Renderer) {
	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)
	defer rd.ClipPop()

	rd.Fill(
		float32(rd.Bounds.X),
		float32(rd.Bounds.Y),
		float32(rd.Bounds.W),
		float32(rd.Bounds.H),
		rd.Theme.Curve.Inner,
	)
	w.grid(rd)

	ink := colors.RGBA(rd.Theme.Text)
	accent := colors.RGBA(rd.Theme.Selection)

	accent[3] = 1

	r := float32(rd.Unit()) * 0.21

	for i := 0; i+1 < len(w.keys); i++ {
		s := w.Segment(i)
		w.stroke(rd, s, accent)
		w.handle(rd, s[0], s[1], r)
		w.handle(rd, s[3], s[2], r)
	}

	for i, k := range w.keys {
		x, y := w.project(rd.Bounds, k.Point)
		if i == w.selected {
			rd.R.Circle(x, y, 1.65*r, 0, accent)
		}

		rd.FillF(x-r, y-r, 2*r, 2*r, ink)
	}
}

func (w *GraphEditor) project(b rasm.Bounds, p Point) (px, py float32) {
	x, y, width, height := w.plot(b)
	f := p.sub(w.lo)
	span := w.hi.sub(w.lo)

	return float32(x + width*f.Time/span.Time), float32(y + height*(1-f.Value/span.Value))
}

func (w *GraphEditor) plot(b rasm.Bounds) (x, y, width, height float64) {
	u := rasm.RendererOf(w).Unit()
	dx, dy := min(3*u, b.W/4), min(u, b.H/4)

	return float64(b.X + dx), float64(b.Y + dy), float64(max(1, b.W-dx-dy)), float64(max(1, b.H-2*dy))
}

func (w *GraphEditor) hit(x, y int) (int, part, Point) {
	best := float64(rasm.RendererOf(w).Unit()) * 0.4
	index, target, start := -1, anchor, w.lo
	check := func(i int, kind part, p Point) {
		px, py := w.Position(p)
		dist := math.Hypot(float64(px)-float64(x), float64(py)-float64(y))

		if dist < best {
			best, index, target, start = dist, i, kind, p
		}
	}

	for i, k := range w.keys {
		check(i, anchor, k.Point)
	}

	for i := 0; i+1 < len(w.keys); i++ {
		s := w.Segment(i)
		check(i, outgoing, s[1])
		check(i+1, incoming, s[2])
	}

	return index, target, start
}

func (w *GraphEditor) boundTime(i int, t float64) float64 {
	lo, hi := math.Inf(-1), math.Inf(1)
	if i > 0 {
		lo = w.keys[i-1].Time
	}

	if i+1 < len(w.keys) {
		hi = w.keys[i+1].Time
	}

	switch w.target {
	case incoming:
		hi = w.keys[i].Time
	case outgoing:
		lo = w.keys[i].Time
	case anchor:
		if step := w.Snap.Time; step > 0 {
			if t <= lo {
				t = snapAfter(lo, step)
			}

			if t >= hi {
				t = -snapAfter(-hi, step)
			}

			if t <= lo || t >= hi {
				return w.keys[i].Time
			}

			return t
		}

		lo = math.Nextafter(lo, math.Inf(1))
		hi = math.Nextafter(hi, math.Inf(-1))

		if lo > hi {
			return w.keys[i].Time
		}
	}

	return min(hi, max(lo, t))
}

func snapAfter(bound, step float64) float64 {
	index := math.Round(bound / step)
	if index*step <= bound {
		index++
	}

	return index * step
}

func snap(x, step float64) float64 {
	if step > 0 {
		return math.Round(x/step) * step
	}

	return x
}

func (w *GraphEditor) grid(rd *rasm.Renderer) {
	u := rd.Unit()
	x, y, width, height := w.plot(rd.Bounds)
	line := colors.RGBAAlpha(rd.Theme.Text, 0.15)

	ticks(w.lo.Time, w.hi.Time, int(width)/(4*u), func(t float64, label string) {
		px, _ := w.project(rd.Bounds, Point{Time: t})
		rd.FillF(px, float32(y), 1, float32(height), line)

		box := rasm.Pixels(int(px)-2*u, int(y+height), 4*u, u)
		w.caption.Paint(rd, box, label, rd.Theme.Text, rasm.AlignCenter, 0)
	})
	ticks(w.lo.Value, w.hi.Value, int(height)/(2*u), func(v float64, label string) {
		_, py := w.project(rd.Bounds, Point{Value: v})
		rd.FillF(float32(x), py, float32(width), 1, line)

		box := rasm.Pixels(rd.Bounds.X, int(py)-u/2, int(x)-rd.Bounds.X, u)
		w.caption.Paint(rd, box, label, rd.Theme.Text, rasm.AlignRight, u/4)
	})
}

func (w *GraphEditor) handle(rd *rasm.Renderer, p, q Point, r float32) {
	if p == q {
		return
	}

	x, y := w.project(rd.Bounds, p)
	tx, ty := w.project(rd.Bounds, q)
	rd.R.Line(x, y, tx, ty, rd.Px(), colors.RGBAAlpha(rd.Theme.Text, 0.6))
	rd.R.Circle(tx, ty, r, 0, colors.RGBA(rd.Theme.Text))
	rd.R.Circle(tx, ty, r*0.6, 0, colors.RGBA(rd.Theme.Curve.Inner))
}

func (w *GraphEditor) stroke(rd *rasm.Renderer, s [4]Point, color [4]float32) {
	x, y := w.project(rd.Bounds, s[0])
	ax, ay := x, y
	bx, by := w.project(rd.Bounds, s[1])
	cx, cy := w.project(rd.Bounds, s[2])
	dx, dy := w.project(rd.Bounds, s[3])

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

func (p Point) add(q Point) Point {
	return Point{Time: p.Time + q.Time, Value: p.Value + q.Value}
}

func (p Point) sub(q Point) Point {
	return Point{Time: p.Time - q.Time, Value: p.Value - q.Value}
}
