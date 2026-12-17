// The internal popover panel: the popup a popover opens, carrying its body.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import "github.com/emad-elsaid/bui-go/kit"

func pickerPopoverPad(n *popoverPanelWidget) int {
	return 2 * kit.IRound(0.2*float32(kit.RendererOf(n).Unit()))
}

// Measure reserves at least ten units of inner width for the borrowed body.
func (n *popoverPanelWidget) Measure(rd *kit.Renderer) (int, int) {
	bw, bh := 0, 0
	if len(n.Kids) > 0 {
		bw, bh = kit.Natural(n.Kids[0], rd)
	}
	p := pickerPopoverPad(n)

	return max(bw, 10*kit.RendererOf(n).Unit()) + 2*p, bh + 2*p
}

// Arrange fits the borrowed body inside the popup padding.
func (n *popoverPanelWidget) Arrange(rd *kit.Renderer) {
	p := pickerPopoverPad(n)
	if len(n.Kids) > 0 {
		kit.Arrange(n.Kids[0], n.X+p, n.Y+p, n.W-2*p, n.H-2*p, rd)
	}
}

// Hit targets the body first and falls back to the popup itself.
func (n *popoverPanelWidget) Hit(x, y int) *kit.Base {
	if len(n.Kids) > 0 {
		if f := kit.Hit(n.Kids[0], x, y); f != nil {
			return f
		}
	}

	return &n.Base
}

// Draw paints a rounded menu background behind the body.
func (n *popoverPanelWidget) Draw(rd *kit.Renderer) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	rd.WidgetMenuBack(r, kit.CnrAll)
}

// Destroy restores the borrowed body's original parent.
func (n *popoverPanelWidget) Destroy() {
	if n.body != nil {
		n.body.Parent = &n.owner.Base // the body belongs to its owner (already detached)
	}
}

func pickerPopoverPanelNew(owner *Popover, body *kit.Base) *popoverPanelWidget {
	p := &popoverPanelWidget{owner: owner, body: body}
	kit.InitBase(p)
	p.place.Reset()
	p.Kids = []*kit.Base{body}
	body.Parent = &p.Base

	return p
}

type popoverPanelWidget struct {
	kit.Base
	owner *Popover
	body  *kit.Base
	place kit.PopupPlacement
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
func (n *popoverPanelWidget) Placement() *kit.PopupPlacement {
	return &n.place
}
