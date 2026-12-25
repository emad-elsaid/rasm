// SPDX-License-Identifier: GPL-3.0-or-later

// Package menubutton provides pulldown menu buttons.
package menubutton

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/textline"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Menubutton owns a copy of the items for a pulldown menu.
type Menubutton struct {
	rasm.Base
	tooltip.Support
	caption *label.Label
	textline.Caption
	label.LeadingIcon

	items   []rasm.MenuItem
	history menu.RecentSearches
}

// New is a header pulldown (File, Edit, ...).
func New(text string, items []menu.Item, opt Opt) *Menubutton {
	button := &Menubutton{}
	rasm.InitBase(button, &button.Caption, &button.LeadingIcon)

	button.caption = label.New("", label.Opt{CaptionOf: &button.Base})
	opt.Apply(button)
	button.SetTooltip(opt.Tooltip)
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

	owner := ctx.Popups.At(0).Parent
	if owner != nil && rasm.Is[*Menubutton](owner) && owner.Parent == n.Parent {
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
func (n *Menubutton) Measure(rd *rasm.Renderer) (float32, float32) {
	width := label.Width(rd, n.Text, n.Icon) + 2*rd.LayoutPad() + 0.4*rd.LayoutUnit()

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
func (w *Menubutton) SetMenuItems(items []menu.Item) {
	w.items = menu.Spec(items)
}

// Destroy releases the copied menu items.
func (w *Menubutton) Destroy() {
	w.items = nil
}

func (n *Menubutton) open() {
	if ctx := n.Ctx(); ctx != nil {
		menu.OpenMenu(ctx, n, n.items, menu.Opt{History: &n.history}, 0, 0)
	}
}
