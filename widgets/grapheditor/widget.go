// SPDX-License-Identifier: GPL-3.0-or-later

// Package grapheditor edits animation curves and open cubic Bézier paths.
package grapheditor

import (
	"cmp"
	"math"
	"slices"

	"github.com/emad-elsaid/rasm"
)

type part int

const (
	anchor part = iota
	incoming
	outgoing
)

// GraphEditor edits one curve with an independent time/value viewport.
type GraphEditor struct {
	rasm.Base
	opt            Opt
	keys           []Keyframe
	lo, hi         Point
	selected       int
	target         part
	dragging       bool
	pressX, pressY int
	lastX, lastY   int
	start          Point
}

// New creates an empty editor showing the unit square.
func New(opt Opt) *GraphEditor {
	w := &GraphEditor{opt: opt, selected: -1, hi: Point{Time: 1, Value: 1}}
	rasm.InitBase(w)

	w.HeightUnits = 10

	return w
}

// WidgetInfo enables pointer capture for edits and panning.
func (*GraphEditor) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "grapheditor", A11yRole: rasm.RoleGroup, Flags: rasm.ClsInteractive | rasm.ClsDrags}
}

// Measure reserves the configured height in theme units.
func (w *GraphEditor) Measure(rd *rasm.Renderer) (int, int) {
	return 16 * rd.Unit(), int(w.HeightUnits * float32(rd.Unit()))
}

// SetKeys copies the keys, sorting by time in graph mode, and clears selection.
func (w *GraphEditor) SetKeys(keys []Keyframe) {
	w.keys = slices.Clone(keys)
	if !w.opt.Path {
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

	if !w.opt.Path {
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
func (w *GraphEditor) View() (Point, Point) {
	return w.lo, w.hi
}

// Position maps graph coordinates to window pixels after layout.
func (w *GraphEditor) Position(p Point) (float32, float32) {
	x, y, width, height := w.plot()
	f := p.sub(w.lo)
	span := w.hi.sub(w.lo)

	return float32(x + width*f.Time/span.Time), float32(y + height*(1-f.Value/span.Value))
}

// At maps window pixels to graph coordinates without snapping.
func (w *GraphEditor) At(px, py int) Point {
	x, y, width, height := w.plot()
	span := w.hi.sub(w.lo)

	return w.lo.add(
		Point{Time: (float64(px) - x) / width * span.Time, Value: (1 - (float64(py)-y)/height) * span.Value},
	)
}

// Press grabs a key or handle, or starts a background pan.
func (w *GraphEditor) Press(e *rasm.InputEvent) int {
	w.pressX, w.pressY = e.X, e.Y
	w.lastX, w.lastY = e.X, e.Y
	w.dragging = true
	w.selected, w.target, w.start = w.hit(e.X, e.Y)

	if w.selected >= 0 && w.target == anchor {
		switch {
		case rasm.EvShift(e) && w.selected > 0:
			w.target = incoming
		case rasm.EvCtrl(e) && w.selected+1 < len(w.keys):
			w.target = outgoing
		}
	}

	w.Invalidate()

	return 1
}

// Drag translates the view or edits the grabbed point without changing its grab offset.
func (w *GraphEditor) Drag(e *rasm.InputEvent) int {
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

	p.Time = snap(p.Time, w.opt.Snap.Time)
	p.Value = snap(p.Value, w.opt.Snap.Value)

	key := w.keys[i]

	if !w.opt.Path {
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

		if w.opt.OnChange != nil {
			w.opt.OnChange(i, key)
		}
	}

	return 1
}

// Release ends the gesture and keeps the edited key selected.
func (w *GraphEditor) Release(e *rasm.InputEvent) int {
	if e.X != w.lastX || e.Y != w.lastY {
		w.Drag(e)
	}

	w.dragging = false

	return 1
}

// Wheel scales both axes around the pointer.
func (w *GraphEditor) Wheel(e *rasm.InputEvent) int {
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

func (w *GraphEditor) plot() (float64, float64, float64, float64) {
	u := rasm.RendererOf(w).Unit()
	dx, dy := min(3*u, w.W/4), min(u, w.H/4)

	return float64(w.X + dx), float64(w.Y + dy), float64(max(1, w.W-dx-dy)), float64(max(1, w.H-2*dy))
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
		if step := w.opt.Snap.Time; step > 0 {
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

func (p Point) add(q Point) Point {
	return Point{Time: p.Time + q.Time, Value: p.Value + q.Value}
}

func (p Point) sub(q Point) Point {
	return Point{Time: p.Time - q.Time, Value: p.Value - q.Value}
}
