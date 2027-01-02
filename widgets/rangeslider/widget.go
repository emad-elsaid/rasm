// SPDX-License-Identifier: GPL-3.0-or-later

// Package rangeslider edits an ordered interval on one horizontal track.
package rangeslider

import (
	"fmt"
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/expr"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// RangeSlider exposes the selected endpoint as its accessible numeric value.
type RangeSlider struct {
	rasm.Base

	OnChange                    func(low, high float64)
	Label, valueCaption         text.Text
	Min, Max, Step              float64
	Low, High                   float64
	initialLow, initialHigh     float64
	upper, dragging, joined     bool
	tracking                    bool
	startLow, startHigh, offset float64
	trackStart, trackSpan, pad  int
	row                         int
}

// Init binds the rangeslider at its final address.
func (w *RangeSlider) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.Label.Meta.SetDecorative()
	w.valueCaption.Meta.SetDecorative()

	if span := w.Max - w.Min; !(span > 0 && !math.IsInf(span, 0)) {
		w.Min, w.Max = 0, 1
	}

	if !(w.Step > 0 && w.Step <= w.Max-w.Min) {
		w.Step = 0
	}

	low, high := w.Low, w.High

	w.Low, w.High = w.Min, w.Max
	w.SetValues(low, high)

	w.initialLow, w.initialHigh = w.Values()
	rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
		if w.OnChange != nil {
			w.OnChange(w.Low, w.High)
		}
	}})
}

// ChildCount reports the number of inline controls.
func (*RangeSlider) ChildCount() int {
	return 2
}

// Child returns the inline control at index i.
func (w *RangeSlider) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.Label
	case 1:
		return &w.valueCaption
	}

	return nil
}

// Metadata makes the range a focusable slider.
func (*RangeSlider) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "rangeslider",
		A11yRole: a11y.RoleSlider,
		Flags:    rasm.FlagInteractive | rasm.FlagTouchPress | rasm.FlagTabStop,
		Cursor:   input.CursorEW,
	}
}

// Values returns both endpoints in ascending order.
func (w *RangeSlider) Values() (low, high float64) {
	return w.Low, w.High
}

// SetValues clamps and orders the pair, notifying once per change.
func (w *RangeSlider) SetValues(low, high float64) {
	if math.IsNaN(low) || math.IsNaN(high) {
		return
	}

	low, high = max(w.Min, min(low, w.Max)), max(w.Min, min(high, w.Max))
	low, high = min(low, high), max(low, high)

	if low == w.Low && high == w.High {
		return
	}

	if !w.dragging {
		w.tracking = false
		rasm.RecordUndo(w, rasm.UndoNumbers)
	}

	w.Low, w.High = low, high
	w.Relayout()

	rasm.Changed(w)
}

// ScalarValue returns the selected endpoint, initially the lower one.
func (w *RangeSlider) ScalarValue() float64 {
	if w.upper {
		return w.High
	}

	return w.Low
}

// Bounds limits the selected endpoint to its own side of the other handle.
func (w *RangeSlider) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	step = w.Step
	if step == 0 {
		step = (w.Max - w.Min) / 100
	}

	if w.upper {
		return w.Low, w.Max, step, true, true
	}

	return w.Min, w.High, step, true, true
}

// SetValue moves only the selected endpoint without crossing its neighbor.
func (w *RangeSlider) SetValue(v float64) {
	if w.upper {
		w.SetValues(w.Low, max(w.Low, v))
	} else {
		w.SetValues(min(w.High, v), w.High)
	}
}

// Display includes both values and marks the active handle.
func (w *RangeSlider) Display() string {
	if w.upper {
		return fmt.Sprintf("%.5g – [%.5g]", w.Low, w.High)
	}

	return fmt.Sprintf("[%.5g] – %.5g", w.Low, w.High)
}

// ToText copies both endpoints without rounding.
func (w *RangeSlider) ToText() (string, bool) {
	return fmt.Sprintf("%g, %g", w.Low, w.High), true
}

// FromText accepts two comma-separated numeric expressions.
func (w *RangeSlider) FromText(s string) bool {
	lo, hi, ok := expr.EvalPair(s)
	if !ok {
		return false
	}

	w.SetValues(lo, hi)

	return true
}

// Reset restores both initial endpoints.
func (w *RangeSlider) Reset() {
	w.SetValues(w.initialLow, w.initialHigh)
}

// StepBy nudges the selected handle by steps or hundredths of the track.
func (w *RangeSlider) StepBy(dir int) {
	_, _, step, _, _ := w.Bounds()
	w.SetValue(w.ScalarValue() + float64(dir)*step)
}

// Key switches handles with Space and moves them with arrows, Home and End.
func (w *RangeSlider) Key(e *input.Event) int {
	switch {
	case input.KeysymIs(e.Keysym, "space"):
		w.upper = !w.upper
		w.Invalidate()
	case input.KeysymIs(e.Keysym, "Left"), input.KeysymIs(e.Keysym, "Down"):
		w.StepBy(-1)
	case input.KeysymIs(e.Keysym, "Right"), input.KeysymIs(e.Keysym, "Up"):
		w.StepBy(1)
	case input.KeysymIs(e.Keysym, "Home"):
		w.SetValue(w.Min)
	case input.KeysymIs(e.Keysym, "End"):
		w.SetValue(w.Max)
	default:
		return scalar.Btoi(rasm.ValueKey(w, e))
	}

	return 1
}

// Wheel steps the active handle on Ctrl-scroll.
func (w *RangeSlider) Wheel(e *input.Event) int {
	return rasm.ValueWheel(w, e)
}

// Press selects the closest handle and preserves the grab offset on its thumb.
func (w *RangeSlider) Press(e *input.Event) int {
	v := w.at(e.X)

	w.upper = v > w.Low+(w.High-w.Low)/2
	w.startLow, w.startHigh = w.Values()
	w.offset = v - w.ScalarValue()
	w.dragging = true
	w.tracking = false
	w.Invalidate()

	if math.Abs(w.offset)*float64(w.trackSpan)/(w.Max-w.Min) > float64(w.pad) {
		w.offset = 0
		w.joined = false

		return w.move(e)
	}

	w.joined = w.Low == w.High

	return 1
}

// Drag resolves coincident handles by direction and snaps relative to Min.
func (w *RangeSlider) Drag(e *input.Event) int {
	if !w.dragging {
		return 0
	}

	w.tracking = true

	return w.move(e)
}

// Release applies the final drag position before ending the grab.
func (w *RangeSlider) Release(e *input.Event) int {
	if e.Dragged || e.Dx != 0 {
		w.Drag(e)
	}

	if w.dragging {
		rasm.RecordUndoPair(w, w.startLow, w.startHigh)

		w.dragging = false
		w.Relayout()
	}

	return 1
}

// Cancel restores the endpoint captured at press time.
func (w *RangeSlider) Cancel() {
	if w.dragging {
		w.SetValues(w.startLow, w.startHigh)

		w.dragging = false
	}
}

// ForgetDrag ends tracking when the slider loses its grab on detach.
func (w *RangeSlider) ForgetDrag(subtree *rasm.Base) {
	if w.IsWithin(subtree) {
		w.dragging = false
		w.tracking = false
	}
}

// Layout reserves a caption row above the track.
func (w *RangeSlider) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	captionWidth, row := w.captionSize(rd)

	width = max(10*rd.LayoutUnit(), captionWidth)
	height = rd.LayoutUnit() + row

	return width, height
}

// Placed fixes the track geometry until the next placement.
func (w *RangeSlider) Placed(rd *rasm.Renderer) {
	captionWidth, row := w.captionSize(rd)
	base := scalar.IRound(10 * rd.LayoutUnit())
	excess := max(0, int(captionWidth)-base)
	width := max(min(w.W, base), w.W-excess)

	w.pad = min(width/4, w.H/5, rd.Unit()/3)

	if !w.dragging || w.trackStart-w.pad < w.X || w.trackStart+w.trackSpan+w.pad > w.X+w.W {
		w.trackStart, w.trackSpan = w.X+(w.W-width)/2+w.pad, max(1, width-2*w.pad)
	}

	half := w.H - w.H/2

	w.row = min(max(half, scalar.IRound(row)), max(half, w.H-rd.Unit()))
}

// DrawTree paints the selected interval and rings the active thumb.
func (w *RangeSlider) DrawTree(rd *rasm.Renderer) {
	c := rd.WidgetState(&rd.Theme.Numslider, rasm.StateOf(w))
	r := rasm.NodeRect(w)

	half := w.H - w.H/2
	row := w.row

	r.Max.Y = r.Min.Y + row

	value := w.Display()
	w.valueCaption.Paint(rd, r, value, c.Text, rasm.AlignRight, rd.Pad())

	valueWidth, _ := w.valueCaption.LineSize(rd, value)

	r.Max.X -= int(scalar.Ceil(valueWidth)) + 2*rd.Pad()

	w.Label.Paint(rd, r, w.Label.String, c.Text, rasm.AlignLeft, rd.Pad())

	x, y := float32(w.trackStart), float32(w.Y)+float32(w.H)*.75+float32(row-half)*.5
	width := float32(w.trackSpan)
	timing := rd.Theme.Motion.Color

	if w.tracking {
		timing = theme.Transition{}
	}

	a := x + width*rd.Tween("low", float32((w.Low-w.Min)/(w.Max-w.Min)), timing)
	b := x + width*rd.Tween("high", float32((w.High-w.Min)/(w.Max-w.Min)), timing)
	rad := float32(w.pad) * .8
	rd.R.Line(x, y, x+width, y, rad, colors.RGBA(c.Inner))
	rd.R.Line(a, y, b, y, rad, colors.RGBA(c.Item))

	if !w.upper {
		a, b = b, a
	}

	rd.R.Circle(a, y, rad, 0, colors.RGBA(c.Text))
	rd.R.Circle(b, y, rad+rd.Px(), 0, colors.RGBA(c.Item))
	rd.R.Circle(b, y, rad*.65, 0, colors.RGBA(c.Text))
}

// LabelValue returns the control's label.
func (w *RangeSlider) LabelValue() string {
	return w.Label.String
}

func (w *RangeSlider) captionSize(rd *rasm.Renderer) (width, height float32) {
	lw, lh := w.Label.CaptionSize(rd)
	vw, vh := w.valueCaption.LineSize(rd, w.Display())

	return scalar.Ceil(lw + vw + 4*float32(rd.Pad())), max(rd.LayoutUnit(), lh, vh)
}

func (w *RangeSlider) move(e *input.Event) int {
	v := w.at(e.X) - w.offset
	if w.joined && v != w.startLow {
		w.upper = v > w.startLow
		w.joined = false
	}

	if w.Step > 0 && v > w.Min && v < w.Max {
		v = scalar.SnapStep(v, w.Min, w.Step)
	}

	w.SetValue(v)

	return 1
}

func (w *RangeSlider) at(x int) float64 {
	return w.Min + float64(x-w.trackStart)/float64(w.trackSpan)*(w.Max-w.Min)
}
