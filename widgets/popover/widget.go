// SPDX-License-Identifier: GPL-3.0-or-later

// Package popover provides buttons with floating content panels.
package popover

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
)

// Popover opens its first child in a floating panel.
type Popover struct {
	rasm.Base
	rasm.Caption
	rasm.LeadingIcon
}

// New opens a panel containing the supplied children.
func New(text string, opt Opt, children ...rasm.Widget) *Popover {
	n := &Popover{}
	rasm.InitBase(n, &n.Caption, &n.LeadingIcon)

	body := column.New(column.Opt{})

	body.Spacing = scalar.IRound(0.2 * float32(rasm.RendererOf(n).Unit()))
	n.Add(body)
	opt.Apply(n)
	n.SetText(text)

	if !opt.Icon.IsZero() {
		n.SetIcon(opt.Icon)
	}

	for _, c := range children {
		if c != nil {
			body.Add(c)
		}
	}

	return n
}

// Body is the node that holds a popover's children.
func Body(popover *Popover) *column.Column {
	if popover == nil || len(popover.Kids) == 0 {
		return nil
	}

	return rasm.As[*column.Column](popover.Kids[0])
}

// WidgetInfo marks the button as a popup owner.
func (*Popover) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "popover",
		A11yRole: rasm.RoleButton,
		Flags:    rasm.ClsInteractive,
		Caps:     rasm.CapPopupOwner,
	}
}

// Measure reserves at least two units of width for the button.
func (n *Popover) Measure(rd *rasm.Renderer) (float32, float32) {
	unit := rd.LayoutUnit()

	return max(rd.ContentWidth(n.Text, n.Icon, false)+2*unit, 2*unit), unit
}

// Press toggles the popup containing the first child.
func (n *Popover) Press(e *rasm.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil {
		return 0
	}

	if menu.OwnsPopup(&n.Base) {
		ctx.ClosePopups()
	} else if len(n.Kids) > 0 {
		ctx.OpenPopup(popoverpanel.New(&n.Base, n.Kids[0]), n, nil)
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
	rd.WidgetMenubut(&w, &r, st, n.Corners)
	rd.TextIcon(r, n.Text, n.Icon, w.Text, rasm.AlignLeft, n.Enabled())
}
