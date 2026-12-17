// SPDX-License-Identifier: GPL-3.0-or-later

// Package slider provides filled numeric sliders.
package slider

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
)

// Slider maps horizontal dragging to a fraction of the value range.
type Slider struct{ number.Number }

// New creates a slider with a fill proportional to its value.
func New(label string, value float64, o Opt) *Slider {
	w := &Slider{}
	kit.InitBase(w, &w.LabelText, &w.HoverIndex, &w.NumericRange)
	w.SetRange(0, 1)
	number.Opt(o).Configure(&w.Number, label, value)

	return w
}

// WidgetInfo exposes the numeric value as a slider.
func (*Slider) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:       "slider",
		A11yRole:   kit.RoleSlider,
		Flags:      kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
		Caps:       kit.CapTabStop | kit.CapNoIme,
		Cursor:     kit.CursorEW,
		DragCursor: kit.CursorNone,
	}
}
