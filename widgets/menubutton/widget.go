// SPDX-License-Identifier: GPL-3.0-or-later

// Package menubutton provides pulldown menu buttons.
package menubutton

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Menubutton owns a copy of the items for a pulldown menu.
type Menubutton struct {
	Items []menu.Item
	Text  string
	rasm.Base
	tooltip.Support
	caption text.Text
	Icon    icons.Icon

	history menu.RecentSearches
}

// Init binds the menubutton at its final address.
func (n *Menubutton) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n)
	n.caption.Decorate()
	n.SetMenuItems(n.Items)
}

// ChildCount reports the number of inline controls.
func (*Menubutton) ChildCount() int {
	return 1
}

// Child returns the inline control at index i.
func (n *Menubutton) Child(i int) rasm.Widget {
	if i == 0 {
		return &n.caption
	}

	return nil
}

// DisplayText returns the pulldown caption.
func (n *Menubutton) DisplayText() string {
	return n.Text
}

// SetText replaces the pulldown caption and requests layout.
func (n *Menubutton) SetText(s string) {
	n.Text = s
	n.Relayout()
	n.Invalidate()
}

// SetIcon selects the leading icon.
func (n *Menubutton) SetIcon(icon icons.Icon) {
	n.Icon = icon
	n.Relayout()
	n.Invalidate()
}

// WidgetInfo identifies a pulldown button that owns a popup.
func (*Menubutton) WidgetInfo() rasm.Metadata {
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

// Measure adds horizontal padding to the icon and text width.
func (n *Menubutton) Measure(rd *rasm.Renderer) (width, height float32) {
	width = text.Width(rd, n.Text, n.Icon) + 2*rd.LayoutPad() + 0.4*rd.LayoutUnit()

	return width, rd.LayoutUnit()
}

// Arrange fits the caption to the control.
func (n *Menubutton) Arrange(rd *rasm.Renderer) {
	n.caption.Fit(rd)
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
		w.Inner[3], w.Outline[3] = 0, 0
	}

	w = rd.ItemState(nil, w, st)
	if w.Inner[3] != 0 || w.Outline[3] != 0 {
		button.DrawBackground(rd, &w, r, st, rasm.CnrAll)
	}

	n.caption.Present(r, n.Text, n.Icon, w.Text, rasm.AlignCenter)
}

// SetMenuItems replaces the owned menu specification with a copy.
func (n *Menubutton) SetMenuItems(items []menu.Item) {
	n.Items = copyItems(items)
}

// Destroy releases the copied menu items.
func (n *Menubutton) Destroy() {
	n.Items = nil
}

func (n *Menubutton) open() {
	if ctx := n.Ctx(); ctx != nil {
		menu.OpenMenu(ctx, n, &menu.Menu{Items: menu.Spec(n.Items), History: &n.history}, 0, 0)
	}
}

func copyItems(items []menu.Item) []menu.Item {
	out := slices.Clone(items)
	for i := range out {
		out[i].Sub = copyItems(out[i].Sub)
		if checked := out[i].Checked; checked != nil {
			out[i].Checked = new(*checked)
		}
	}

	return out
}
