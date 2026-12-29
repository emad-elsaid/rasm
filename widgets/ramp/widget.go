// SPDX-License-Identifier: GPL-3.0-or-later

// Package ramp edits gradients with draggable color stops.
package ramp

import (
	"cmp"
	"slices"
	"sort"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/curve"
)

// Ramp edits an interpolated gradient with draggable color stops.
type Ramp struct {
	rasm.Base

	data rampData
}

type rampData struct {
	pos    []float32
	col    []colors.Color
	active int
	interp int
	drag   int
}

const handleRadius = 0.28

const (
	interpLinear   = iota // linear
	interpEase            // ease
	interpBSpline         // B-spline
	interpConstant        // constant
)

// Init binds the ramp at its final address.
func (n *Ramp) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n)

	n.data = rampData{
		pos:  []float32{0, 1},
		col:  []colors.Color{{0, 0, 0, 1}, {1, 1, 1, 1}},
		drag: -1,
	}
}

// Metadata enables selection and dragging of color stops.
func (*Ramp) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "ramp", A11yRole: a11y.RoleGroup, Flags: rasm.ClsInteractive | rasm.ClsDrags}
}

// Evaluate samples the gradient at position t.
func Evaluate(n *Ramp, t float32) colors.Color {
	return rampEval(&n.data, rampSorted(&n.data), t)
}

// Get returns a stop's position and color and reports whether the index is valid.
func Get(n *Ramp, i int) (float32, colors.Color, bool) {
	d := &n.data
	if i < 0 || i >= len(d.pos) {
		return 0, colors.Color{}, false
	}

	return d.pos[i], d.col[i], true
}

// Set replaces the gradient stops with the supplied positions and colors.
func Set(n *Ramp, pos []float32, rgba []colors.Color, count int) {
	d := &n.data

	count = max(0, min(count, len(pos), len(rgba)))
	d.pos = make([]float32, count)
	d.col = slices.Clone(rgba[:count])

	for i := range d.pos {
		d.pos[i] = scalar.Clamp(pos[i], 0, 1)
	}

	d.active = 0
	d.drag = -1

	n.Invalidate()
}

// rampSorted orders stop indices by position.
func rampSorted(d *rampData) []int {
	order := make([]int, len(d.pos))
	for i := range order {
		order[i] = i
	}

	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(d.pos[a], d.pos[b])
	})

	return order
}

func rampEval(d *rampData, order []int, t float32) colors.Color {
	if len(order) == 0 {
		return colors.Color{0, 0, 0, 1}
	}

	i := sort.Search(len(order), func(i int) bool {
		return t <= d.pos[order[i]]
	})
	if i == 0 {
		return d.col[order[0]]
	}

	if i == len(order) || d.interp == interpConstant {
		return d.col[order[i-1]]
	}

	a, b := order[i-1], order[i]
	f := (t - d.pos[a]) / max(1e-9, d.pos[b]-d.pos[a])

	if d.interp != interpLinear {
		f = f * f * (3 - 2*f)
	}

	var out colors.Color

	for k := range 4 {
		out[k] = d.col[a][k] + float32((d.col[b][k]-d.col[a][k])*f)
	}

	return out
}

// Destroy clears the stops and selection state.
func (n *Ramp) Destroy() {
	n.data = rampData{}
}

func rampChanged(n *Ramp) {
	n.Invalidate()
	rasm.Emit(n, rasm.EvChange, nil, float64(n.data.active), 0)
}

// The change handler may free the ramp, so emit the event last.
func rampAdd(n *Ramp, pos float32, drag bool) {
	d := &n.data
	c := Evaluate(n, pos)

	d.active = len(d.pos)
	d.pos = append(d.pos, pos)
	d.col = append(d.col, c)

	if drag {
		d.drag = d.active
	}

	rampChanged(n)
}

func rampRemove(n *Ramp) {
	d := &n.data
	if len(d.pos) <= 1 {
		return
	}

	a := d.active

	d.pos = slices.Delete(d.pos, a, a+1)
	d.col = slices.Delete(d.col, a, a+1)
	d.drag = -1

	d.active = 0
	for i, pos := range d.pos {
		if pos < d.pos[d.active] {
			d.active = i
		}
	}

	rampChanged(n)
}

func bandH(rd *rasm.Renderer) int {
	return scalar.IRound(1.1 * float32(rd.Unit()))
}

func rampPosAt(n *Ramp, x int) float32 {
	return scalar.Clamp(float32(x-n.Box().X)/float32(max(1, n.Box().W-1)), 0, 1)
}

// Press selects the nearest stop or inserts one on Ctrl-click.
func (n *Ramp) Press(e *input.Event) int {
	d := &n.data
	pos := rampPosAt(n, e.X)

	if e.Ctrl() || len(d.pos) == 0 {
		rampAdd(n, pos, true)

		return 1
	}

	best := d.active
	for i := range d.pos {
		if scalar.FAbs(d.pos[i]-pos) < scalar.FAbs(d.pos[best]-pos) {
			best = i
		}
	}

	d.active = best
	d.drag = best

	rampChanged(n)

	return 1
}

// Drag moves the active stop, snapping to tenths with Ctrl.
func (n *Ramp) Drag(e *input.Event) int {
	d := &n.data
	if d.drag < 0 || d.drag >= len(d.pos) {
		return 0
	}

	pos := rampPosAt(n, e.X)
	if e.Ctrl() {
		pos = scalar.FloorF(pos*10+0.5) / 10
	}

	d.pos[d.drag] = pos

	rampChanged(n)

	return 1
}

// Release ends stop dragging without changing the selection.
func (n *Ramp) Release(e *input.Event) int {
	n.data.drag = -1

	return 1
}

// Key removes the active stop on Delete or X unless Ctrl is held.
func (n *Ramp) Key(e *input.Event) int {
	if (input.KeysymIs(e.Keysym, "Delete") || input.KeysymIs(e.Keysym, "x")) && !e.Ctrl() {
		rampRemove(n)

		return 1
	}

	return 0
}

// Layout returns a six-unit width and rounded 1.6-unit height.
func (n *Ramp) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 6 * rd.LayoutUnit(), 1.6 * rd.LayoutUnit()
}

// Draw paints the interpolated color band and stop handles.
func (n *Ramp) Draw(rd *rasm.Renderer) {
	d := &n.data
	bh := bandH(rd)
	rd.Checker(float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(rd.Bounds.W), float32(bh))

	// draw the band in thin vertical slices: exact for every interpolation
	const slice = 2

	order := rampSorted(d)
	for x := 0; x < rd.Bounds.W; x += slice {
		c0 := rampEval(d, order, (float32(x)+0.5)/float32(rd.Bounds.W))
		c1 := rampEval(d, order, min(float32(rd.Bounds.W), float32(x)+slice+0.5)/float32(rd.Bounds.W))

		if d.interp == interpConstant {
			c1 = c0
		}

		rd.R.Gradient(float32(rd.Bounds.X+x), float32(rd.Bounds.Y), float32(min(slice, rd.Bounds.W-x)),
			float32(bh), c0, c1, c1, c0)
	}

	curve.Outline(rd, rasm.Pixels(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, bh), rd.Theme.Regular.Outline)

	ts := handleRadius * float32(rd.Unit())
	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)

	defer rd.ClipPop()

	for _, i := range order {
		if i != d.active {
			drawStop(n, rd, i, bh, ts)
		}
	}

	if len(order) > 0 {
		drawStop(n, rd, d.active, bh, ts)
	}
}

func drawStop(n *Ramp, rd *rasm.Renderer, i, bh int, ts float32) {
	d := &n.data
	sx := float32(rd.Bounds.X + scalar.IRound(d.pos[i]*float32(rd.Bounds.W-1)))
	active := i == d.active
	dark := [4]float32{0, 0, 0, 0.6}
	white := [4]float32{1, 1, 1, 1}
	black := [4]float32{0, 0, 0, 0.8}

	rd.FillF(sx-1, float32(rd.Bounds.Y), 3, float32(bh), dark)

	if active {
		rd.FillF(sx, float32(rd.Bounds.Y), 1, float32(bh), white)
	} else {
		rd.FillF(sx, float32(rd.Bounds.Y), 1, float32(bh), black)
	}

	ty := float32(rd.Bounds.Y+bh) + 1

	sx += 0.5

	frame := [4]float32{0.1, 0.1, 0.1, 1}

	if active {
		frame = [4]float32{1, 1, 1, 1}
	}

	rd.R.Polygon([][2]float32{
		{sx - ts, ty + ts*1.6}, {sx + ts, ty + ts*1.6}, {sx, ty},
	}, frame)

	rd.R.Polygon([][2]float32{
		{sx - ts*0.55, ty + ts*1.35}, {sx + ts*0.55, ty + ts*1.35}, {sx, ty + ts*0.5},
	}, d.col[i].WithAlpha(1))
}

// SetInterpolation clamps the interpolation mode to the supported range.
func (n *Ramp) SetInterpolation(mode int) {
	if n == nil {
		return
	}

	n.Stale()

	n.data.interp = max(interpLinear, min(mode, interpConstant))
	n.Invalidate()
}

// Interpolation returns the current interpolation mode.
func (n *Ramp) Interpolation() int {
	if n == nil {
		return 0
	}

	return n.data.interp
}

// SetActive selects a stop by storage index, clamping to the available stops.
func (n *Ramp) SetActive(i int) {
	if n == nil {
		return
	}

	n.Stale()

	n.data.active = max(0, min(i, n.Count()-1))
	n.Invalidate()
}

// Active returns the active stop index, or zero for an empty ramp.
func (n *Ramp) Active() int {
	return n.data.active
}

// Count returns the number of stops.
func (n *Ramp) Count() int {
	return len(n.data.pos)
}

// SetActivePos moves the active stop within [0, 1] if the ramp has stops.
func (n *Ramp) SetActivePos(pos float64) {
	if n == nil {
		return
	}

	n.Stale()

	d := &n.data
	if len(d.pos) == 0 {
		return
	}

	d.pos[d.active] = scalar.Clamp(float32(pos), 0, 1)

	n.Invalidate()
}

// AddStopAt inserts and selects a stop with the interpolated color.
func (n *Ramp) AddStopAt(pos float64) {
	if n == nil {
		return
	}

	n.Stale()
	rampAdd(n, float32(pos), false)
}

// RemoveActive deletes the active stop unless it is the last one.
func (n *Ramp) RemoveActive() {
	if n == nil {
		return
	}

	n.Stale()
	rampRemove(n)
}

// SetActiveColor changes the color of the active stop.
func (n *Ramp) SetActiveColor(c colors.Color) {
	d := &n.data
	if len(d.pos) == 0 {
		return
	}

	d.col[d.active] = c

	n.Invalidate()
}
