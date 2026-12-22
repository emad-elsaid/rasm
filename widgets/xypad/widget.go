// SPDX-License-Identifier: GPL-3.0-or-later

// Package xypad provides a Cartesian two-axis control.
package xypad

import (
	"fmt"
	"math"
	"strings"

	"github.com/emad-elsaid/rasm"
)

// XYPad maps increasing X rightward and increasing Y upward.
type XYPad struct {
	rasm.Base
	rasm.LabelText
	horizontal, vertical Axis
	x, y                 float64
	initialX, initialY   float64
	startX, startY       float64
	yActive, dragging    bool
}

// New initializes both coordinates within the supplied axis bounds.
func New(label string, x, y float64, o Opt) *XYPad {
	w := &XYPad{horizontal: o.X.normalized(), vertical: o.Y.normalized()}
	rasm.InitBase(w, &w.LabelText)
	o.Apply(w)
	w.SetLabel(label)

	w.x, w.y = w.horizontal.Min, w.vertical.Min
	w.SetValues(x, y)

	w.initialX, w.initialY = w.Values()
	if cb := o.OnChange; cb != nil {
		rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) { cb(w.x, w.y) }})
	}

	return w
}

// WidgetInfo exposes a focusable slider for the active axis.
func (*XYPad) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "xypad",
		A11yRole: rasm.RoleSlider,
		Flags:    rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:     rasm.CapTabStop | rasm.CapNoIme,
		Cursor:   rasm.CursorCrosshair,
	}
}

// Values returns X followed by Y in axis units.
func (w *XYPad) Values() (x, y float64) {
	return w.x, w.y
}

// SetValues clamps both coordinates and notifies once if either changes.
func (w *XYPad) SetValues(x, y float64) {
	if math.IsNaN(x) || math.IsNaN(y) {
		return
	}

	x = max(w.horizontal.Min, min(x, w.horizontal.Max))
	y = max(w.vertical.Min, min(y, w.vertical.Max))

	if x == w.x && y == w.y {
		return
	}

	w.x, w.y = x, y
	rasm.Changed(w)
}

// ScalarValue returns the active coordinate, initially X.
func (w *XYPad) ScalarValue() float64 {
	if w.yActive {
		return w.y
	}

	return w.x
}

// SetValue changes only the active coordinate.
func (w *XYPad) SetValue(v float64) {
	if w.yActive {
		w.SetValues(w.x, v)
	} else {
		w.SetValues(v, w.y)
	}
}

// Bounds reports limits and keyboard increment for the active axis.
func (w *XYPad) Bounds() (float64, float64, float64, bool, bool) {
	a := w.horizontal
	if w.yActive {
		a = w.vertical
	}

	if a.Step == 0 {
		a.Step = (a.Max - a.Min) / 100
	}

	return a.Min, a.Max, a.Step, true, true
}

// Display identifies the active coordinate in brackets.
func (w *XYPad) Display() string {
	if w.yActive {
		return fmt.Sprintf("X %.5g  [Y %.5g]", w.x, w.y)
	}

	return fmt.Sprintf("[X %.5g]  Y %.5g", w.x, w.y)
}

// ToText copies both coordinates at full precision.
func (w *XYPad) ToText() (string, bool) {
	return fmt.Sprintf("%g, %g", w.x, w.y), true
}

// FromText accepts an X,Y pair of numeric expressions.
func (w *XYPad) FromText(s string) bool {
	a, b, ok := strings.Cut(s, ",")
	x, xok := rasm.EvalNumber(a)
	y, yok := rasm.EvalNumber(b)

	if !ok || !xok || !yok {
		return false
	}

	w.SetValues(x, y)

	return true
}

// Reset restores the initial point.
func (w *XYPad) Reset() {
	w.SetValues(w.initialX, w.initialY)
}

// StepBy nudges the active coordinate by steps or hundredths of its range.
func (w *XYPad) StepBy(dir int) {
	_, _, step, _, _ := w.Bounds()
	w.SetValue(w.ScalarValue() + float64(dir)*step)
}

// Key nudges along arrow directions and switches the accessible axis on Space.
func (w *XYPad) Key(e *rasm.InputEvent) int {
	switch {
	case rasm.KeysymIs(e.Keysym, "space"):
		w.yActive = !w.yActive
	case rasm.KeysymIs(e.Keysym, "Up"), rasm.KeysymIs(e.Keysym, "Right"):
		w.yActive = rasm.KeysymIs(e.Keysym, "Up")
		w.StepBy(1)
	case rasm.KeysymIs(e.Keysym, "Left"), rasm.KeysymIs(e.Keysym, "Down"):
		w.yActive = rasm.KeysymIs(e.Keysym, "Down")
		w.StepBy(-1)
	default:
		return rasm.Btoi(rasm.ValueKey(w, e))
	}

	w.Invalidate()

	return 1
}

// Press captures the old point and positions the crosshair.
func (w *XYPad) Press(e *rasm.InputEvent) int {
	if e.Ly >= w.H-min(w.H/3, rasm.RendererOf(w).Unit()) {
		return 0
	}

	w.startX, w.startY = w.Values()
	w.dragging = true

	return w.Drag(e)
}

// Drag tracks both axes even beyond the pad edges.
func (w *XYPad) Drag(e *rasm.InputEvent) int {
	if !w.dragging {
		return 0
	}

	r := w.plot(rasm.RendererOf(w))
	x := float64(e.X-r.Xmin) / float64(max(1, r.W()))
	y := float64(r.Ymax-e.Y) / float64(max(1, r.H()))
	w.SetValues(w.horizontal.at(x), w.vertical.at(y))

	return 1
}

// Release applies the final drag position before ending pointer tracking.
func (w *XYPad) Release(e *rasm.InputEvent) int {
	if e.Dragged || e.Dx != 0 || e.Dy != 0 {
		w.Drag(e)
	}

	w.dragging = false

	return 1
}

// Cancel restores both coordinates from before the press.
func (w *XYPad) Cancel() {
	if w.dragging {
		w.dragging = false
		w.SetValues(w.startX, w.startY)
	}
}

// Measure reserves a square plot and a readout row.
func (*XYPad) Measure(rd *rasm.Renderer) (int, int) {
	return 9 * rd.Unit(), 10 * rd.Unit()
}

// Draw paints a quarter grid, guides and the current point.
func (w *XYPad) Draw(rd *rasm.Renderer) {
	c := rd.WidgetState(&rd.Theme.Numslider, rasm.StateOf(w))
	r := w.plot(rd)
	x0, y0 := float32(r.Xmin), float32(r.Ymin)
	x1, y1 := float32(r.Xmax), float32(r.Ymax)
	width, height := x1-x0, y1-y0
	rd.RoundBox(x0, y0, width, height, rd.Px()*3, rasm.CnrAll, rasm.RGBA(c.Inner))

	for i := 1; i < 4; i++ {
		x, y := x0+width*float32(i)/4, y0+height*float32(i)/4
		rd.R.Line(x, y0, x, y1, rd.Px(), rasm.RGBA(c.Outline))
		rd.R.Line(x0, y, x1, y, rd.Px(), rasm.RGBA(c.Outline))
	}

	x := x0 + width*float32((w.x-w.horizontal.Min)/(w.horizontal.Max-w.horizontal.Min))
	y := y1 - height*float32((w.y-w.vertical.Min)/(w.vertical.Max-w.vertical.Min))
	rd.R.Line(x, y0, x, y1, rd.Px(), rasm.RGBA(c.Item))
	rd.R.Line(x0, y, x1, y, rd.Px(), rasm.RGBA(c.Item))
	rd.R.Circle(x, y, 5*rd.Scale(), 0, rasm.RGBA(c.Item))
	rd.R.Circle(x, y, 3*rd.Scale(), 0, rasm.RGBA(c.Text))

	caption := rasm.NodeRect(w)

	caption.Ymin = caption.Ymax - min(w.H/3, rd.Unit())

	value := w.Display()
	rd.TextIn(caption, value, c.Text, rasm.AlignRight, false)

	caption.Xmax -= int(rd.TextWidth(value, false)) + 2*rd.Pad()
	if caption.W() > 0 {
		rd.TextIn(caption, w.Label, c.Text, rasm.AlignLeft, false)
	}
}

func (w *XYPad) plot(rd *rasm.Renderer) rasm.Rect {
	r := rasm.NodeRect(w)

	r.Ymax -= min(w.H/3, rd.Unit())

	pad := min(r.W()/4, r.H()/4, rd.Unit()/3)

	r.Xmin, r.Xmax = r.Xmin+pad, r.Xmax-pad
	r.Ymin, r.Ymax = r.Ymin+pad, r.Ymax-pad

	return r
}

func (a Axis) normalized() Axis {
	if span := a.Max - a.Min; !(span > 0 && span <= math.MaxFloat64) {
		a.Min, a.Max = 0, 1
	}

	if !(a.Step > 0 && a.Step <= a.Max-a.Min) {
		a.Step = 0
	}

	return a
}

func (a Axis) at(t float64) float64 {
	if t <= 0 {
		return a.Min
	}

	if t >= 1 {
		return a.Max
	}

	v := t * (a.Max - a.Min)
	if a.Step > 0 {
		v = math.Round(v/a.Step) * a.Step
	}

	return a.Min + v
}
