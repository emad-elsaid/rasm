// SPDX-License-Identifier: GPL-3.0-or-later

// Package menubutton provides pulldown menu buttons.
package menubutton

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/internal/picker"
	"github.com/emad-elsaid/rasm/widgets/menu"
)

// Menubutton owns a copy of the items for a pulldown menu.
type Menubutton struct {
	rasm.Base
	rasm.Caption
	rasm.LeadingIcon

	items   []rasm.MenuItem
	history menu.RecentSearches
}

// New is a header pulldown (File, Edit, ...).
func New(text string, items []menu.Item, opt Opt) *Menubutton {
	button := &Menubutton{}
	rasm.InitBase(button, &button.Caption, &button.LeadingIcon)
	opt.Apply(button)
	button.SetText(text)

	if !opt.Icon.IsZero() {
		button.SetIcon(opt.Icon)
	}

	button.SetMenuItems(items)

	return button
}

// WidgetInfo identifies a pulldown button that owns a popup.
func (*Menubutton) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "menubutton",
		A11yRole: rasm.RoleButton,
		Flags:    rasm.ClsInteractive,
		Caps:     rasm.CapPopupOwner,
	}
}

// Press toggles the pulldown menu.
func (n *Menubutton) Press(e *rasm.InputEvent) int {
	ctx := n.Ctx()
	if picker.OwnsPopup(&n.Base) {
		ctx.ClosePopups()
	} else {
		n.open()
	}

	return 1
}

// PointerMove switches from an open sibling menu on hover.
func (n *Menubutton) PointerMove(e *rasm.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil || len(ctx.Popups) == 0 || picker.OwnsPopup(&n.Base) {
		return 0
	}

	owner := ctx.Popups[0].Parent
	if owner != nil && rasm.Is[*Menubutton](owner) && owner.Parent == n.Parent {
		n.open()

		return 1
	}

	return 0
}

// Key opens the menu on Return or Space.
func (n *Menubutton) Key(e *rasm.InputEvent) int {
	if rasm.KeysymIs(e.Keysym, "Return") || rasm.KeysymIs(e.Keysym, "space") {
		n.open()

		return 1
	}

	return 0
}

// Measure adds horizontal padding to the icon and text width.
func (n *Menubutton) Measure(rd *rasm.Renderer) (int, int) {
	r := rasm.RendererOf(n)
	width := rd.ContentWidth(n.Text, n.Icon, false) + 2*float32(r.Pad()) + 0.4*float32(r.Unit())

	return int(width), r.Unit()
}

// Draw highlights the label while hovered or open.
func (n *Menubutton) Draw(rd *rasm.Renderer) {
	r := rasm.R(n.X, n.Y, n.W, n.H)
	open := picker.OwnsPopup(&n.Base)
	st := 0

	if open || n.Hovered() {
		st = rasm.STHover
	}

	w := rd.Theme.Pulldown
	if st != 0 {
		w.Inner, w.Text = w.InnerSel, w.TextSel
	} else {
		w.Inner[3], w.Outline[3] = 0, 0
	}

	w = rd.ItemState(nil, w, st)
	if w.Inner[3] != 0 || w.Outline[3] != 0 {
		rd.WidgetBut(&w, r, st, rasm.CnrAll)
	}

	rd.TextIcon(r, n.Text, n.Icon, w.Text, rasm.AlignCenter, n.Enabled())
}

// SetMenuItems replaces the owned menu specification with a copy.
func (w *Menubutton) SetMenuItems(items []menu.Item) {
	rasm.MenuSpecFree(w.items)

	w.items = menu.Spec(items)
}

// Destroy releases the copied menu items.
func (w *Menubutton) Destroy() {
	rasm.MenuSpecFree(w.items)

	w.items = nil
}

func (n *Menubutton) open() {
	if ctx := n.Ctx(); ctx != nil {
		menu.OpenMenu(ctx, n, n.items, menu.Opt{History: &n.history}, 0, 0)
	}
}
