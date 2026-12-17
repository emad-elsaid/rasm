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

// Measure reserves at least ten units of inner width for the borrowed body.
func (w *popoverPanelWidget) Measure(rd *kit.Renderer) (int, int) {
	n := w.BaseWidget()
	bw, bh := 0, 0
	if len(n.Kids) > 0 {
		bw, bh = kit.Natural(n.Kids[0], rd)
	}
	p := pickerPopoverPad(n)

	return max(bw, 10*kit.RendererOf(n).Unit()) + 2*p, bh + 2*p
}

// Arrange fits the borrowed body inside the popup padding.
func (w *popoverPanelWidget) Arrange(rd *kit.Renderer) {
	n := w.BaseWidget()
	p := pickerPopoverPad(n)
	if len(n.Kids) > 0 {
		kit.Arrange(n.Kids[0], n.X+p, n.Y+p, n.W-2*p, n.H-2*p, rd)
	}
}

// Hit targets the body first and falls back to the popup itself.
func (w *popoverPanelWidget) Hit(x, y int) *kit.Node {
	n := w.BaseWidget()
	if len(n.Kids) > 0 {
		if f := kit.Hit(n.Kids[0], x, y); f != nil {
			return f
		}
	}

	return n
}

// Draw paints a rounded menu background behind the body.
func (w *popoverPanelWidget) Draw(rd *kit.Renderer) {
	n := w.BaseWidget()
	r := kit.R(n.X, n.Y, n.W, n.H)
	rd.WidgetMenuBack(r, kit.CnrAll)
}

// Destroy restores the borrowed body's original parent.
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

// WidgetInfo identifies a popup dialog with a borrowed body.
func (*popoverPanelWidget) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "popover_panel",
		A11yRole: kit.RoleDialog,
		Flags:    kit.ClsInteractive | kit.ClsPopup,
		Caps:     kit.CapBorrowedBody,
	}
}

// Placement returns the mutable anchor settings for the popover.
func (w *popoverPanelWidget) Placement() *kit.PopupPlacement {
	return &w.data.place
}
