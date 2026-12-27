// SPDX-License-Identifier: GPL-3.0-or-later

// Package normal selects a direction on a shaded sphere.
package normal

import (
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
	Label    string
	Color    [4]float32
	start    [4]float32
	dragging bool
}

// New creates a draggable direction picker drawn as a lit sphere.
func New(label string, value [3]float64, o Opt) *Normal {
	n := &Normal{}
	rasm.InitBase(n)

	n.HeightUnits = 4
	o.Apply(n)

	if label != "" {
		n.SetLabel(label)
	}

	if o.Size != nil {
		n.SetHeight(float32(*o.Size))
	}

	n.SetColor(directionColor(value))

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(n, rasm.Handlers{Change: func(rasm.Widget) { cb(n.direction()) }})
	}

	return n
}

// ColorValue returns the direction stored in the RGB channels.
func (n *Normal) ColorValue() colors.Color {
	return n.Color
}

// SetColor stores finite signed components without normalization or notification.
func (n *Normal) SetColor(c [4]float32) {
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
	n.start = n.Color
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

	n.SetValueColor([4]float32{nx, ny, float32(math.Sqrt(float64(max(0, 1-nx*nx-ny*ny)))), 1})

	return 1
}

// Release commits one history entry for the entire gesture.
func (n *Normal) Release(e *input.Event) int {
	if !n.dragging {
		return 0
	}

	n.Drag(e)

	if n.dragging && n.Color != n.start {
		// RecordUndo reads the pre-edit value synchronously through ColorValue.
		end := n.Color

		n.Color = n.start
		rasm.RecordUndo(n, rasm.UndoColor)

		n.Color = end
	}

	n.dragging = false

	return 1
}

// Cancel restores the original direction without consuming redo history.
func (n *Normal) Cancel() {
	if n.dragging {
		n.SetValueColor(n.start)

		n.dragging = false
	}
}

// ForgetDrag ends tracking when the widget loses its grab on detach.
func (n *Normal) ForgetDrag(subtree *rasm.Base) {
	if n.IsWithin(subtree) {
		n.dragging = false
	}
}

// Measure requests a square with sides of HeightUnits renderer units.
func (n *Normal) Measure(rd *rasm.Renderer) (width, height float32) {
	s := n.HeightUnits * rd.LayoutUnit()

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
	light := [3]float32{n.Color[0], n.Color[1], n.Color[2]}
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

func (n *Normal) store(c [4]float32, notify bool) {
	if c == n.Color {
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

	n.Color = c
	if notify {
		rasm.Changed(n)
	} else {
		n.Invalidate()
	}
}

func directionColor(value [3]float64) [4]float32 {
	x, y, z := value[0], value[1], value[2]
	scale := max(math.Abs(x), math.Abs(y), math.Abs(z))

	if scale == 0 || math.IsInf(scale, 0) || math.IsNaN(scale) {
		return [4]float32{0, 0, 1, 1}
	}

	x, y, z = x/scale, y/scale, z/scale

	l := math.Sqrt(x*x + y*y + z*z)

	return [4]float32{float32(x / l), float32(y / l), float32(z / l), 1}
}

// BallValue returns the selected direction as a three-component vector.
func BallValue(n *Normal) [3]float64 {
	if n == nil {
		return [3]float64{}
	}

	return n.direction()
}

func (n *Normal) direction() [3]float64 {
	c := n.Color

	return [3]float64{float64(c[0]), float64(c[1]), float64(c[2])}
}

// SetNormalBallValue aims the ball and reports the normalized value.
func SetNormalBallValue(n *Normal, value [3]float64) {
	before := BallValue(n)
	if n == nil {
		return
	}

	n.SetColor(directionColor(value))

	if before != n.direction() {
		rasm.ChangeEvent{N: &n.Base}.Deliver()
	}
}

// BallSize returns the ball size in widget units.
func BallSize(n *Normal) float64 {
	if n == nil {
		return 0
	}

	return float64(n.HeightUnits)
}
