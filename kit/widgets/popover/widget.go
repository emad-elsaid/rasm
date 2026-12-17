// SPDX-License-Identifier: GPL-3.0-or-later

// Package popover provides buttons with floating content panels.
package popover

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/picker"
	"github.com/emad-elsaid/bui-go/kit/widgets/popoverpanel"
)

// Popover opens its first child in a floating panel.
type Popover struct {
	kit.Base
	kit.Caption
	kit.LeadingIcon
}

// New opens a panel containing the supplied children.
func New(text string, opt Opt, children ...kit.Widget) *Popover {
	n := &Popover{}
	kit.InitBase(n, &n.Caption, &n.LeadingIcon)
	body := column.New(column.Opt{})
	body.Spacing = kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
	n.Add(body)
	opt.Apply(n)
	n.SetText(text)
	if opt.Icon != "" {
		n.SetIconName(opt.Icon)
	}

	for _, c := range children {
		if c != nil {
			body.Add(c)
		}
	}

	return n
}

// PopoverBody is the node that holds a popover's children.
func PopoverBody(popover *Popover) *column.Column {
	if popover == nil || len(popover.Kids) == 0 {
		return nil
	}

	return kit.As[*column.Column](popover.Kids[0])
}

// WidgetInfo marks the button as a popup owner.
func (*Popover) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "popover", A11yRole: kit.RoleButton, Flags: kit.ClsInteractive, Caps: kit.CapPopupOwner}
}

// Measure reserves at least two units of width for the button.
func (n *Popover) Measure(rd *kit.Renderer) (int, int) {
	unit := kit.RendererOf(n).Unit()

	return max(int(rd.ContentWidth(n.Text, n.Icon, false))+2*unit, 2*unit), unit
}

// Press toggles the popup containing the first child.
func (n *Popover) Press(e *kit.InputEvent) int {
	ctx := n.Ctx()
	if ctx == nil {
		return 0
	}
	if picker.OwnsPopup(&n.Base) {
		ctx.ClosePopups()
	} else if len(n.Kids) > 0 {
		ctx.OpenPopup(popoverpanel.New(&n.Base, n.Kids[0]), n, nil)
	}

	return 1
}

// Hit targets the button because its body lives in a separate popup.
func (n *Popover) Hit(x, y int) *kit.Base {
	return &n.Base
}

// DrawTree paints only the button, highlighting it while the popup is open.
func (n *Popover) DrawTree(rd *kit.Renderer) {
	r := kit.R(n.X, n.Y, n.W, n.H)
	if !n.Visible() || !rd.ClipVisible(r) {
		return
	}
	st := kit.StateOf(n)
	if picker.OwnsPopup(&n.Base) {
		st |= kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Menu, st)
	rd.WidgetMenubut(&w, &r, st, n.Corners)
	rd.TextIcon(r, n.Text, n.Icon, w.Text, kit.AlignLeft, n.Enabled())
}
