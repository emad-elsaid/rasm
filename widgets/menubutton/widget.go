// SPDX-License-Identifier: GPL-3.0-or-later

// Package menubutton provides pulldown menu buttons.
package menubutton

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Menubutton owns a copy of the items for a pulldown menu.
type Menubutton struct {
	rasm.Base
	tooltip.Support
	text.Text

	Icon  icons.Icon
	Items []menu.Item

	history menu.RecentSearches
}

// Init binds the menubutton at its final address.
func (n *Menubutton) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n)
	n.Text.Meta.SetDecorative()

	n.Align = rasm.AlignCenter
	n.SetMenuItems(n.Items)
}

// ChildCount reports the number of inline controls.
func (*Menubutton) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (n *Menubutton) Child(i int) rasm.Widget {
	if i == 0 {
		return &n.Text
	}

	return nil
}

// Metadata identifies a pulldown button that owns a popup.
func (*Menubutton) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "menubutton",
		A11yRole: a11y.RoleButton,
		Flags:    rasm.ClsInteractive,
		Caps:     rasm.CapPopupOwner,
	}
}

// Press toggles the pulldown menu.
func (n *Menubutton) Press(e *input.Event) int {
	ctx := n.Ctx()
	if menu.OwnsPopup(&n.Base) {
		ctx.Popups.CloseAll()
	} else {
		n.open()
	}

	return 1
}

// PointerMove switches from an open sibling menu on hover.
func (n *Menubutton) PointerMove(e *input.Event) int {
	ctx := n.Ctx()
	if ctx == nil || ctx.Popups.Len() == 0 || menu.OwnsPopup(&n.Base) {
		return 0
	}

	owner := ctx.Popups.At(0).Parent()
	if owner != nil && rasm.Is[*Menubutton](owner) && owner.Parent() == n.Parent() {
		n.open()

		return 1
	}

	return 0
}

// Key opens the menu on Return or Space.
func (n *Menubutton) Key(e *input.Event) int {
	if input.KeysymIs(e.Keysym, "Return") || input.KeysymIs(e.Keysym, "space") {
		n.open()

		return 1
	}

	return 0
}

// Layout adds horizontal padding to the icon and text width.
func (n *Menubutton) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	width = n.Width(rd, n.String) + image.IconWidth(rd, n.Icon, n.String) + 2*rd.LayoutPad() + 0.4*rd.LayoutUnit()
	height = rd.LayoutUnit()

	if !rd.Probing() && !n.Text.Borrowed() {
		cw, ch := c.Clamp(width, height)
		pad := rd.LayoutPad()

		left := pad
		if !n.Icon.IsZero() {
			left += float32(image.LabelInset(rd))
		}

		rasm.Layout(&n.Text, rd, rasm.Tight(max(0, cw-left-pad), ch))
		rd.Position(&n.Text, left, 0)
	}

	return width, height
}

// Placed keeps the caption at the control's font scale.
func (n *Menubutton) Placed(rd *rasm.Renderer) {
	n.Meta.Overhang = 0
	if !n.Icon.IsZero() {
		n.Meta.Overhang = image.IconOverhang(rd, n.W, n.H)
	}

	if !n.Text.Borrowed() {
		n.Text.FontScale = n.FontScale
	}
}

// Draw highlights the label while hovered or open.
func (n *Menubutton) Draw(rd *rasm.Renderer) {
	r := rasm.Pixels(n.X, n.Y, n.W, n.H)
	open := menu.OwnsPopup(&n.Base)
	st := 0

	if open || n.Hovered() {
		st = rasm.STHover
	}

	w := rd.Theme.Pulldown
	if st != 0 {
		w.Inner, w.Text = w.InnerSel, w.TextSel
	} else {
		w.Inner.A, w.Outline.A = 0, 0
	}

	w = rd.ItemState(nil, w, st)
	if w.Inner.A != 0 || w.Outline.A != 0 {
		button.DrawBackground(rd, &w, r, st, rasm.CnrAll)
	}

	image.DrawIcon(rd, r, n.Icon, n.String, w.Text, rasm.AlphaOr(n, 1, 0.5))

	if w.Inner.A != 0 {
		rd.Background = w.Inner
	}

	rd.Foreground = w.Text
}

// SetMenuItems replaces the owned menu specification with a copy.
func (n *Menubutton) SetMenuItems(items []menu.Item) {
	n.Items = menu.CloneItems(items)
}

// Destroy releases the copied menu items.
func (n *Menubutton) Destroy() {
	n.Items = nil
}

func (n *Menubutton) open() {
	if ctx := n.Ctx(); ctx != nil {
		popup := menu.Menu{Items: n.Items, History: &n.history}
		popup.Open(ctx, n)
	}
}
