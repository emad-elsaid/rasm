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
	rasm.Container

	Owner *rasm.Base
	Body  *rasm.Base
	place rasm.PopupPlacement
}

// Init binds the popoverpanel at its final address.
func (n *PopoverPanel) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n, n.Component())
	n.place.Reset()
}

// BorrowedBody selects the body only for its intended anchor.
func (n *PopoverPanel) BorrowedBody(anchor *rasm.Base) *rasm.Base {
	if anchor != n.Owner {
		return nil
	}

	return n.Body
}

// Accept reserves the panel's only child slot for its body.
func (n *PopoverPanel) Accept(child *rasm.Base) bool {
	return n.Owner == nil && child == n.Body && child.Parent() == nil && n.ChildCount() == 0
}

// Metadata identifies a popup dialog with a borrowed body.
func (*PopoverPanel) Metadata() rasm.Metadata {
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

// Layout reserves at least ten units of inner width for the borrowed body.
func (n *PopoverPanel) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	p := rd.LayoutPad()
	minWidth := 10 * rd.LayoutUnit()

	body := n.ChildBase(0)
	if body == nil || body.Parent() != &n.Base {
		return minWidth + 2*p, 2 * p
	}

	if c.MinWidth != c.MaxWidth {
		bw, bh := rasm.NaturalAtWidth(body, rd, max(0, c.MaxWidth-2*p))

		return max(bw, minWidth) + 2*p, bh + 2*p
	}

	c.MaxWidth = max(0, c.MaxWidth-2*p)
	c.MinWidth = c.MaxWidth
	c.MinHeight = max(0, c.MinHeight-2*p)
	c.MaxHeight = max(0, c.MaxHeight-2*p)

	bw, bh := rasm.Layout(body, rd, c)
	rd.Position(body, p, p)

	return bw + 2*p, bh + 2*p
}

// Hit targets the body first and falls back to the popup itself.
func (n *PopoverPanel) Hit(x, y int) *rasm.Base {
	if body := n.ChildBase(0); body != nil && body.Parent() == &n.Base {
		if f := rasm.Hit(body, x, y); f != nil {
			return f
		}
	}

	return &n.Base
}

// Draw paints a rounded menu background behind the body.
func (n *PopoverPanel) Draw(rd *rasm.Renderer) {
	menu.DrawBackground(rd, n, rasm.NodeRect(n))
}
