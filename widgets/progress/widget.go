// SPDX-License-Identifier: GPL-3.0-or-later

// Package progress displays fractional completion with an optional caption.
package progress

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Progress shows fractional completion with an optional caption.
type Progress struct {
	rasm.Base
	rasm.Caption
	rasm.FactorValue
}

// New creates a bar whose drawing clamps value to 0..1.
func New(value float64, o Opt) *Progress {
	n := &Progress{}
	rasm.InitBase(n, &n.Caption, &n.FactorValue)
	o.Apply(n)
	n.SetFactor(value)

	if o.Text != "" {
		n.SetText(o.Text)
	}

	return n
}

// ScalarValue exposes the displayed fraction to accessibility clients.
func (w *Progress) ScalarValue() float64 {
	return scalar.ClampD(w.Factor, 0, 1)
}

// Bounds reports the continuous unit interval used by the progress bar.
func (*Progress) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	return 0, 1, 0, true, true
}

// Measure returns a six-unit width and one-unit height.
func (*Progress) Measure(rd *rasm.Renderer) (float32, float32) {
	return 6 * rd.LayoutUnit(), rd.LayoutUnit()
}

// Draw fills the bar according to Factor and centers any text over it.
func (w *Progress) Draw(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	st := 0

	if !w.Enabled() {
		st = rasm.STDisabled
	}

	col := rd.WidgetState(&rd.Theme.Progress, st)
	rd.Control(&col).Progress(r, w.Corners, float32(w.Factor))

	if w.Text != "" {
		rd.TextIn(r, w.Text, col.Text, rasm.AlignCenter, false)
	}
}

// WidgetInfo exposes the bar as a progress indicator.
func (*Progress) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "progress", A11yRole: rasm.RoleProgress}
}
