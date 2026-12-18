// SPDX-License-Identifier: GPL-3.0-or-later

// Package ramp edits gradients with draggable color stops.
package ramp

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/colorplot"
)

// Ramp edits an interpolated gradient with draggable color stops.
type Ramp struct {
	kit.Base

	data rampData
}

// New creates a linear black-to-white gradient.
func New() *Ramp {
	w := &Ramp{data: rampData{n: 2, drag: -1}}
	kit.InitBase(w)
	w.data.pos[1] = 1
	w.data.col[0][3] = 1
	w.data.col[1] = [4]float32{1, 1, 1, 1}

	return w
}

// WidgetInfo enables selection and dragging of color stops.
func (*Ramp) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "ramp", A11yRole: kit.RoleGroup, Flags: kit.ClsInteractive | kit.ClsDrags}
}

const (
	rampMax      = 32
	handleRadius = 0.28
)

const (
	interpLinear   = iota // linear
	interpEase            // ease
	interpBSpline         // B-spline
	interpConstant        // constant
)

type rampData struct {
	pos    [rampMax]float32
	col    [rampMax][4]float32
	n      int
	active int
	interp int
	drag   int
}

// rampSorted orders stop indices by position.
func rampSorted(d *rampData) [rampMax]int {
	var order [rampMax]int
	for i := range d.n {
		order[i] = i
	}

	for i := 1; i < d.n; i++ {
		k := order[i]

		j := i - 1
		for j >= 0 && d.pos[order[j]] > d.pos[k] {
			order[j+1] = order[j]
			j--
		}
		order[j+1] = k
	}

	return order
}

func rampEval(d *rampData, t float32) [4]float32 {
	if d.n == 0 {
		return [4]float32{0, 0, 0, 1}
	}
	order := rampSorted(d)
	if t <= d.pos[order[0]] {
		return d.col[order[0]]
	}

	for i := 0; i+1 < d.n; i++ {
		a, b := order[i], order[i+1]
		if t <= d.pos[b] {
			if d.interp == interpConstant {
				return d.col[a]
			}
			f := (t - d.pos[a]) / max(1e-9, d.pos[b]-d.pos[a])
			if d.interp != interpLinear {
				f = f * f * (3 - 2*f)
			}

			var out [4]float32
			for k := range 4 {
				out[k] = d.col[a][k] + (d.col[b][k]-d.col[a][k])*f
			}

			return out
		}
	}

	return d.col[order[d.n-1]]
}

// RampEvaluate samples the gradient at position t.
func RampEvaluate(n *Ramp, t float32) [4]float32 {
	return rampEval(&n.data, t)
}

// Destroy clears the stops and selection state.
func (n *Ramp) Destroy() {
	n.data = rampData{}
}

func rampChanged(n *Ramp) {
	n.Invalidate()
	kit.Emit(n, kit.EvChange, nil, float64(n.data.active), 0)
}

// The change handler may free the ramp, so emit the event last.
func rampAdd(n *Ramp, pos float32, drag bool) {
	d := &n.data
	full := d.n == rampMax
	if !full {
		c := rampEval(d, pos)
		d.active = d.n
		d.n++
		d.pos[d.active] = pos
		d.col[d.active] = c
	}
	if drag {
		d.drag = d.active
	}
	if !full {
		rampChanged(n)
	}
}

func rampRemove(n *Ramp) {
	d := &n.data
	if d.n <= 1 {
		return
	}
	a := d.active
	copy(d.pos[a:], d.pos[a+1:d.n])
	copy(d.col[a:], d.col[a+1:d.n])
	d.n--
	order := rampSorted(d)
	d.active = order[0]
	rampChanged(n)
}

func bandH(rd *kit.Renderer) int {
	return kit.IRound(1.1 * float32(rd.Unit()))
}

func rampPosAt(n *Ramp, x int) float32 {
	return kit.ClampF(float32(x-n.X)/float32(max(1, n.W-1)), 0, 1)
}

// Press selects the nearest stop or inserts one on Ctrl-click.
func (n *Ramp) Press(e *kit.InputEvent) int {
	d := &n.data
	pos := rampPosAt(n, e.X)
	if kit.EvCtrl(e) || d.n == 0 { // kit.Ctrl+click: add a stop
		rampAdd(n, pos, true)

		return 1
	}

	best := d.active
	for i := range d.n {
		if kit.FAbs(d.pos[i]-pos) < kit.FAbs(d.pos[best]-pos) {
			best = i
		}
	}
	d.active = best
	d.drag = best
	rampChanged(n)

	return 1
}

// Drag moves the active stop, snapping to tenths with Ctrl.
func (n *Ramp) Drag(e *kit.InputEvent) int {
	d := &n.data
	if d.drag < 0 {
		return 0
	}
	pos := rampPosAt(n, e.X)
	if kit.EvCtrl(e) {
		pos = kit.FloorF(pos*10+0.5) / 10
	}
	d.pos[d.drag] = pos
	rampChanged(n)

	return 1
}

// Release ends stop dragging without changing the selection.
func (n *Ramp) Release(e *kit.InputEvent) int {
	n.data.drag = -1

	return 1
}

// Key removes the active stop on Delete or X unless Ctrl is held.
func (n *Ramp) Key(e *kit.InputEvent) int {
	if (kit.KeysymIs(e.Keysym, "Delete") || kit.KeysymIs(e.Keysym, "x")) && !kit.EvCtrl(e) {
		rampRemove(n)

		return 1
	}

	return 0
}

// Measure returns a six-unit width and rounded 1.6-unit height.
func (n *Ramp) Measure(rd *kit.Renderer) (int, int) {
	return 6 * rd.Unit(), kit.IRound(1.6 * float32(rd.Unit()))
}

// Draw paints the interpolated color band and stop handles.
func (n *Ramp) Draw(rd *kit.Renderer) {
	d := &n.data
	bh := bandH(rd)
	rd.Checker(float32(n.X), float32(n.Y), float32(n.W), float32(bh))
	// draw the band in thin vertical slices: exact for every interpolation
	const slice = 2
	for x := 0; x < n.W; x += slice {
		c0 := rampEval(d, (float32(x)+0.5)/float32(n.W))
		c1 := rampEval(d, min(float32(n.W), float32(x)+slice+0.5)/float32(n.W))
		if d.interp == interpConstant {
			c1 = c0
		}
		rd.R.Gradient(float32(n.X+x), float32(n.Y), float32(min(slice, n.W-x)),
			float32(bh), c0, c1, c1, c0)
	}
	colorplot.Outline(rd, kit.R(n.X, n.Y, n.W, bh), rd.Theme.Regular.Outline)
	ts := handleRadius * float32(rd.Unit())
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	defer rd.ClipPop()
	order := rampSorted(d)

	for _, i := range order[:d.n] {
		if i != d.active {
			drawStop(n, rd, i, bh, ts)
		}
	}
	if d.n > 0 {
		drawStop(n, rd, d.active, bh, ts)
	}
}

func drawStop(n *Ramp, rd *kit.Renderer, i, bh int, ts float32) {
	d := &n.data
	sx := float32(n.X + kit.IRound(d.pos[i]*float32(n.W-1)))
	active := i == d.active
	dark := [4]float32{0, 0, 0, 0.6}
	white := [4]float32{1, 1, 1, 1}
	black := [4]float32{0, 0, 0, 0.8}
	rd.FillF(sx-1, float32(n.Y), 3, float32(bh), dark)
	if active {
		rd.FillF(sx, float32(n.Y), 1, float32(bh), white)
	} else {
		rd.FillF(sx, float32(n.Y), 1, float32(bh), black)
	}
	ty := float32(n.Y+bh) + 1
	sx += 0.5
	frame := [4]float32{0.1, 0.1, 0.1, 1}
	if active {
		frame = [4]float32{1, 1, 1, 1}
	}
	rd.R.Polygon([][2]float32{
		{sx - ts, ty + ts*1.6}, {sx + ts, ty + ts*1.6}, {sx, ty},
	}, frame)
	innerCol := [4]float32{d.col[i][0], d.col[i][1], d.col[i][2], 1}
	rd.R.Polygon([][2]float32{
		{sx - ts*0.55, ty + ts*1.35}, {sx + ts*0.55, ty + ts*1.35}, {sx, ty + ts*0.5},
	}, innerCol)
}

// SetInterpolation clamps the interpolation mode to the supported range.
func (n *Ramp) SetInterpolation(mode int) {
	n.Stale()
	n.data.interp = max(interpLinear, min(mode, interpConstant))
	n.Invalidate()
}

// Interpolation returns the current interpolation mode.
func (n *Ramp) Interpolation() int {
	return n.data.interp
}

// SetActive selects a stop by storage index, clamping to the available stops.
func (n *Ramp) SetActive(i int) {
	n.Stale()
	n.data.active = max(0, min(i, n.data.n-1))
	n.Invalidate()
}

// Active returns the active stop index, or zero for an empty ramp.
func (n *Ramp) Active() int {
	return n.data.active
}

// Count returns the number of stops.
func (n *Ramp) Count() int {
	return n.data.n
}

// SetActivePos moves the active stop within [0, 1] if the ramp has stops.
func (n *Ramp) SetActivePos(pos float64) {
	n.Stale()
	d := &n.data
	if d.n == 0 {
		return
	}
	d.pos[d.active] = kit.ClampF(float32(pos), 0, 1)
	n.Invalidate()
}

// AddStopAt inserts and selects a stop with the interpolated color unless full.
func (n *Ramp) AddStopAt(pos float64) {
	n.Stale()
	rampAdd(n, float32(pos), false)
}

// RemoveActive deletes the active stop unless it is the last one.
func (n *Ramp) RemoveActive() {
	n.Stale()
	rampRemove(n)
}

func rampColorSet(n *Ramp, c [4]float32) bool {
	d := &n.data
	if d.n == 0 {
		return false
	}
	d.col[d.active] = c
	n.Invalidate()

	return true
}

// RampCount returns the number of color stops.
func RampCount(n *Ramp) int {
	return n.Count()
}

// RampGet returns a stop's position and color and reports whether the index is valid.
func RampGet(n *Ramp, i int) (float32, [4]float32, bool) {
	d := &n.data
	if i < 0 || i >= d.n {
		return 0, [4]float32{}, false
	}

	return d.pos[i], d.col[i], true
}

// RampSet replaces the gradient stops with the supplied positions and colors.
func RampSet(n *Ramp, pos []float32, rgba [][4]float32, count int) {
	d := &n.data
	count = min(count, len(pos))
	count = min(count, len(rgba))

	d.n = max(0, min(count, rampMax))
	for i := range d.n {
		d.pos[i] = kit.ClampF(pos[i], 0, 1)
		d.col[i] = rgba[i]
	}
	d.active = 0
	n.Invalidate()
}

// RampActive returns the active stop index.
func RampActive(n *Ramp) int {
	return n.Active()
}

// RampSetActiveColor changes the color of the active stop.
func RampSetActiveColor(n *Ramp, rgba [4]float32) {
	rampColorSet(n, rgba)
}

// RampSetActive selects the active stop.
func RampSetActive(ramp *Ramp, i int) {
	if ramp != nil {
		ramp.SetActive(i)
	}
}

// RampSetActivePos moves the active stop.
func RampSetActivePos(ramp *Ramp, pos float64) {
	if ramp != nil {
		ramp.SetActivePos(pos)
	}
}

// RampAddStopAt inserts a stop at pos.
func RampAddStopAt(ramp *Ramp, pos float64) {
	if ramp != nil {
		ramp.AddStopAt(pos)
	}
}

// RampRemoveActive deletes the active stop.
func RampRemoveActive(ramp *Ramp) {
	if ramp != nil {
		ramp.RemoveActive()
	}
}

// RampSetInterpolation selects the interpolation mode.
func RampSetInterpolation(ramp *Ramp, mode int) {
	if ramp != nil {
		ramp.SetInterpolation(mode)
	}
}

// RampInterpolation is the band's interpolation mode.
func RampInterpolation(ramp *Ramp) int {
	if ramp != nil {
		return ramp.Interpolation()
	}

	return 0
}
