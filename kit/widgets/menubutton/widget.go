// SPDX-License-Identifier: GPL-3.0-or-later

// Package menubutton provides pulldown menu buttons.
package menubutton

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/picker"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
)

// Menubutton owns a copy of the items for a pulldown menu.
type Menubutton struct {
	kit.Base
	kit.Caption
	kit.LeadingIcon

	items []kit.MenuItem
}

// New is a header pulldown (File, Edit, ...).
func New(text string, items []menu.MenuItem, opt Opt) *Menubutton {
	button := &Menubutton{}
	kit.InitBase(button, &button.Caption, &button.LeadingIcon)
	opt.Apply(button)
	button.SetText(text)
	if opt.Icon != "" {
		button.SetIconName(opt.Icon)
	}
	button.SetMenuItems(items)

	return button
}

// WidgetInfo identifies a pulldown button that owns a popup.
func (*Menubutton) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "menubutton",
		A11yRole: kit.RoleButton,
		Flags:    kit.ClsInteractive,
		Caps:     kit.CapPopupOwner,
	}
}

// Press toggles the pulldown menu.
func (n *Menubutton) Press(e *kit.InputEvent) int {
	ctx := n.Ctx()
	if picker.OwnsPopup(&n.Base) {
		ctx.ClosePopups()
	} else {
		n.open()
	}

	return 1
}

// PointerMove switches from an open sibling menu on hover.
func (n *Menubutton) PointerMove(e *kit.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil || len(ctx.Popups) == 0 || picker.OwnsPopup(&n.Base) {
		return 0
	}
	owner := ctx.Popups[0].Parent
	if owner != nil && kit.Is[*Menubutton](owner) && owner.Parent == n.Parent {
		n.open()

		return 1
	}

	return 0
}

// Key opens the menu on Return or Space.
func (n *Menubutton) Key(e *kit.InputEvent) int {
	if kit.KeysymIs(e.Keysym, "Return") || kit.KeysymIs(e.Keysym, "space") {
		n.open()

		return 1
	}

	return 0
}

// Measure adds horizontal padding to the icon and text width.
func (n *Menubutton) Measure(rd *kit.Renderer) (int, int) {
	r := kit.RendererOf(n)
	width := rd.ContentWidth(n.Text, n.Icon, false) + 2*float32(r.Pad()) + 0.4*float32(r.Unit())

	return int(width), r.Unit()
}

// Draw highlights the label while hovered or open.
func (n *Menubutton) Draw(rd *kit.Renderer) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	open := picker.OwnsPopup(&n.Base)
	st := 0
	if open || n.Hovered() {
		st = kit.STHover
	}
	w := rd.Theme.Pulldown
	rd.WidgetPulldownbut(&w, r, st, kit.CnrAll)
	color := w.Text
	if open || st&kit.STHover != 0 {
		color = w.TextSel
	}
	rd.TextIcon(r, n.Text, n.Icon, color, kit.AlignCenter, n.Enabled())
}

// SetMenuItems replaces the owned menu specification with a copy.
func (w *Menubutton) SetMenuItems(items []menu.MenuItem) {
	kit.MenuSpecFree(w.items)
	w.items = menu.Spec(items)
}

// Destroy releases the copied menu items.
func (w *Menubutton) Destroy() {
	kit.MenuSpecFree(w.items)
	w.items = nil
}

func (n *Menubutton) open() {
	if ctx := n.Ctx(); ctx != nil {
		picker.OpenMenu(ctx, &n.Base, n.items, "", "", 0, 0)
	}
}
