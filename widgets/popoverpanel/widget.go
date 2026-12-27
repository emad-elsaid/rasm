// SPDX-License-Identifier: GPL-3.0-or-later

// Package popoverpanel hosts a borrowed popover body.
package popoverpanel

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/widgets/menu"
)

// PopoverPanel draws a popup around content borrowed from its owner.
type PopoverPanel struct {
	rasm.Base
	owner *rasm.Base
	body  *rasm.Base
	place rasm.PopupPlacement
}

// New temporarily transfers the body to a popup until Destroy restores its owner.
func New(owner *rasm.Base, body *rasm.Base) *PopoverPanel {
	p := &PopoverPanel{owner: owner, body: body}
	rasm.InitBase(p)
	p.place.Reset()

	p.Kids = []*rasm.Base{body}
	body.Parent = &p.Base

	return p
}

// WidgetInfo identifies a popup dialog with a borrowed body.
func (*PopoverPanel) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "popover_panel",
		A11yRole: a11y.RoleDialog,
		Flags:    rasm.ClsInteractive | rasm.ClsPopup,
		Caps:     rasm.CapBorrowedBody,
	}
}

// Placement returns the mutable anchor settings for the popover.
func (n *PopoverPanel) Placement() *rasm.PopupPlacement {
	return &n.place
}

// Measure reserves at least ten units of inner width for the borrowed body.
func (n *PopoverPanel) Measure(rd *rasm.Renderer) (width, height float32) {
	var bw, bh float32

	if len(n.Kids) > 0 {
		bw, bh = rasm.Natural(n.Kids[0], rd)
	}

	p := rd.LayoutPad()

	return max(bw, 10*rd.LayoutUnit()) + 2*p, bh + 2*p
}

// Arrange fits the borrowed body inside the popup padding.
func (n *PopoverPanel) Arrange(rd *rasm.Renderer) {
	p := rd.LayoutPad()

	if len(n.Kids) > 0 {
		r := n.LayoutRect
		rasm.Arrange(n.Kids[0], r.Xmin+p, r.Ymin+p, r.W()-2*p, r.H()-2*p, rd)
	}
}

// Hit targets the body first and falls back to the popup itself.
func (n *PopoverPanel) Hit(x, y int) *rasm.Base {
	if len(n.Kids) > 0 {
		if f := rasm.Hit(n.Kids[0], x, y); f != nil {
			return f
		}
	}

	return &n.Base
}

// Draw paints a rounded menu background behind the body.
func (n *PopoverPanel) Draw(rd *rasm.Renderer) {
	menu.DrawBackground(rd, n, rasm.NodeRect(n))
}

// Destroy restores the borrowed body's original parent.
func (n *PopoverPanel) Destroy() {
	if n.body != nil {
		n.body.Parent = n.owner // the body belongs to its owner (already detached)
	}
}
