// SPDX-License-Identifier: GPL-3.0-or-later

// Package progress displays fractional completion with an optional caption.
package progress

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Progress shows fractional completion with an optional caption.
type Progress struct {
	rasm.Base
	tooltip.Support
	text.Text

	Factor float64
}

// Init binds the progress at its final address.
func (w *Progress) Init() {
	rasm.InitBase(w)
	w.Decorate()
}

// ChildCount reports the number of inline controls.
func (*Progress) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *Progress) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.Text
	}

	return nil
}

// SetFactor updates the completion fraction.
func (w *Progress) SetFactor(f float64) {
	w.Factor = f
	w.Relayout()
	w.Invalidate()
}

// ScalarValue exposes the displayed fraction to accessibility clients.
func (w *Progress) ScalarValue() float64 {
	return scalar.Clamp(w.Factor, 0, 1)
}

// Bounds reports the continuous unit interval used by the progress bar.
func (*Progress) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	return 0, 1, 0, true, true
}

// LayoutWidget returns a six-unit width and one-unit height.
func (w *Progress) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		w.Fit(rd)
		rasm.AllowScrollTranslation(w)

		return 0, 0
	}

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
	DrawBar(rd, &col, r, w.Corners, float32(w.Factor))

	w.PresentPadded(r, col.Text, rasm.AlignCenter, rd.Pad())
}

// WidgetInfo exposes the bar as a progress indicator.
func (*Progress) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "progress", A11yRole: a11y.RoleProgress}
}

// DrawBar fills a fraction of a rounded track.
func DrawBar(rd *rasm.Renderer, w *theme.WCol, rect image.Rectangle, corners int, factor float32) {
	width := scalar.Clamp(factor, 0, 1) * float32(rect.Dx())
	bar := rect

	bar.Max.X = rect.Min.X + int(max(width, rd.WidgetRadius(w)))
	rd.Box(rect, corners, w)

	fill := *w
	copy(fill.Inner[:3], fill.Item[:3])
	rd.Box(bar, corners, &fill)
}
