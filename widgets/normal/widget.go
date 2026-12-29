// SPDX-License-Identifier: GPL-3.0-or-later

// Package normal selects a direction on a shaded sphere.
package normal

import (
	"cmp"
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Normal stores a signed direction and maps pointer input to the front hemisphere.
type Normal struct {
	rasm.Base
	rasm.ChangeHook

	Label     string
	Direction [3]float64
	OnChange  func([3]float64)

	start             [3]float64
	alpha, startAlpha float32
	dragging          bool
}

// Init binds the normal at its final address.
func (n *Normal) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n)

	n.SetColor(directionColor(n.Direction))
	rasm.On(n, rasm.Handlers{Change: func(rasm.Widget) {
		if n.OnChange != nil {
			n.OnChange(n.Direction)
		}
	}})
}

// ColorValue encodes the signed direction in the RGB channels for undo.
func (n *Normal) ColorValue() colors.Color {
	return colorSnapshot(n.Direction, n.alpha)
}

// SetColor stores finite signed components without normalization or notification.
func (n *Normal) SetColor(c colors.Color) {
	n.store(c, false)
}

// SetValueColor restores signed components and notifies listeners on change.
func (n *Normal) SetValueColor(c colors.Color) {
	n.store(c, true)
}

// WidgetInfo requests a crosshair and unclamped dragging for the normal disk.
func (*Normal) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "normal",
		A11yRole: a11y.RoleGroup,
		Flags:    rasm.ClsInteractive | rasm.ClsDrags,
		Cursor:   input.CursorCrosshair,
	}
}

// Press sets the vector from the pointer, clamping to the rim.
func (n *Normal) Press(e *input.Event) int {
	n.start, n.startAlpha = n.Direction, n.alpha
	n.dragging = true

	if n.Drag(e) == 0 {
		n.dragging = false

		return 0
	}

	return 1
}

// Drag updates the vector when the pointer selects a new direction.
func (n *Normal) Drag(e *input.Event) int {
	cx, cy, r := normalGeom(n)
	if !n.dragging || r <= 0 {
		return 0
	}

	nx := (float32(e.X) - cx) / r
	ny := -(float32(e.Y) - cy) / r
	d := float32(math.Hypot(float64(nx), float64(ny)))

	if d > 1 {
		nx /= d
		ny /= d
	}

	n.SetValueColor(colors.Color{nx, ny, float32(math.Sqrt(float64(max(0, 1-nx*nx-ny*ny)))), 1})

	return 1
}

// Release commits one history entry for the entire gesture.
func (n *Normal) Release(e *input.Event) int {
	if !n.dragging {
		return 0
	}

	n.Drag(e)

	end, alpha := n.Direction, n.alpha
	if n.restoreStart() {
		// RecordUndo reads the pre-edit value synchronously through ColorValue.
		rasm.RecordUndo(n, rasm.UndoColor)

		n.Direction, n.alpha = end, alpha
	}

	n.dragging = false

	return 1
}

// Cancel restores the original direction without consuming redo history.
func (n *Normal) Cancel() {
	if n.restoreStart() {
		rasm.Changed(n)
	}

	n.dragging = false
}

// ForgetDrag ends tracking when the widget loses its grab on detach.
func (n *Normal) ForgetDrag(subtree *rasm.Base) {
	if n.IsWithin(subtree) {
		n.dragging = false
	}
}

// LayoutWidget requests a square that defaults to four layout units.
func (n *Normal) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(n)

		return 0, 0
	}

	s := float32(n.Size()) * rd.LayoutUnit()

	return s, s
}

func normalGeom(n *Normal) (cx, cy, r float32) {
	r = float32(min(n.W, n.H))*0.5 - 2
	cx = float32(n.X) + float32(n.W)*0.5
	cy = float32(n.Y) + float32(n.H)*0.5

	return cx, cy, r
}

// Draw shades a sphere using the current normal.
func (n *Normal) Draw(rd *rasm.Renderer) {
	cx, cy, r := normalGeom(n)
	rim := [4]float32{0.1, 0.1, 0.1, 1}
	rd.R.Circle(cx, cy, r+1.5, 0, rim)

	base := [4]float32{0.75, 0.75, 0.75, 1}
	dis := [4]float32{0.4, 0.4, 0.4, 1}
	c := n.ColorValue()
	light := [3]float32(c[:3])
	shade := base

	if !n.Enabled() {
		shade = dis
	}

	rd.R.Sphere(cx, cy, r, light, shade)

	hover := rd.Tween("rim", float32(scalar.Btoi(n.Hovered())), rd.Theme.Motion.Hover)
	if hover > 0 {
		c := colors.RGBAAlpha(rd.Theme.Text, 0.4*hover)
		rd.R.Ellipse(cx, cy, r+1.5, r+1.5, 1, c)
	}
}

// LabelValue returns the control's label.
func (n *Normal) LabelValue() string {
	return n.Label
}

// SetLabel sets the control's label.
func (n *Normal) SetLabel(s string) {
	n.Label = s

	n.Relayout()
	n.Invalidate()
}

// Value returns the selected direction as a three-component vector.
func (n *Normal) Value() [3]float64 {
	if n == nil {
		return [3]float64{}
	}

	return n.Direction
}

// SetValue aims the ball and reports the normalized value.
func (n *Normal) SetValue(value [3]float64) {
	if n == nil {
		return
	}

	before := n.Direction
	n.SetColor(directionColor(value))

	if before != n.Direction {
		rasm.ChangeEvent{N: &n.Base}.Deliver()
	}
}

// Size returns the ball size in widget units.
func (n *Normal) Size() float64 {
	if n == nil {
		return 0
	}

	return float64(cmp.Or(n.HeightUnits, 4))
}

func (n *Normal) store(c colors.Color, notify bool) {
	if c == n.ColorValue() {
		return
	}

	for _, v := range c {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return
		}
	}

	if notify && !n.dragging {
		rasm.RecordUndo(n, rasm.UndoColor)
	}

	if n.dragging && c == colorSnapshot(n.start, n.startAlpha) {
		n.Direction = n.start
	} else {
		n.Direction = [3]float64{float64(c[0]), float64(c[1]), float64(c[2])}
	}

	n.alpha = c[3]

	if notify {
		rasm.Changed(n)
	} else {
		n.Invalidate()
	}
}

func (n *Normal) restoreStart() bool {
	if !n.dragging {
		return false
	}

	end := n.ColorValue()

	n.Direction, n.alpha = n.start, n.startAlpha

	return end != n.ColorValue()
}

func colorSnapshot(d [3]float64, alpha float32) colors.Color {
	return colors.Color{float32(d[0]), float32(d[1]), float32(d[2]), alpha}
}

func directionColor(value [3]float64) colors.Color {
	x, y, z := value[0], value[1], value[2]
	scale := max(math.Abs(x), math.Abs(y), math.Abs(z))

	if scale == 0 || math.IsInf(scale, 0) || math.IsNaN(scale) {
		return colors.Color{0, 0, 1, 1}
	}

	x, y, z = x/scale, y/scale, z/scale

	l := math.Sqrt(x*x + y*y + z*z)

	return colors.Color{float32(x / l), float32(y / l), float32(z / l), 1}
}
