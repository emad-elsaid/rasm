// The internal popover panel: the popup a popover opens, carrying its body.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import "github.com/emad-elsaid/bui-go/kit"

type pickerPopoverPanelData struct {
	owner, body *kit.Node
	place       kit.PopupPlacement
}

func pickerPopoverPad(n *kit.Node) int {
	return 2 * kit.IRound(0.2*float32(kit.RendererOf(n).Unit()))
}

func (w *popoverPanelWidget) Measure(rd *kit.Renderer) (int, int) {
	n := w.BaseWidget()
	bw, bh := 0, 0
	if len(n.Kids) > 0 {
		bw, bh = kit.Natural(n.Kids[0], rd)
	}
	p := pickerPopoverPad(n)
	return max(bw, 10*kit.RendererOf(n).Unit()) + 2*p, bh + 2*p
}

func (w *popoverPanelWidget) Arrange(rd *kit.Renderer) {
	n := w.BaseWidget()
	p := pickerPopoverPad(n)
	if len(n.Kids) > 0 {
		kit.Arrange(n.Kids[0], n.X+p, n.Y+p, n.W-2*p, n.H-2*p, rd)
	}
}

func (w *popoverPanelWidget) Hit(x, y int) *kit.Node {
	n := w.BaseWidget()
	if len(n.Kids) > 0 {
		if f := kit.Hit(n.Kids[0], x, y); f != nil {
			return f
		}
	}
	return n
}

func (w *popoverPanelWidget) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	r := kit.R(n.X, n.Y, n.W, n.H)
	rd.WidgetMenuBack(r, kit.CnrAll)
}

func (w *popoverPanelWidget) Destroy() {
	d := &w.data
	if d.body != nil {
		d.body.Parent = d.owner // the body belongs to its owner (already detached)
	}
}

func pickerPopoverPanelNew(owner, body *kit.Node) *kit.Node {
	w := &popoverPanelWidget{}
	p := kit.InitBase(w)
	d := &w.data
	d.owner, d.body = owner, body
	d.place.Reset()
	p.Kids = []*kit.Node{body}
	body.Parent = p
	return p
}

type popoverPanelWidget struct {
	kit.Base
	data pickerPopoverPanelData
}

func (*popoverPanelWidget) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "popover_panel", A11yRole: kit.RoleDialog, Flags: kit.ClsInteractive | kit.ClsPopup, Caps: kit.CapBorrowedBody}
}

func (w *popoverPanelWidget) Placement() *kit.PopupPlacement {
	return &w.data.place
}
