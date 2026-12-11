// The progress bar. Faithful port of kit_widgets.c's progress section.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import "github.com/emad-elsaid/bui-go/kit"

func progressMeasure(rd *kit.Renderer, n *kit.Node) (int, int) { return 6 * kit.Unit(), kit.Unit() }

func progressDraw(rd *kit.Renderer, n *kit.Node) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	st := 0
	if !n.Enabled() {
		st = kit.STDisabled
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Progress, st)
	rd.WidgetProgress(&w, r, n.Corners, float32(n.Factor))
	if n.Text != "" {
		rd.TextIn(r, n.Text, w.Text, kit.AlignCenter, false)
	}
}

// progressBehaviour is the progress class.
type progressBehaviour struct{}

func (progressBehaviour) ClassName() string { return "progress" }
func (progressBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return progressMeasure(rd, n)
}
func (progressBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { progressDraw(rd, n) }

func init() {
	kit.RegisterClass(kit.NewClass(progressBehaviour{}, kit.ClassMeta{Name: "progress", A11yRole: kit.RoleProgress}))
}
