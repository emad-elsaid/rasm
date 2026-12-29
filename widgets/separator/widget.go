// SPDX-License-Identifier: GPL-3.0-or-later

// Package separator reserves space with an optional dividing line.
package separator

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
)

// Separator reserves space with an optional dividing line.
type Separator struct {
	rasm.Base

	Vertical, Line bool
	Factor         float64
}

// NoSpace requests a one-pixel separator instead of the default half unit.
const NoSpace = -1

// Init binds the separator at its final address.
func (w *Separator) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)

	switch w.Factor {
	case 0:
		w.Factor = 0.5
	case NoSpace:
		w.Factor = 0
	}
}

// WidgetInfo returns the separator widget's class metadata.
func (*Separator) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "separator"}
}

// SetFactor sets the separator thickness in layout units.
func (w *Separator) SetFactor(f float64) {
	w.Factor = f
	w.Relayout()
	w.Invalidate()
}

// LayoutWidget reserves thickness perpendicular to the divider.
func (w *Separator) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(w)

		return 0, 0
	}

	size := max(1, float32(w.Factor)*rd.LayoutUnit())
	if w.Vertical {
		return size, 0
	}

	return 0, size
}

// Draw paints a centered line when Line is enabled.
func (w *Separator) Draw(rd *rasm.Renderer) {
	n := w.BaseWidget()
	if !w.Line {
		return
	}

	rect := rasm.NodeRect(n)
	color := colors.RGBAAlpha(rd.ThemeSnapshot().Text, 0.15)

	if w.Vertical {
		rd.FillF(float32(rect.Min.X)+float32(rect.Dx()/2), float32(rect.Min.Y), 1, float32(rect.Dy()), color)
	} else {
		rd.FillF(float32(rect.Min.X), float32(rect.Min.Y)+float32(rect.Dy()/2), float32(rect.Dx()), 1, color)
	}
}

// SetLine controls whether a separator draws a line or only adds space.
func (w *Separator) SetLine(on bool) {
	n := &w.Base
	n.UpdateStyle(&w.Line, on, false)
}
