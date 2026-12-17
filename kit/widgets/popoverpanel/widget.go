// SPDX-License-Identifier: GPL-3.0-or-later

// Package popoverpanel hosts a borrowed popover body.
package popoverpanel

import "github.com/emad-elsaid/bui-go/kit"

// PopoverPanel draws a popup around content borrowed from its owner.
type PopoverPanel struct {
	kit.Base
	owner *kit.Base
	body  *kit.Base
	place kit.PopupPlacement
}

// New temporarily transfers the body to a popup until Destroy restores its owner.
func New(owner *kit.Base, body *kit.Base) *PopoverPanel {
	p := &PopoverPanel{owner: owner, body: body}
	kit.InitBase(p)
	p.place.Reset()
	p.Kids = []*kit.Base{body}
	body.Parent = &p.Base

	return p
}

// WidgetInfo identifies a popup dialog with a borrowed body.
func (*PopoverPanel) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "popover_panel",
		A11yRole: kit.RoleDialog,
		Flags:    kit.ClsInteractive | kit.ClsPopup,
		Caps:     kit.CapBorrowedBody,
	}
}

// Placement returns the mutable anchor settings for the popover.
func (n *PopoverPanel) Placement() *kit.PopupPlacement {
	return &n.place
}

func padding(n *PopoverPanel) int {
	return 2 * kit.IRound(0.2*float32(kit.RendererOf(n).Unit()))
}

// Measure reserves at least ten units of inner width for the borrowed body.
func (n *PopoverPanel) Measure(rd *kit.Renderer) (int, int) {
	bw, bh := 0, 0
	if len(n.Kids) > 0 {
		bw, bh = kit.Natural(n.Kids[0], rd)
	}
	p := padding(n)

	return max(bw, 10*kit.RendererOf(n).Unit()) + 2*p, bh + 2*p
}

// Arrange fits the borrowed body inside the popup padding.
func (n *PopoverPanel) Arrange(rd *kit.Renderer) {
	p := padding(n)
	if len(n.Kids) > 0 {
		kit.Arrange(n.Kids[0], n.X+p, n.Y+p, n.W-2*p, n.H-2*p, rd)
	}
}

// Hit targets the body first and falls back to the popup itself.
func (n *PopoverPanel) Hit(x, y int) *kit.Base {
	if len(n.Kids) > 0 {
		if f := kit.Hit(n.Kids[0], x, y); f != nil {
			return f
		}
	}

	return &n.Base
}

// Draw paints a rounded menu background behind the body.
func (n *PopoverPanel) Draw(rd *kit.Renderer) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	rd.WidgetMenuBack(r, kit.CnrAll)
}

// Destroy restores the borrowed body's original parent.
func (n *PopoverPanel) Destroy() {
	if n.body != nil {
		n.body.Parent = n.owner // the body belongs to its owner (already detached)
	}
}
