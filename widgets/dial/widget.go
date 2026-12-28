// SPDX-License-Identifier: GPL-3.0-or-later

// Package dial provides a bounded rotary control.
package dial

import (
	"math"
	"strconv"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
)

const halfSweep = 3 * math.Pi / 4

// Dial maps a clockwise 270-degree sweep to a numeric range.
type Dial struct {
	OnChange func(float64)
	Label    string
	rasm.Base
	rasm.ChangeHook
	caption, valueCaption text.Text
	Value, Defval         float64
	Vmin, Vmax            float64
	HasMin, HasMax        bool
	Step                  float64
	Suffix                string
	Integer               bool
	NoUndo                bool
	start, angle          float64
	dragging, snap        bool
}

// Init binds the dial at its final address.
func (w *Dial) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.Decorate()
	w.valueCaption.Decorate()

	if span := w.Vmax - w.Vmin; !(span > 0 && span <= math.MaxFloat64) {
		w.Vmin, w.Vmax = 0, 1
	}

	w.HasMin, w.HasMax = true, true
	w.snap = w.Step > 0 && w.Step <= w.Vmax-w.Vmin

	if !w.snap {
		w.Step = (w.Vmax - w.Vmin) / 100
	}

	if math.IsNaN(w.Value) {
		w.Value = w.Vmin
	}

	w.SetValueSilent(w.Value)
	w.SetDefault(w.Value)
	rasm.On(w, rasm.Handlers{Change: func(rasm.Widget) {
		if w.OnChange != nil {
			w.OnChange(w.Value)
		}
	}})
}

// ChildCount reports the number of inline controls.
func (*Dial) ChildCount() int {
	return 2
}

// Child returns the inline control at index i.
func (w *Dial) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.caption
	case 1:
		return &w.valueCaption
	}

	return nil
}

// WidgetInfo exposes a keyboard-focusable numeric slider.
func (*Dial) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "dial",
		A11yRole: a11y.RoleSlider,
		Flags:    rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:     rasm.CapTabStop | rasm.CapNoIme,
		Cursor:   input.CursorCrosshair,
	}
}

// ScalarValue returns the current dial value.
func (w *Dial) ScalarValue() float64 {
	return w.Value
}

// Bounds reports the limits and keyboard increment.
func (w *Dial) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	return w.Vmin, w.Vmax, w.Step, w.HasMin, w.HasMax
}

// SetMin sets the lower stop.
func (w *Dial) SetMin(value float64) {
	w.Stale()

	w.Vmin, w.HasMin = value, true
}

// SetMax sets the upper stop.
func (w *Dial) SetMax(value float64) {
	w.Stale()

	w.Vmax, w.HasMax = value, true
}

// SetStep sets the keyboard increment and the spacing of enabled snap points.
func (w *Dial) SetStep(value float64) {
	w.Stale()

	w.Step = value
}

// SetInteger switches the dial to whole values.
func (w *Dial) SetInteger(on bool) {
	w.UpdateStyle(&w.Integer, on, false)
}

// SetSuffix sets the unit displayed beside the value.
func (w *Dial) SetSuffix(s string) {
	w.Stale()

	w.Suffix = s
	w.Invalidate()
}

// ClampValue applies the dial's bounds and rounding rules.
func (w *Dial) ClampValue(value float64) float64 {
	return number.Clamp(value, w.Vmin, w.Vmax, w.HasMin, w.HasMax, w.Integer)
}

// SetDefault sets the value restored by Reset.
func (w *Dial) SetDefault(value float64) {
	w.Stale()

	w.Defval = value
}

// SetValueSilent clamps the value without notifying listeners.
func (w *Dial) SetValueSilent(value float64) {
	rasm.StoreScalar(&w.Base, &w.Value, w.ClampValue(value), false, w.NoUndo)
}

// SetValue clamps the value and ignores undefined results.
func (w *Dial) SetValue(v float64) {
	if !math.IsNaN(v) {
		rasm.StoreScalar(&w.Base, &w.Value, w.ClampValue(v), true, w.NoUndo)
	}
}

// Display includes the configured unit suffix.
func (w *Dial) Display() string {
	return strconv.FormatFloat(w.Value, 'g', 5, 64) + w.Suffix
}

// ToText copies the numeric value without its unit.
func (w *Dial) ToText() (string, bool) {
	return strconv.FormatFloat(w.Value, 'g', -1, 64), true
}

// FromText accepts a numeric expression with an optional unit.
func (w *Dial) FromText(s string) bool {
	v, ok := number.EvalNumber(strings.TrimSuffix(s, w.Suffix))
	if ok {
		w.SetValue(v)
	}

	return ok
}

// Reset restores the initial value.
func (w *Dial) Reset() {
	w.SetValue(w.Defval)
}

// StepBy nudges by the configured step or one percent of the range.
func (w *Dial) StepBy(dir int) {
	w.SetValue(w.Value + float64(dir)*w.Step)
}

// Key nudges on arrows and jumps to limits on Home and End.
func (w *Dial) Key(e *input.Event) int {
	switch {
	case input.KeysymIs(e.Keysym, "Left"), input.KeysymIs(e.Keysym, "Down"):
		w.StepBy(-1)
	case input.KeysymIs(e.Keysym, "Right"), input.KeysymIs(e.Keysym, "Up"):
		w.StepBy(1)
	case input.KeysymIs(e.Keysym, "Home"):
		w.SetValue(w.Vmin)
	case input.KeysymIs(e.Keysym, "End"):
		w.SetValue(w.Vmax)
	default:
		return scalar.Btoi(rasm.ValueKey(w, e))
	}

	return 1
}

// Wheel adjusts the value on Ctrl-scroll.
func (w *Dial) Wheel(e *input.Event) int {
	return rasm.ValueWheel(w, e)
}

// Press picks an absolute angle on the dial, ignoring its center and caption.
func (w *Dial) Press(e *input.Event) int {
	x, y, r := w.geometry(rasm.RendererOf(w))
	if math.Hypot(float64(e.X)-x, float64(e.Y)-y) > r {
		return 0
	}

	w.start = w.Value
	w.angle = 0
	w.dragging = true

	return w.Drag(e)
}

// Drag follows the angle without wrapping across the gap between stops.
func (w *Dial) Drag(e *input.Event) int {
	if !w.dragging {
		return 0
	}

	x, y, r := w.geometry(rasm.RendererOf(w))
	dx, dy := float64(e.X)-x, y-float64(e.Y)

	if math.Hypot(dx, dy) < max(1, r*.12) {
		return 1
	}

	a := math.Atan2(dx, dy)

	w.angle += math.Remainder(a-w.angle, 2*math.Pi)

	bounded := max(-halfSweep, min(halfSweep, w.angle))
	v := w.Vmin + (bounded+halfSweep)/(2*halfSweep)*(w.Vmax-w.Vmin)

	if w.snap && bounded < halfSweep {
		v = scalar.SnapStep(v, w.Vmin, w.Step)
	}

	w.SetValue(v)

	return 1
}

// Release applies the final drag angle before ending angular tracking.
func (w *Dial) Release(e *input.Event) int {
	if e.Dragged || e.Dx != 0 || e.Dy != 0 {
		w.Drag(e)
	}

	w.dragging = false

	return 1
}

// Cancel restores the value captured on press.
func (w *Dial) Cancel() {
	if w.dragging {
		w.dragging = false
		w.SetValue(w.start)
	}
}

// Measure reserves a round face above the caption.
func (*Dial) Measure(rd *rasm.Renderer) (width, height float32) {
	return 5 * rd.LayoutUnit(), 6 * rd.LayoutUnit()
}

// Arrange fits the captions to the control.
func (w *Dial) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)
	w.valueCaption.Fit(rd)
}

// Draw paints a graduated arc, a radial needle and the numeric readout.
func (w *Dial) Draw(rd *rasm.Renderer) {
	c := rd.WidgetState(&rd.Theme.Numslider, rasm.StateOf(w))
	x, y, r := w.geometry(rd)
	cx, cy, rad := float32(x), float32(y), float32(r)
	rd.R.Circle(cx, cy, rad*.78, 0, colors.RGBA(c.Inner))

	fraction := (w.Value - w.Vmin) / (w.Vmax - w.Vmin)

	for i := range 37 {
		t := float64(i) / 36
		sin, cos := math.Sincos((2*t - 1) * halfSweep)
		dx, dy := rad*float32(sin), -rad*float32(cos)
		col := c.Inner

		if t <= fraction {
			col = c.Item
		}

		length := float32(.9)
		if i%6 == 0 {
			length = .83
		}

		rd.R.Line(cx+length*dx, cy+length*dy, cx+dx, cy+dy, 2*rd.Scale(), colors.RGBA(col))
	}

	sin, cos := math.Sincos((2*fraction - 1) * halfSweep)
	dx, dy := rad*float32(sin), -rad*float32(cos)
	rd.R.Line(cx+.49*dx, cy+.49*dy, cx+.74*dx, cy+.74*dy, 3*rd.Scale(), colors.RGBA(c.Text))

	box := rasm.NodeRect(w)

	box.Max.Y -= min(w.H/3, rd.Unit())
	w.valueCaption.Plain(box, w.Display(), c.Text, rasm.AlignCenter, rd.Pad())

	box.Min.Y, box.Max.Y = box.Max.Y, w.Y+w.H
	w.caption.Plain(box, w.Label, c.Text, rasm.AlignCenter, rd.Pad())
}

// LabelValue returns the control's label.
func (w *Dial) LabelValue() string {
	return w.Label
}

// SetLabel sets the control's label.
func (w *Dial) SetLabel(s string) {
	w.Label = s
	w.Relayout()
	w.Invalidate()
}

func (w *Dial) geometry(rd *rasm.Renderer) (x, y, r float64) {
	h := w.H - min(w.H/3, rd.Unit())

	return float64(w.X + w.W/2), float64(w.Y + h/2), max(0, float64(min(w.W, h))/2-3*float64(rd.Scale()))
}
