// SPDX-License-Identifier: GPL-3.0-or-later

// Package slider provides filled numeric sliders.
package slider

import (
	"math"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/number"
)

// Slider maps horizontal dragging to a fraction of the value range.
type Slider struct {
	rasm.Base
	tooltip.Support
	caption, valueCaption *label.Label
	number.Field
}

// New creates a slider with a fill proportional to its value.
func New(title string, value float64, o Opt) *Slider {
	w := &Slider{}

	rasm.InitBase(w, &w.LabelText, &w.NumericRange)
	w.SetTooltip(o.Tooltip)

	w.caption = label.New("", label.Opt{CaptionOf: &w.Base})
	w.valueCaption = label.New("", label.Opt{CaptionOf: &w.Base})
	w.SetRange(0, 1)

	if o.Step == nil && !o.Integer {
		o.Step = new(0.01)
	}

	number.Opt(o).Configure(&w.Field, title, value)

	return w
}

// WidgetInfo exposes the numeric value as a slider.
func (*Slider) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:       "slider",
		A11yRole:   rasm.RoleSlider,
		Flags:      rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:       rasm.CapTabStop | rasm.CapNoIme,
		Cursor:     input.CursorEW,
		DragCursor: input.CursorNone,
	}
}

// Snap uses the full slider range for Ctrl snapping.
func (w *Slider) Snap(v float64, mods int) float64 {
	span := w.Vmax - w.Vmin
	if w.Integer || mods&input.Shift == 0 {
		return w.SnapRange(v, mods, span)
	}

	switch {
	case mods&input.Ctrl == 0 || v == w.Vmin || v == w.Vmax:
		return v
	case span < 2.10:
		return math.Round(v*100) * 0.01
	case span < 21:
		return math.Round(v*10) * 0.1
	default:
		return math.Round(v)
	}
}

// Release opens the editor on a click.
func (w *Slider) Release(e *input.Event) int {
	if w.EndDrag(e) {
		w.Activate()
	}

	return 1
}

// Drag maps movement across the track to a change in value.
func (w *Slider) Drag(e *input.Event) int {
	if !w.BeginDrag(e) {
		return 1
	}

	w.ApplyDrag(e, w.dragValue(float64(e.X), e.Mods))

	return 1
}

// Arrange fits the captions to the control.
func (w *Slider) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)
	w.valueCaption.Fit(rd)
}

// Draw paints the current value as a filled track or an inline editor.
func (w *Slider) Draw(rd *rasm.Renderer) {
	if w.Edit != nil {
		w.caption.Clear()
		w.valueCaption.Clear()
		w.DrawEditing(rd)

		return
	}

	r := rasm.NodeRect(w)
	st := rasm.StateOf(w)
	colors := rd.WidgetState(&rd.Theme.Numslider, st)
	timing := rd.Theme.Motion.Color

	if w.TakeScrub() {
		timing = theme.Transition{}
	}

	factor := rd.Tween("fill", w.fraction(w.Value), timing)
	rd.Control(&colors).Slider(&r, st, w.Corners, factor)
	label.Pair(rd, r, w.caption, w.valueCaption, w.Label, w.Display(), colors.Text)
}

// The slider tracks pointer motion across its width at 1/20 speed with Shift.
func (w *Slider) dragValue(mx float64, mods int) float64 {
	width := float64(max(1, w.W))
	fac := 1.0

	if mods&input.Shift != 0 {
		fac = 0.05
	}

	x, start := w.DragOrigin()
	f := scalar.ClampD((mx-x)*fac/width+float64(w.fraction(start)), 0, 1)
	t := w.Vmin + f*(w.Vmax-w.Vmin)

	if w.Integer {
		t = math.Round(t)
	}

	return w.Snap(t, mods)
}

func (w *Slider) fraction(value float64) float32 {
	span := w.Vmax - w.Vmin
	if span == 0 {
		return 0
	}

	return float32((value - w.Vmin) / span)
}
