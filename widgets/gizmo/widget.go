// SPDX-License-Identifier: GPL-3.0-or-later

// Package gizmo provides transparent transform controls for scene overlays.
package gizmo

import (
	"math"
	"math/cmplx"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/input"
)

// Gizmo edits a transform relative to the center of its allocated rectangle.
type Gizmo struct {
	rasm.Base

	OnChange       func(Transform)
	Value, initial Transform
	Axes           [3]complex128
	Size           [3]float64
	Mode           Mode
	Snap           float64
	active, hot    handle
	start, pivot   complex128
	last, angle    float64
}

type handle struct {
	axis int // 1..3, 4 for center, 5 for corners
	side [3]float64
}

// Mode selects the handles shown around the pivot.
type Mode uint8

// Transform stores axis offsets, angles in radians and positive scale factors.
type Transform struct {
	Translation, Rotation, Scale [3]float64
}

// Transform tools use world axes; Bounds resizes around the opposite side.
const (
	Translate Mode = iota
	Rotate
	Scale
	Bounds
)

// Init binds the gizmo at its final address.
func (g *Gizmo) Init() {
	if g.Widget() != nil {
		return
	}

	rasm.InitBase(g)

	if g.HeightUnits == 0 {
		g.HeightUnits = 10
	}

	g.SetAxes(g.Axes)
	g.SetTransform(g.Value)

	for i, length := range g.Size {
		if length <= 0 {
			g.Size[i] = 80
		}
	}

	rasm.On(g, rasm.Handlers{Change: func(rasm.Widget) {
		if g.OnChange != nil {
			g.OnChange(g.Value)
		}
	}})
}

// Metadata requests captured pointer motion outside the handles.
func (*Gizmo) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "gizmo",
		A11yRole: a11y.RoleGroup,
		Flags:    rasm.ClsInteractive | rasm.ClsDrags,
		Cursor:   input.CursorCrosshair,
	}
}

// Layout requests a square ten units across by default.
func (g *Gizmo) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	s := g.HeightUnits * rd.LayoutUnit()

	return s, s
}

// Transform returns the current model including any live drag.
func (g *Gizmo) Transform() Transform {
	return g.Value
}

// SetTransform synchronizes the model silently, treating nonpositive scales as one.
func (g *Gizmo) SetTransform(v Transform) {
	for i, s := range v.Scale {
		if s <= 0 {
			v.Scale[i] = 1
		}
	}

	g.Value = v
	g.Invalidate()
}

// SetMode switches tools and ends any current gesture at its latest value.
func (g *Gizmo) SetMode(m Mode, snap float64) {
	g.Mode, g.Snap = m, snap
	g.active, g.hot = handle{}, handle{}
	g.Invalidate()
}

// SetAxes sets projected unit vectors; zero selects X right and Y up.
func (g *Gizmo) SetAxes(axes [3]complex128) {
	if axes == [3]complex128{} {
		axes = [3]complex128{1, -1i}
	}

	g.Axes = axes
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
func (g *Gizmo) PointerMove(e *input.Event) int {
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
func (g *Gizmo) Press(e *input.Event) int {
	g.start = point(e.X, e.Y)
	g.active = g.pick(g.start)

	if g.active.axis == 0 {
		return 0
	}

	g.initial, g.pivot = g.Value, g.center(g.Box())
	if g.Mode == Rotate {
		g.last, g.angle = g.phase(g.start-g.pivot), 0
	}

	g.Invalidate()

	return 1
}

// Drag applies model-space deltas, bypassing snapping while Shift is held.
func (g *Gizmo) Drag(e *input.Event) int {
	if g.active.axis == 0 {
		return 0
	}

	p := point(e.X, e.Y)
	d := p - g.start
	v := g.initial
	step := g.Snap

	if e.Shift() {
		step = 0
	}

	i := g.active.axis - 1

	switch g.Mode {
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
		change := real(d/g.Axes[i]) / g.radius()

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
func (g *Gizmo) Release(e *input.Event) int {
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

// Draw paints handles with a dark keyline for contrast on light scenes.
func (g *Gizmo) Draw(rd *rasm.Renderer) {
	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)
	defer rd.ClipPop()

	scale := rd.Scale()
	ink := [4]float32{.06, .07, .1, .86}
	colors := [...][4]float32{
		{.67, .78, .9, .85},
		{1, .32, .33, 1},
		{.42, .87, .32, 1},
		{.26, .61, 1, 1},
		{1, 1, 1, 1},
		{.84, .91, 1, 1},
	}
	hot := g.hot

	if g.active.axis != 0 {
		hot = g.active
	}

	g.geometry(rd.Bounds, func(h handle, a, b complex128) {
		color := colors[h.axis]
		if h.axis != 0 && h == hot {
			color = [4]float32{1, .78, .15, 1}
		}

		x, y := float32(real(b)), float32(imag(b))
		if a != b {
			rd.R.Line(float32(real(a)), float32(imag(a)), x, y, 4*scale, ink)
			rd.R.Line(float32(real(a)), float32(imag(a)), x, y, 2*scale, color)
		}

		switch {
		case h.axis == 0 || g.Mode == Rotate:
			return
		case h.axis == 4:
			rd.R.Circle(x, y, 7*scale, 0, ink)
			rd.R.Circle(x, y, 5*scale, 0, color)
		case g.Mode == Translate:
			u := (b - a) / complex(cmplx.Abs(b-a), 0) * complex(float64(scale), 0)
			left, right := b+(-12+5i)*u, b+(-12-5i)*u
			rd.R.Polygon(
				[][2]float32{
					{x, y},
					{float32(real(left)), float32(imag(left))},
					{float32(real(right)), float32(imag(right))},
				},
				color,
			)
		default:
			rd.FillF(x-5*scale, y-5*scale, 10*scale, 10*scale, ink)
			rd.FillF(x-4*scale, y-4*scale, 8*scale, 8*scale, color)
		}
	})
}

func (g *Gizmo) update(v Transform) {
	if g.Value != v {
		g.Value = v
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

		v.Translation[i] += snapped(real(d/g.Axes[i]), step)

		return
	}

	// Minimum-length displacement Aᵀ(AAᵀ)⁻¹d stays in the view plane.
	var xx, xy, yy float64

	for _, a := range g.Axes {
		xx += real(a) * real(a)
		xy += real(a) * imag(a)
		yy += imag(a) * imag(a)
	}

	det := xx*yy - xy*xy
	if det <= 1e-12*xx*yy {
		return
	}

	x, y := (yy*real(d)-xy*imag(d))/det, (xx*imag(d)-xy*real(d))/det

	for i, a := range g.Axes {
		v.Translation[i] += snapped(x*real(a)+y*imag(a), step)
	}
}

func (g *Gizmo) resize(v *Transform, d complex128, step float64) {
	side := g.active.side
	for i, s := range side {
		if s == 0 {
			continue
		}

		length := g.Size[i] * v.Scale[i]

		var delta float64

		switch {
		case g.active.axis != 5:
			delta = s * real(d/g.Axes[i])
		case g.Axes[2] == 0:
			delta = s * component(d, g.Axes[i], g.Axes[1-i])
		default:
			delta = .5 * real(d/(g.start-g.pivot)) * length
		}

		delta = max(.001*g.Size[i]-length, snapped(delta, step))

		v.Scale[i] += delta / g.Size[i]
		v.Translation[i] += s * delta / 2
	}
}

func point(x, y int) complex128 {
	return complex(float64(x), float64(y))
}

func component(p, u, v complex128) float64 {
	return imag(p*cmplx.Conj(v)) / imag(u*cmplx.Conj(v))
}

func (g *Gizmo) phase(p complex128) float64 {
	i := g.active.axis - 1
	u, v := g.Axes[(i+1)%3], g.Axes[(i+2)%3]

	return math.Atan2(component(p, v, u), component(p, u, v))
}

func (g *Gizmo) center(b rasm.Bounds) complex128 {
	p := point(b.X+b.W/2, b.Y+b.H/2)

	for i, a := range g.Axes {
		p += a * complex(g.Value.Translation[i], 0)
	}

	return p
}

func (g *Gizmo) radius() float64 {
	pixels := min(76*float64(rasm.RendererOf(g).Scale()), float64(min(g.Box().W, g.Box().H))*.38)
	longest := max(cmplx.Abs(g.Axes[0]), cmplx.Abs(g.Axes[1]), cmplx.Abs(g.Axes[2]))

	return max(1, pixels) / longest
}

func (g *Gizmo) pick(p complex128) handle {
	var best handle

	distance := 7 * float64(rasm.RendererOf(g).Scale())

	if (g.Mode == Translate || g.Mode == Bounds) && cmplx.Abs(p-g.center(g.Box())) <= distance {
		return handle{axis: 4}
	}

	g.geometry(g.Box(), func(h handle, a, b complex128) {
		if h.axis == 0 {
			return
		}

		if a != b {
			t := min(1, max(0, real((p-a)/(b-a))))

			a += complex(t, 0) * (b - a)
		}

		if d := cmplx.Abs(p - a); d <= distance {
			best, distance = h, d
		}
	})

	return best
}

func (g *Gizmo) geometry(bounds rasm.Bounds, visit func(handle, complex128, complex128)) {
	c, r := g.center(bounds), g.radius()
	if g.Mode == Bounds {
		g.box(c, visit)
		visit(handle{axis: 4}, c, c)

		return
	}

	for i, a := range g.Axes {
		h := handle{axis: i + 1}
		if g.Mode == Rotate {
			u, v := g.Axes[(i+1)%3], g.Axes[(i+2)%3]
			if math.Abs(imag(u*cmplx.Conj(v)))*r*r < 1 {
				continue
			}

			previous := c + complex(r, 0)*u

			for j := 1; j <= 96; j++ {
				sn, cs := math.Sincos(float64(j) * math.Pi / 48)
				p := c + complex(r*cs, 0)*u + complex(r*sn, 0)*v
				visit(h, previous, p)

				previous = p
			}

			sn, cs := math.Sincos(g.Value.Rotation[i])
			mark := complex(r*cs, 0)*u + complex(r*sn, 0)*v
			visit(h, c+.91*mark, c+1.06*mark)
		} else if cmplx.Abs(a)*r > 12 {
			length := r
			if g.Mode == Scale {
				length *= min(1.18, max(.22, g.Value.Scale[i]))
			}

			visit(h, c, c+a*complex(length, 0))
		}
	}

	if g.Mode == Translate {
		visit(handle{axis: 4}, c, c)
	}
}

func (g *Gizmo) box(c complex128, visit func(handle, complex128, complex128)) {
	n := 3
	if g.Axes[2] == 0 {
		n = 2
	}

	var half [3]complex128

	for i := range n {
		half[i] = g.Axes[i] * complex(g.Size[i]*g.Value.Scale[i]/2, 0)
	}

	for mask := range 1 << n {
		p := c
		h := handle{axis: 5}

		for i := range n {
			h.side[i] = float64(2*((mask>>i)&1) - 1)

			p += complex(h.side[i], 0) * half[i]
		}

		for i := range n {
			if h.side[i] < 0 {
				visit(handle{}, p, p+2*half[i])
			}
		}

		if cmplx.Abs(p-c) > 8 && (n == 3 || math.Abs(imag(half[0]*cmplx.Conj(half[1]))) > 1e-6) {
			visit(h, p, p)
		}
	}

	for i := range n {
		if cmplx.Abs(half[i]) < 8 {
			continue
		}

		for _, s := range []float64{-1, 1} {
			h := handle{axis: i + 1}

			h.side[i] = s

			p := c + complex(s, 0)*half[i]
			visit(h, p, p)
		}
	}
}
