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
	Text string
	rasm.Base
	tooltip.Support
	caption text.Text
	Factor  float64
}

// Init binds the progress at its final address.
func (w *Progress) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)
	w.caption.Decorate()
}

// ChildCount reports the number of inline controls.
func (*Progress) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (w *Progress) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return nil
}

// DisplayText returns the caption over the bar.
func (w *Progress) DisplayText() string {
	return w.Text
}

// SetText replaces the caption over the bar.
func (w *Progress) SetText(s string) {
	w.Text = s
	w.Relayout()
	w.Invalidate()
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

// Measure returns a six-unit width and one-unit height.
func (*Progress) Measure(rd *rasm.Renderer) (width, height float32) {
	return 6 * rd.LayoutUnit(), rd.LayoutUnit()
}

// Arrange fits the caption to the control.
func (w *Progress) Arrange(rd *rasm.Renderer) {
	w.caption.Fit(rd)

	if w.ChildCount() == 1 && w.ChildBase(0) == &w.caption.Base {
		rasm.AllowScrollTranslation(w)
	}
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

	w.caption.Plain(r, w.Text, col.Text, rasm.AlignCenter, rd.Pad())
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
