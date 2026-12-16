// The progress bar. Faithful port of kit_widgets.c's progress section.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import "github.com/emad-elsaid/bui-go/kit"

func (*Progress) Measure(rd *kit.Renderer) (int, int) {
	return 6 * rd.Unit(), rd.Unit()
}

func (w *Progress) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	r := kit.R(n.X, n.Y, n.W, n.H)
	st := 0
	if !n.Enabled() {
		st = kit.STDisabled
	}
	var col kit.WCol
	kit.WidgetState(&col, &rd.Theme.Progress, st)
	rd.WidgetProgress(&col, r, n.Corners, float32(n.Factor))
	if n.Text != "" {
		rd.TextIn(r, n.Text, col.Text, kit.AlignCenter, false)
	}
}

type Progress struct{ kit.Base }

func (*Progress) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "progress", A11yRole: kit.RoleProgress}
}
