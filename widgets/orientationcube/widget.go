// SPDX-License-Identifier: GPL-3.0-or-later

// Package orientationcube controls a Y-up camera with a projected navigation cube.
package orientationcube

import (
	"image"
	"math"
	"math/cmplx"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// View locates the viewer in radians, from +Z toward +X and upward toward +Y.
type View struct {
	Yaw, Pitch float64
}

// OrientationCube selects an axis view on click or orbits on drag.
type OrientationCube struct {
	rasm.Base

	OnChange             func(View)
	caption              text.Text
	Orientation, initial View
	Snap                 float64
	start                complex128
	pressed, hot         int
	dragging             bool
}

// Axes returns orthographic unit vectors with real right and imaginary down.
func (v View) Axes() [3]complex128 {
	s, c := math.Sincos(v.Yaw)
	t, u := math.Sincos(v.Pitch)

	return [3]complex128{complex(c, s*t), complex(0, -u), complex(-s, c*t)}
}

// Init binds the orientationcube at its final address.
func (w *OrientationCube) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.Decorate()

	if w.HeightUnits == 0 {
		w.HeightUnits = 7
	}

	w.SetView(w.Orientation)
	rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
		if w.OnChange != nil {
			w.OnChange(w.Orientation)
		}
	}})
}

// ChildCount reports the number of inline controls.
func (*OrientationCube) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *OrientationCube) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return nil
}

// WidgetInfo enables pointer capture while orbiting.
func (*OrientationCube) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "orientationcube",
		A11yRole: a11y.RoleGroup,
		Flags:    rasm.ClsInteractive | rasm.ClsDrags,
		Cursor:   input.CursorHand,
	}
}

// Measure requests a square seven units across by default.
func (w *OrientationCube) Measure(rd *rasm.Renderer) (width, height float32) {
	s := w.HeightUnits * rd.LayoutUnit()

	return s, s
}

// View returns the displayed camera orientation.
func (w *OrientationCube) View() View {
	return w.Orientation
}

// SetView silently synchronizes the cube, clamping pitch at the poles.
func (w *OrientationCube) SetView(v View) {
	v.Yaw = math.Remainder(v.Yaw, 2*math.Pi)
	v.Pitch = min(math.Pi/2, max(-math.Pi/2, v.Pitch))
	w.Orientation = v
	w.Invalidate()
}

// Hit lets pointer events outside the projected silhouette reach the scene.
func (w *OrientationCube) Hit(x, y int) *rasm.Base {
	if w.faceAt(x, y) == 0 {
		return nil
	}

	return &w.Base
}

// PointerMove lights the face beneath the pointer.
func (w *OrientationCube) PointerMove(e *input.Event) int {
	w.hot = w.faceAt(e.X, e.Y)
	w.Invalidate()

	return 1
}

// Leave removes the face highlight.
func (w *OrientationCube) Leave() int {
	w.hot = 0
	w.Invalidate()

	return 1
}

// Press records a candidate face until the pointer starts orbiting.
func (w *OrientationCube) Press(e *input.Event) int {
	w.pressed = w.faceAt(e.X, e.Y)
	if w.pressed == 0 {
		return 0
	}

	w.initial, w.dragging = w.Orientation, false
	w.start = complex(float64(e.X), float64(e.Y))
	w.hot = w.pressed
	w.Invalidate()

	return 1
}

// Drag orbits through half a turn per cube diameter; Shift bypasses snapping.
func (w *OrientationCube) Drag(e *input.Event) int {
	if w.pressed == 0 {
		return 0
	}

	d := complex(float64(e.X), float64(e.Y)) - w.start
	if !w.dragging && cmplx.Abs(d) < 4*float64(rasm.RendererOf(w).Scale()) {
		return 1
	}

	w.dragging, w.hot = true, 0

	step := math.Pi / float64(max(1, min(w.W, w.H)))
	yaw, pitch := -real(d)*step, imag(d)*step

	if w.Snap > 0 && !e.Shift() {
		yaw = math.Round(yaw/w.Snap) * w.Snap
		pitch = math.Round(pitch/w.Snap) * w.Snap
	}

	w.update(View{w.initial.Yaw + yaw, w.initial.Pitch + pitch})

	return 1
}

// Release completes the orbit or aligns a clicked face.
func (w *OrientationCube) Release(e *input.Event) int {
	w.Drag(e)

	f := w.pressed

	w.pressed = 0

	if f != 0 && !w.dragging && f == w.faceAt(e.X, e.Y) {
		views := [...]View{
			{},
			{Yaw: math.Pi / 2},
			{Pitch: math.Pi / 2},
			{},
			{Yaw: -math.Pi / 2},
			{Pitch: -math.Pi / 2},
			{Yaw: math.Pi},
		}
		w.update(views[f])
	}

	w.dragging = false

	return w.PointerMove(e)
}

// Cancel abandons a pending click or restores the pre-orbit camera.
func (w *OrientationCube) Cancel() {
	if w.pressed != 0 {
		w.pressed, w.hot, w.dragging = 0, 0, false
		w.update(w.initial)
	}
}

// Arrange fits the caption to the viewport.
func (w *OrientationCube) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)
}

// DrawTree fills only front-facing faces and labels them by signed model axis.
func (w *OrientationCube) DrawTree(rd *rasm.Renderer) {
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	defer rd.ClipPop()

	colors := [...][4]float32{{.77, .27, .3, 1}, {.19, .56, .3, 1}, {.19, .4, .76, 1}}
	labels := [...]string{"", "+X", "+Y", "+Z", "-X", "-Y", "-Z"}

	w.faces(func(f int, c, u, v complex128) {
		color := colors[(f-1)%3]
		if f == w.hot {
			color = [4]float32{.95, .62, .12, 1}
		}

		var corners [4][2]float32

		for i, p := range [...]complex128{c - u - v, c + u - v, c + u + v, c - u + v} {
			corners[i] = [2]float32{float32(real(p)), float32(imag(p))}
		}

		rd.R.Polygon(corners[:], color)

		for i, a := range corners {
			b := corners[(i+1)%4]
			rd.R.Line(a[0], a[1], b[0], b[1], 1.5*rd.Scale(), [4]float32{.07, .09, .14, 1})
		}

		x, y, r := int(real(c)), int(imag(c)), rd.Unit()
		if math.Abs(imag(u*cmplx.Conj(v))) > float64(r)*.65*max(cmplx.Abs(u), cmplx.Abs(v)) {
			rect := image.Rectangle{Min: image.Pt(x-r, y-r), Max: image.Pt(x+r, y+r)}
			w.caption.Paint(rd, rect, labels[f], [4]uint8{255, 255, 255, 255}, rasm.AlignCenter, rd.Pad())
		}
	})
}

func (w *OrientationCube) update(v View) {
	old := w.Orientation
	w.SetView(v)

	if old != w.Orientation {
		rasm.Emit(w, rasm.EvChange, nil, 0, 0)
	}
}

func (w *OrientationCube) faceAt(x, y int) int {
	var face int

	w.faces(func(f int, c, u, v complex128) {
		p := complex(float64(x), float64(y)) - c
		area := math.Abs(imag(u*cmplx.Conj(v))) + 1e-7

		if math.Abs(imag(p*cmplx.Conj(v))) <= area && math.Abs(imag(p*cmplx.Conj(u))) <= area {
			face = f
		}
	})

	return face
}

func (w *OrientationCube) faces(visit func(int, complex128, complex128, complex128)) {
	c := complex(float64(w.X+w.W/2), float64(w.Y+w.H/2))
	r := complex(.275*float64(min(w.W, w.H)), 0)
	axes := w.Orientation.Axes()

	for i, a := range axes {
		u, v := axes[(i+1)%3], axes[(i+2)%3]
		depth := imag(u * cmplx.Conj(v))

		if math.Abs(depth) < 1e-7 {
			continue
		}

		f := i + 1
		if depth < 0 {
			f += 3

			a = -a
		}

		visit(f, c+r*a, r*u, r*v)
	}
}
