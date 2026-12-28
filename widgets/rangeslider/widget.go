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
	children                    rasm.Container
	caption, valueCaption       *text.Text
	min, max, step              float64
	low, high                   float64
	initialLow, initialHigh     float64
	upper, dragging, joined     bool
	tracking                    bool
	startLow, startHigh, offset float64
}

// New clamps and orders the initial endpoints without notifying listeners.
func New(title string, low, high float64, o Opt) *RangeSlider {
	w := &RangeSlider{}
	rasm.InitBase(w, w.children.Component())

	w.caption = text.New("", text.Opt{CaptionOf: &w.children})
	w.valueCaption = text.New("", text.Opt{CaptionOf: &w.children})
	o.Apply(w)
	w.SetLabel(title)

	if span := o.Max - o.Min; span > 0 && !math.IsInf(span, 0) {
		w.min, w.max = o.Min, o.Max
	} else {
		w.max = 1
	}

	if o.Step > 0 && o.Step <= w.max-w.min {
		w.step = o.Step
	}

	w.low, w.high = w.min, w.max
	w.SetValues(low, high)

	w.initialLow, w.initialHigh = w.Values()
	if cb := o.OnChange; cb != nil {
		rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) { cb(w.low, w.high) }})
	}

	return w
}

// WidgetInfo makes the range a focusable slider.
func (*RangeSlider) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "rangeslider",
		A11yRole: a11y.RoleSlider,
		Flags:    rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:     rasm.CapTabStop | rasm.CapNoIme,
		Cursor:   input.CursorEW,
	}
}

// Values returns both endpoints in ascending order.
func (w *RangeSlider) Values() (low, high float64) {
	return w.low, w.high
}

// SetValues clamps and orders the pair, notifying once per change.
func (w *RangeSlider) SetValues(low, high float64) {
	if math.IsNaN(low) || math.IsNaN(high) {
		return
	}

	low, high = max(w.min, min(low, w.max)), max(w.min, min(high, w.max))
	low, high = min(low, high), max(low, high)

	if low == w.low && high == w.high {
		return
	}

	if !w.dragging {
		rasm.RecordUndo(w, rasm.UndoNumbers)
	}

	w.low, w.high = low, high
	rasm.Changed(w)
}

// ScalarValue returns the selected endpoint, initially the lower one.
func (w *RangeSlider) ScalarValue() float64 {
	if w.upper {
		return w.high
	}

	return w.low
}

// Bounds limits the selected endpoint to its own side of the other handle.
func (w *RangeSlider) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	step = w.step
	if step == 0 {
		step = (w.max - w.min) / 100
	}

	if w.upper {
		return w.low, w.max, step, true, true
	}

	return w.min, w.high, step, true, true
}

// SetValue moves only the selected endpoint without crossing its neighbor.
func (w *RangeSlider) SetValue(v float64) {
	if w.upper {
		w.SetValues(w.low, max(w.low, v))
	} else {
		w.SetValues(min(w.high, v), w.high)
	}
}

// Display includes both values and marks the active handle.
func (w *RangeSlider) Display() string {
	if w.upper {
		return fmt.Sprintf("%.5g – [%.5g]", w.low, w.high)
	}

	return fmt.Sprintf("[%.5g] – %.5g", w.low, w.high)
}

// ToText copies both endpoints without rounding.
func (w *RangeSlider) ToText() (string, bool) {
	return fmt.Sprintf("%g, %g", w.low, w.high), true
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
		w.SetValue(w.min)
	case input.KeysymIs(e.Keysym, "End"):
		w.SetValue(w.max)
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
	v := w.at(e.Lx)

	w.upper = v > w.low+(w.high-w.low)/2
	w.startLow, w.startHigh = w.Values()
	w.offset = v - w.ScalarValue()
	w.dragging = true
	w.tracking = false
	w.Invalidate()

	pad, span := w.track()
	if math.Abs(w.offset)*float64(span)/(w.max-w.min) > float64(pad) {
		w.offset = 0
		w.joined = false

		return w.move(e)
	}

	w.joined = w.low == w.high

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

// Measure reserves a caption row above the track.
func (*RangeSlider) Measure(rd *rasm.Renderer) (width, height float32) {
	return 10 * rd.LayoutUnit(), 2 * rd.LayoutUnit()
}

// Arrange fits the captions to the control.
func (w *RangeSlider) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)
	w.valueCaption.Fit(rd)
}

// Draw paints the selected interval and rings the active thumb.
func (w *RangeSlider) Draw(rd *rasm.Renderer) {
	c := rd.WidgetState(&rd.Theme.Numslider, rasm.StateOf(w))
	r := rasm.NodeRect(w)

	r.Max.Y -= w.H / 2

	value := w.Display()
	w.valueCaption.Plain(r, value, c.Text, rasm.AlignRight, rd.Pad())

	r.Max.X -= int(text.PlainWidth(rd, value)) + 2*rd.Pad()
	w.caption.Plain(r, w.caption.Text, c.Text, rasm.AlignLeft, rd.Pad())

	pad, span := w.track()
	x, y := float32(w.X+pad), float32(w.Y)+float32(w.H)*.75
	width := float32(span)
	timing := rd.Theme.Motion.Color

	if w.tracking {
		timing = theme.Transition{}
		w.tracking = w.dragging
	}

	a := x + width*rd.Tween("low", float32((w.low-w.min)/(w.max-w.min)), timing)
	b := x + width*rd.Tween("high", float32((w.high-w.min)/(w.max-w.min)), timing)
	rad := float32(pad) * .8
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
	return w.caption.Text
}

// SetLabel sets the control's label.
func (w *RangeSlider) SetLabel(s string) {
	w.caption.SetText(s)
}

func (w *RangeSlider) move(e *input.Event) int {
	v := w.at(e.Lx) - w.offset
	if w.joined && v != w.startLow {
		w.upper = v > w.startLow
		w.joined = false
	}

	if w.step > 0 && v > w.min && v < w.max {
		v = scalar.SnapStep(v, w.min, w.step)
	}

	w.SetValue(v)

	return 1
}

func (w *RangeSlider) track() (inset, width int) {
	pad := min(w.W/4, w.H/5, rasm.RendererOf(w).Unit()/3)

	return pad, max(1, w.W-2*pad)
}

func (w *RangeSlider) at(x int) float64 {
	pad, span := w.track()

	return w.min + float64(x-pad)/float64(span)*(w.max-w.min)
}
