// SPDX-License-Identifier: GPL-3.0-or-later

// Package gizmo provides transparent transform controls for scene overlays.
package gizmo

import (
	"math"
	"math/cmplx"

	"github.com/emad-elsaid/rasm"
)

// Gizmo edits a transform relative to the center of its allocated rectangle.
type Gizmo struct {
	rasm.Base
	value, initial Transform
	axes           [3]complex128
	size           [3]float64
	mode           Mode
	snap           float64
	active, hot    handle
	start, pivot   complex128
	last, angle    float64
}

type handle struct {
	axis int // 1..3, 4 for center, 5 for corners
	side [3]float64
}

// New creates a planar control unless the projection includes a Z axis.
func New(value Transform, o Opt) *Gizmo {
	g := &Gizmo{mode: o.Mode, size: o.Size, snap: o.Snap}
	rasm.InitBase(g)

	g.HeightUnits = 10
	o.Apply(g)
	g.SetAxes(o.Axes)
	g.SetTransform(value)

	for i, length := range g.size {
		if length <= 0 {
			g.size[i] = 80
		}
	}

	if o.OnChange != nil {
		rasm.On(g, rasm.Handlers{Change: func(rasm.Widget) { o.OnChange(g.value) }})
	}

	return g
}

// WidgetInfo requests captured pointer motion outside the handles.
func (*Gizmo) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "gizmo",
		A11yRole: rasm.RoleGroup,
		Flags:    rasm.ClsInteractive | rasm.ClsDrags | rasm.ClsUnclamped,
		Cursor:   rasm.CursorCrosshair,
	}
}

// Measure requests a square ten units across by default.
func (g *Gizmo) Measure(rd *rasm.Renderer) (int, int) {
	s := int(g.HeightUnits * float32(rd.Unit()))

	return s, s
}

// Transform returns the current model including any live drag.
func (g *Gizmo) Transform() Transform {
	return g.value
}

// SetTransform synchronizes the model silently, treating nonpositive scales as one.
func (g *Gizmo) SetTransform(v Transform) {
	for i, s := range v.Scale {
		if s <= 0 {
			v.Scale[i] = 1
		}
	}

	g.value = v
	g.Invalidate()
}

// SetMode switches tools and ends any current gesture at its latest value.
func (g *Gizmo) SetMode(m Mode, snap float64) {
	g.mode, g.snap = m, snap
	g.active, g.hot = handle{}, handle{}
	g.Invalidate()
}

// SetAxes sets projected unit vectors; zero selects X right and Y up.
func (g *Gizmo) SetAxes(axes [3]complex128) {
	if axes == [3]complex128{} {
		axes = [3]complex128{1, -1i}
	}

	g.axes = axes
	g.active, g.hot = handle{}, handle{}
	g.Invalidate()
}

// Hit leaves the scene reachable between handles.
func (g *Gizmo) Hit(x, y int) *rasm.Base {
	if g.pick(point(x, y)).axis == 0 {
		return nil
	}

	return &g.Base
}

// PointerMove highlights the nearest handle.
func (g *Gizmo) PointerMove(e *rasm.InputEvent) int {
	g.hot = g.pick(point(e.X, e.Y))
	g.Invalidate()

	return 1
}

// Leave clears hover feedback.
func (g *Gizmo) Leave() int {
	g.hot = handle{}
	g.Invalidate()

	return 1
}

// Press freezes the starting model and rotation reference.
func (g *Gizmo) Press(e *rasm.InputEvent) int {
	g.start = point(e.X, e.Y)
	g.active = g.pick(g.start)

	if g.active.axis == 0 {
		return 0
	}

	g.initial, g.pivot = g.value, g.center()
	if g.mode == Rotate {
		g.last, g.angle = g.phase(g.start-g.pivot), 0
	}

	g.Invalidate()

	return 1
}

// Drag applies model-space deltas, bypassing snapping while Shift is held.
func (g *Gizmo) Drag(e *rasm.InputEvent) int {
	if g.active.axis == 0 {
		return 0
	}

	p := point(e.X, e.Y)
	d := p - g.start
	v := g.initial
	step := g.snap

	if rasm.EvShift(e) {
		step = 0
	}

	i := g.active.axis - 1

	switch g.mode {
	case Translate:
		g.move(&v, d, step)
	case Rotate:
		if cmplx.Abs(p-g.pivot) < 1 {
			return 1
		}

		a := g.phase(p - g.pivot)

		g.angle += math.Remainder(a-g.last, 2*math.Pi)

		g.last = a

		v.Rotation[i] += snapped(g.angle, step)
	case Scale:
		change := real(d/g.axes[i]) / g.radius()

		v.Scale[i] = max(.001, v.Scale[i]+snapped(change, step))
	case Bounds:
		if i == 3 {
			g.move(&v, d, step)
		} else {
			g.resize(&v, d, step)
		}
	}

	g.update(v)

	return 1
}

// Release applies the final drag position before updating hover.
func (g *Gizmo) Release(e *rasm.InputEvent) int {
	if e.Dragged || e.Dx != 0 || e.Dy != 0 {
		g.Drag(e)
	}

	g.active = handle{}

	return g.PointerMove(e)
}

// Cancel restores the model that was visible at press time.
func (g *Gizmo) Cancel() {
	if g.active.axis != 0 {
		g.active, g.hot = handle{}, handle{}
		g.Invalidate()
		g.update(g.initial)
	}
}

func (g *Gizmo) update(v Transform) {
	if g.value != v {
		g.value = v
		g.Invalidate()
		rasm.Emit(g, rasm.EvChange, nil, 0, 0)
	}
}

func snapped(v, step float64) float64 {
	if step > 0 {
		return math.Round(v/step) * step
	}

	return v
}

func (g *Gizmo) move(v *Transform, d complex128, step float64) {
	if g.active.axis <= 3 {
		i := g.active.axis - 1

		v.Translation[i] += snapped(real(d/g.axes[i]), step)

		return
	}

	// Minimum-length displacement Aᵀ(AAᵀ)⁻¹d stays in the view plane.
	var xx, xy, yy float64

	for _, a := range g.axes {
		xx += real(a) * real(a)
		xy += real(a) * imag(a)
		yy += imag(a) * imag(a)
	}

	det := xx*yy - xy*xy
	if det <= 1e-12*xx*yy {
		return
	}

	x, y := (yy*real(d)-xy*imag(d))/det, (xx*imag(d)-xy*real(d))/det

	for i, a := range g.axes {
		v.Translation[i] += snapped(x*real(a)+y*imag(a), step)
	}
}

func (g *Gizmo) resize(v *Transform, d complex128, step float64) {
	side := g.active.side
	for i, s := range side {
		if s == 0 {
			continue
		}

		length := g.size[i] * v.Scale[i]

		var delta float64

		switch {
		case g.active.axis != 5:
			delta = s * real(d/g.axes[i])
		case g.axes[2] == 0:
			delta = s * component(d, g.axes[i], g.axes[1-i])
		default:
			delta = .5 * real(d/(g.start-g.pivot)) * length
		}

		delta = max(.001*g.size[i]-length, snapped(delta, step))

		v.Scale[i] += delta / g.size[i]
		v.Translation[i] += s * delta / 2
	}
}
