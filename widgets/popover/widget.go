// SPDX-License-Identifier: GPL-3.0-or-later

// Package popover provides buttons with floating content panels.
package popover

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Popover opens its first child in a floating panel.
type Popover struct {
	Content []rasm.Widget
	Text    string
	rasm.Base
	Icon    icons.Icon
	body    column.Column
	caption text.Text
}

// Init binds the popover at its final address.
func (n *Popover) Init() {
	if n.Widget() != nil {
		return
	}

	n.body.Content, n.Content = n.Content, nil
	n.body.GapUnits = 0.2
	rasm.InitBase(n)
	n.caption.Decorate()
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
		return &n.caption
	}

	return nil
}

// DisplayText returns the trigger caption.
func (n *Popover) DisplayText() string {
	return n.Text
}

// SetText replaces the trigger caption and requests layout.
func (n *Popover) SetText(s string) {
	n.Text = s
	n.Relayout()
	n.Invalidate()
}

// SetIcon selects the leading icon.
func (n *Popover) SetIcon(icon icons.Icon) {
	n.Icon = icon
	n.Relayout()
	n.Invalidate()
}

// Body is the node that holds a popover's children.
func Body(popover *Popover) *column.Column {
	if popover == nil {
		return nil
	}

	return &popover.body
}

// WidgetInfo marks the button as a popup owner.
func (*Popover) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "popover",
		A11yRole: a11y.RoleButton,
		Flags:    rasm.ClsInteractive,
		Caps:     rasm.CapPopupOwner,
	}
}

// Measure reserves at least two units of width for the button.
func (n *Popover) Measure(rd *rasm.Renderer) (width, height float32) {
	unit := rd.LayoutUnit()

	return max(text.Width(rd, n.Text, n.Icon)+2*unit, 2*unit), unit
}

// Arrange fits the caption to the trigger.
func (n *Popover) Arrange(rd *rasm.Renderer) {
	n.caption.Fit(rd)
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
	n.caption.Present(r, n.Text, n.Icon, w.Text, rasm.AlignLeft)
	rasm.DrawTree(&n.caption, rd)
}
