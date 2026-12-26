// SPDX-License-Identifier: GPL-3.0-or-later

// Package separator reserves space with an optional dividing line.
package separator

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
)

// Separator reserves space with an optional dividing line.
type Separator struct {
	Vertical, Line bool
	Factor         float64
	rasm.Base
}

// New creates vertical space, optionally with a line.
func New(o Opt) *Separator {
	n := &Separator{Factor: 0.5}
	rasm.InitBase(n)
	o.Apply(n)

	if o.Factor != nil {
		n.SetFactor(*o.Factor)
	}

	if o.Line {
		n.SetLine(true)
	}

	return n
}

// WidgetInfo returns the separator widget's class metadata.
func (*Separator) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "separator"}
}

// FactorAmount returns the separator thickness in layout units.
func (w *Separator) FactorAmount() float64 {
	return w.Factor
}

// SetFactor sets the separator thickness in layout units.
func (w *Separator) SetFactor(f float64) {
	w.Factor = f
	w.Relayout()
	w.Invalidate()
}

// Measure reserves thickness perpendicular to the divider.
func (w *Separator) Measure(rd *rasm.Renderer) (float32, float32) {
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
func (v *Separator) SetLine(on bool) {
	n := &v.Base
	n.UpdateStyle(&v.Line, on, false)
}
