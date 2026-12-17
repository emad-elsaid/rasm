// The progress bar. Faithful port of kit_widgets.c's progress section.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import "github.com/emad-elsaid/bui-go/kit"

// Progress shows fractional completion with an optional caption.
type Progress struct {
	kit.Base
	kit.Caption
	kit.FactorValue
}

// ScalarValue exposes the displayed fraction to accessibility clients.
func (w *Progress) ScalarValue() float64 {
	return kit.ClampD(w.Factor, 0, 1)
}

// Bounds reports the continuous unit interval used by the progress bar.
func (*Progress) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	return 0, 1, 0, true, true
}

// Measure returns a six-unit width and one-unit height.
func (*Progress) Measure(rd *kit.Renderer) (int, int) {
	return 6 * rd.Unit(), rd.Unit()
}

// Draw fills the bar according to Factor and centers any text over it.
func (w *Progress) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(w)
	st := 0
	if !w.Enabled() {
		st = kit.STDisabled
	}
	col := kit.WidgetState(&rd.Theme.Progress, st)
	rd.WidgetProgress(&col, r, w.Corners, float32(w.Factor))
	if w.Text != "" {
		rd.TextIn(r, w.Text, col.Text, kit.AlignCenter, false)
	}
}

// WidgetInfo exposes the bar as a progress indicator.
func (*Progress) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "progress", A11yRole: kit.RoleProgress}
}
