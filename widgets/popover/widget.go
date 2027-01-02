// SPDX-License-Identifier: GPL-3.0-or-later

// Package popover provides buttons with floating content panels.
package popover

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Popover opens its first child in a floating panel.
type Popover struct {
	rasm.Base
	text.Text

	Icon    icons.Icon
	Content []rasm.Widget
	body    column.Column
}

// Init binds the popover at its final address.
func (n *Popover) Init() {
	if n.Widget() != nil {
		return
	}

	n.body.Content, n.Content = n.Content, nil
	n.body.GapUnits = 0.2
	rasm.InitBase(n)
	n.Text.Meta.SetDecorative()
}

// ChildCount includes the popup body and trigger caption.
func (*Popover) ChildCount() int {
	return 2
}

// Child returns the body or caption at its permanent address.
func (n *Popover) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &n.body
	case 1:
		return &n.Text
	}

	return nil
}

// Body is the node that holds a popover's children.
func Body(popover *Popover) *column.Column {
	if popover == nil {
		return nil
	}

	return &popover.body
}

// PopupBody identifies the only fixed child a panel can borrow.
func (n *Popover) PopupBody() *rasm.Base {
	return &n.body.Base
}

// IsCollapsed reports whether the body is stored behind the trigger.
func (n *Popover) IsCollapsed() bool {
	return n.body.Parent() == &n.Base
}

// Metadata marks the button as a popup owner.
func (*Popover) Metadata() rasm.Metadata {
	return rasm.Metadata{
		Name:     "popover",
		A11yRole: a11y.RoleButton,
		Flags:    rasm.FlagInteractive | rasm.FlagPopupOwner,
	}
}

// Layout reserves at least two units of width for the button.
func (n *Popover) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	unit := rd.LayoutUnit()
	iconWidth := image.IconWidth(rd, n.Icon, n.String)
	chrome := float32(2*rd.Pad() + rd.Unit())
	captionWidth, captionHeight := n.CaptionSize(rd)

	height = max(unit, captionHeight)

	return scalar.Ceil(max(captionWidth+iconWidth+chrome, 2*unit)), height
}

// Press toggles the popup containing the first child.
func (n *Popover) Press(e *input.Event) int {
	ctx := n.Ctx()
	if ctx == nil {
		return 0
	}

	if menu.OwnsPopup(&n.Base) {
		ctx.Popups.CloseAll()
	} else {
		ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &n.Base, Body: &n.body.Base}, n, nil)
	}

	return 1
}

// Hit targets the button because its body lives in a separate popup.
func (n *Popover) Hit(x, y int) *rasm.Base {
	return &n.Base
}

// DrawTree paints only the button, highlighting it while the popup is open.
func (n *Popover) DrawTree(rd *rasm.Renderer) {
	r := rasm.Pixels(n.X, n.Y, n.W, n.H)
	if !n.Visible() || !rd.ClipVisible(r) {
		return
	}

	st := rasm.StateOf(n)
	if menu.OwnsPopup(&n.Base) {
		st |= rasm.STSelect
	}

	w := rd.WidgetState(&rd.Theme.Menu, st)
	menu.DrawButton(rd, &w, &r, st, n.Corners)
	rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())

	defer rd.ClipPop()

	r = image.DrawIcon(rd, r, n.Icon, n.String, w.Text, rasm.AlphaOr(n, 1, 0.5))
	n.Paint(rd, r, n.String, w.Text, rasm.AlignLeft, rd.Pad())
}
