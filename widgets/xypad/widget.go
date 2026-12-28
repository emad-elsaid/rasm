// SPDX-License-Identifier: GPL-3.0-or-later

// Package xypad provides a Cartesian two-axis control.
package xypad

import (
	"fmt"
	"image"
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/expr"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// XYPad maps increasing X rightward and increasing Y upward.
type XYPad struct {
	rasm.Base
	children              rasm.Container
	caption, valueCaption *text.Text
	horizontal, vertical  Axis
	x, y                  float64
	initialX, initialY    float64
	startX, startY        float64
	yActive, dragging     bool
}

// New initializes both coordinates within the supplied axis bounds.
func New(title string, x, y float64, o Opt) *XYPad {
	w := &XYPad{horizontal: o.X.normalized(), vertical: o.Y.normalized()}
	rasm.InitBase(w, w.children.Component())

	w.caption = text.New("", text.Opt{CaptionOf: &w.children})
	w.valueCaption = text.New("", text.Opt{CaptionOf: &w.children})
	o.Apply(w)
	w.SetLabel(title)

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
		A11yRole: a11y.RoleSlider,
		Flags:    rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:     rasm.CapTabStop | rasm.CapNoIme,
		Cursor:   input.CursorCrosshair,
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

	if !w.dragging {
		rasm.RecordUndo(w, rasm.UndoNumbers)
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
func (w *XYPad) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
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
	x, y, ok := expr.EvalPair(s)
	if !ok {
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
func (w *XYPad) Key(e *input.Event) int {
	switch {
	case input.KeysymIs(e.Keysym, "space"):
		w.yActive = !w.yActive
	case input.KeysymIs(e.Keysym, "Up"), input.KeysymIs(e.Keysym, "Right"):
		w.yActive = input.KeysymIs(e.Keysym, "Up")
		w.StepBy(1)
	case input.KeysymIs(e.Keysym, "Left"), input.KeysymIs(e.Keysym, "Down"):
		w.yActive = input.KeysymIs(e.Keysym, "Down")
		w.StepBy(-1)
	default:
		return scalar.Btoi(rasm.ValueKey(w, e))
	}

	w.Invalidate()

	return 1
}

// Press captures the old point and positions the crosshair.
func (w *XYPad) Press(e *input.Event) int {
	if e.Ly >= w.H-min(w.H/3, rasm.RendererOf(w).Unit()) {
		return 0
	}

	w.startX, w.startY = w.Values()
	w.dragging = true

	return w.Drag(e)
}

// Drag tracks both axes even beyond the pad edges.
func (w *XYPad) Drag(e *input.Event) int {
	if !w.dragging {
		return 0
	}

	r := w.plot(rasm.RendererOf(w))
	x := float64(e.X-r.Min.X) / float64(max(1, r.Dx()))
	y := float64(r.Max.Y-e.Y) / float64(max(1, r.Dy()))
	w.SetValues(w.horizontal.at(x), w.vertical.at(y))

	return 1
}

// Release applies the final drag position before ending pointer tracking.
func (w *XYPad) Release(e *input.Event) int {
	if e.Dragged || e.Dx != 0 || e.Dy != 0 {
		w.Drag(e)
	}

	if w.dragging {
		rasm.RecordUndoPair(w, w.startX, w.startY)

		w.dragging = false
	}

	return 1
}

// Cancel restores both coordinates from before the press.
func (w *XYPad) Cancel() {
	if w.dragging {
		w.SetValues(w.startX, w.startY)

		w.dragging = false
	}
}

// ForgetDrag ends tracking when the pad loses its grab on detach.
func (w *XYPad) ForgetDrag(subtree *rasm.Base) {
	if w.IsWithin(subtree) {
		w.dragging = false
	}
}

// Measure reserves a square plot and a readout row.
func (*XYPad) Measure(rd *rasm.Renderer) (width, height float32) {
	return 9 * rd.LayoutUnit(), 10 * rd.LayoutUnit()
}

// Arrange fits the captions to the control.
func (w *XYPad) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)
	w.valueCaption.Fit(rd)
}

// Draw paints a quarter grid, guides and the current point.
func (w *XYPad) Draw(rd *rasm.Renderer) {
	c := rd.WidgetState(&rd.Theme.Numslider, rasm.StateOf(w))
	r := w.plot(rd)
	x0, y0 := float32(r.Min.X), float32(r.Min.Y)
	x1, y1 := float32(r.Max.X), float32(r.Max.Y)
	width, height := x1-x0, y1-y0
	rd.RoundBox(x0, y0, width, height, rd.Px()*3, rasm.CnrAll, colors.RGBA(c.Inner))

	for i := 1; i < 4; i++ {
		x, y := x0+width*float32(i)/4, y0+height*float32(i)/4
		rd.R.Line(x, y0, x, y1, rd.Px(), colors.RGBA(c.Outline))
		rd.R.Line(x0, y, x1, y, rd.Px(), colors.RGBA(c.Outline))
	}

	x := x0 + width*float32((w.x-w.horizontal.Min)/(w.horizontal.Max-w.horizontal.Min))
	y := y1 - height*float32((w.y-w.vertical.Min)/(w.vertical.Max-w.vertical.Min))
	rd.R.Line(x, y0, x, y1, rd.Px(), colors.RGBA(c.Item))
	rd.R.Line(x0, y, x1, y, rd.Px(), colors.RGBA(c.Item))
	rd.R.Circle(x, y, 5*rd.Scale(), 0, colors.RGBA(c.Item))
	rd.R.Circle(x, y, 3*rd.Scale(), 0, colors.RGBA(c.Text))

	caption := rasm.NodeRect(w)

	caption.Min.Y = caption.Max.Y - min(w.H/3, rd.Unit())

	value := w.Display()
	w.valueCaption.Plain(caption, value, c.Text, rasm.AlignRight, rd.Pad())

	caption.Max.X -= int(text.PlainWidth(rd, value)) + 2*rd.Pad()
	w.caption.Plain(caption, w.caption.Text, c.Text, rasm.AlignLeft, rd.Pad())
}

// LabelValue returns the control's label.
func (w *XYPad) LabelValue() string {
	return w.caption.Text
}

// SetLabel sets the control's label.
func (w *XYPad) SetLabel(s string) {
	w.caption.SetText(s)
}

func (w *XYPad) plot(rd *rasm.Renderer) image.Rectangle {
	r := rasm.NodeRect(w)

	r.Max.Y -= min(w.H/3, rd.Unit())

	pad := min(r.Dx()/4, r.Dy()/4, rd.Unit()/3)

	r.Min.X, r.Max.X = r.Min.X+pad, r.Max.X-pad
	r.Min.Y, r.Max.Y = r.Min.Y+pad, r.Max.Y-pad

	return r
}
