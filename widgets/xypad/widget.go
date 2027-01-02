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

	OnChange             func(x, y float64)
	Label, valueCaption  text.Text
	Horizontal, Vertical Axis
	XValue, YValue       float64
	initialX, initialY   float64
	startX, startY       float64
	plot                 image.Rectangle
	captionH             int
	yActive, dragging    bool
}

// Axis defines one coordinate range and an optional pointer snap interval.
type Axis struct {
	Min, Max, Step float64
}

// Init binds the xypad at its final address.
func (w *XYPad) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.Label.Meta.SetDecorative()
	w.valueCaption.Meta.SetDecorative()

	w.Horizontal = w.Horizontal.normalized()
	w.Vertical = w.Vertical.normalized()

	x, y := w.XValue, w.YValue

	w.XValue, w.YValue = w.Horizontal.Min, w.Vertical.Min
	w.SetValues(x, y)

	w.initialX, w.initialY = w.Values()
	rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
		if w.OnChange != nil {
			w.OnChange(w.XValue, w.YValue)
		}
	}})
}

// ChildCount reports the number of inline controls.
func (*XYPad) ChildCount() int {
	return 2
}

// Child returns the inline control at index i.
func (w *XYPad) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.Label
	case 1:
		return &w.valueCaption
	}

	return nil
}

// Metadata exposes a focusable slider for the active axis.
func (*XYPad) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "xypad",
		A11yRole: a11y.RoleSlider,
		Flags:    rasm.FlagInteractive | rasm.FlagTouchPress | rasm.FlagTabStop,
		Cursor:   input.CursorCrosshair,
	}
}

// Values returns X followed by Y in axis units.
func (w *XYPad) Values() (x, y float64) {
	return w.XValue, w.YValue
}

// SetValues clamps both coordinates and notifies once if either changes.
func (w *XYPad) SetValues(x, y float64) {
	if math.IsNaN(x) || math.IsNaN(y) {
		return
	}

	x = max(w.Horizontal.Min, min(x, w.Horizontal.Max))
	y = max(w.Vertical.Min, min(y, w.Vertical.Max))

	if x == w.XValue && y == w.YValue {
		return
	}

	if !w.dragging {
		rasm.RecordUndo(w, rasm.UndoNumbers)
	}

	w.XValue, w.YValue = x, y
	w.Relayout()

	rasm.Changed(w)
}

// ScalarValue returns the active coordinate, initially X.
func (w *XYPad) ScalarValue() float64 {
	if w.yActive {
		return w.YValue
	}

	return w.XValue
}

// SetValue changes only the active coordinate.
func (w *XYPad) SetValue(v float64) {
	if w.yActive {
		w.SetValues(w.XValue, v)
	} else {
		w.SetValues(v, w.YValue)
	}
}

// Bounds reports limits and keyboard increment for the active axis.
func (w *XYPad) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	a := w.Horizontal
	if w.yActive {
		a = w.Vertical
	}

	if a.Step == 0 {
		a.Step = (a.Max - a.Min) / 100
	}

	return a.Min, a.Max, a.Step, true, true
}

// Display identifies the active coordinate in brackets.
func (w *XYPad) Display() string {
	if w.yActive {
		return fmt.Sprintf("X %.5g  [Y %.5g]", w.XValue, w.YValue)
	}

	return fmt.Sprintf("[X %.5g]  Y %.5g", w.XValue, w.YValue)
}

// ToText copies both coordinates at full precision.
func (w *XYPad) ToText() (string, bool) {
	return fmt.Sprintf("%g, %g", w.XValue, w.YValue), true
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
	if e.Ly >= w.H-w.captionH {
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

	r := w.plot
	x := float64(e.X-r.Min.X) / float64(max(1, r.Dx()))
	y := float64(r.Max.Y-e.Y) / float64(max(1, r.Dy()))
	w.SetValues(w.Horizontal.at(x), w.Vertical.at(y))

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
		w.Relayout()
	}

	return 1
}

// Cancel restores both coordinates from before the press.
func (w *XYPad) Cancel() {
	if w.dragging {
		w.SetValues(w.startX, w.startY)

		w.dragging = false
		w.Relayout()
	}
}

// ForgetDrag ends tracking when the pad loses its grab on detach.
func (w *XYPad) ForgetDrag(subtree *rasm.Base) {
	if w.IsWithin(subtree) {
		w.dragging = false
	}
}

// Layout reserves a square plot and a readout row.
func (w *XYPad) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	captionWidth, row := w.captionSize(rd)

	width = max(9*rd.LayoutUnit(), captionWidth)
	height = 9*rd.LayoutUnit() + row

	return width, height
}

// Placed fixes the plot geometry until the next placement.
func (w *XYPad) Placed(rd *rasm.Renderer) {
	captionWidth, row := w.captionSize(rd)
	base := scalar.IRound(9 * rd.LayoutUnit())
	excess := max(0, int(captionWidth)-base)

	w.captionH = scalar.IRound(row)

	if w.H < scalar.IRound(9*rd.LayoutUnit()+row) {
		w.captionH = min(w.H/3, w.captionH)
	}

	region := rasm.NodeRect(w)

	region.Max.Y -= w.captionH

	width := max(min(w.W, base), w.W-excess)
	r := region

	r.Min.X += (w.W - width) / 2

	r.Max.X = r.Min.X + width

	pad := min(r.Dx()/4, r.Dy()/4, rd.Unit()/3)

	r = r.Inset(pad)
	region = region.Inset(pad)

	if !w.dragging || w.plot.Empty() || !w.plot.In(region) {
		w.plot = r
	}
}

// DrawTree paints a quarter grid, guides and the current point.
func (w *XYPad) DrawTree(rd *rasm.Renderer) {
	c := rd.WidgetState(&rd.Theme.Numslider, rasm.StateOf(w))
	r := w.plot
	x0, y0 := float32(r.Min.X), float32(r.Min.Y)
	x1, y1 := float32(r.Max.X), float32(r.Max.Y)
	width, height := x1-x0, y1-y0
	rd.RoundBox(x0, y0, width, height, rd.Px()*3, rasm.CnrAll, colors.RGBA(c.Inner))

	for i := 1; i < 4; i++ {
		x, y := x0+width*float32(i)/4, y0+height*float32(i)/4
		rd.R.Line(x, y0, x, y1, rd.Px(), colors.RGBA(c.Outline))
		rd.R.Line(x0, y, x1, y, rd.Px(), colors.RGBA(c.Outline))
	}

	x := x0 + width*float32((w.XValue-w.Horizontal.Min)/(w.Horizontal.Max-w.Horizontal.Min))
	y := y1 - height*float32((w.YValue-w.Vertical.Min)/(w.Vertical.Max-w.Vertical.Min))
	rd.R.Line(x, y0, x, y1, rd.Px(), colors.RGBA(c.Item))
	rd.R.Line(x0, y, x1, y, rd.Px(), colors.RGBA(c.Item))
	rd.R.Circle(x, y, 5*rd.Scale(), 0, colors.RGBA(c.Item))
	rd.R.Circle(x, y, 3*rd.Scale(), 0, colors.RGBA(c.Text))

	caption := rasm.NodeRect(w)

	caption.Min.Y = caption.Max.Y - w.captionH

	value := w.Display()
	w.valueCaption.Paint(rd, caption, value, c.Text, rasm.AlignRight, rd.Pad())

	valueWidth, _ := w.valueCaption.LineSize(rd, value)

	caption.Max.X -= int(scalar.Ceil(valueWidth)) + 2*rd.Pad()

	w.Label.Paint(rd, caption, w.Label.String, c.Text, rasm.AlignLeft, rd.Pad())
}

// LabelValue returns the control's label.
func (w *XYPad) LabelValue() string {
	return w.Label.String
}

func (w *XYPad) captionSize(rd *rasm.Renderer) (width, height float32) {
	lw, lh := w.Label.CaptionSize(rd)
	vw, vh := w.valueCaption.LineSize(rd, w.Display())

	return scalar.Ceil(lw + vw + 4*float32(rd.Pad())), max(rd.LayoutUnit(), lh, vh)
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
		v = scalar.SnapStep(v, 0, a.Step)
	}

	return a.Min + v
}
