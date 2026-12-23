// SPDX-License-Identifier: GPL-3.0-or-later

// Package slider provides filled numeric sliders.
package slider

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/number"
)

// Slider maps horizontal dragging to a fraction of the value range.
type Slider struct{ number.Number }

// New creates a slider with a fill proportional to its value.
func New(label string, value float64, o Opt) *Slider {
	w := &Slider{}

	w.Slider = true
	rasm.InitBase(w, &w.LabelText, &w.HoverIndex, &w.NumericRange)
	w.SetRange(0, 1)
	number.Opt(o).Configure(&w.Number, label, value)

	return w
}

// WidgetInfo exposes the numeric value as a slider.
func (*Slider) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:       "slider",
		A11yRole:   rasm.RoleSlider,
		Flags:      rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:       rasm.CapTabStop | rasm.CapNoIme,
		Cursor:     rasm.CursorEW,
		DragCursor: rasm.CursorNone,
	}
}
