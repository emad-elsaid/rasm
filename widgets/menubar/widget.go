// SPDX-License-Identifier: GPL-3.0-or-later

// Package menubar arranges pulldown buttons and trailing controls.
package menubar

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
)

// Menubar groups pulldowns on the left and other controls on the right.
type Menubar struct {
	rasm.Base
	rasm.Container

	Right   []rasm.Widget
	Content []rasm.Widget
	layout  flex.Layout
}

// Init binds the menubar at its final address.
func (n *Menubar) Init() {
	if n.Widget() != nil {
		return
	}

	n.layout = flex.Layout{Spacing: flex.NoGap, Resolve: menuItem}
	n.layout.Bind(n, n.Content, n.Component())

	n.Content = nil
	n.layout.SetPaddingUnits(0.2)

	for _, child := range n.Right {
		n.Add(child)
	}

	n.Right = nil
}

// Detached clears the removed control's layout rules and cached size.
func (n *Menubar) Detached(child *rasm.Base) {
	n.layout.Detached(child)
}

// WidgetInfo exposes the container as a menu bar.
func (*Menubar) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "menubar", A11yRole: a11y.RoleMenuBar}
}

func firstTrailing(c *rasm.Base) bool {
	for _, sibling := range c.Parent().ChildBases() {
		if sibling.Visible() && !rasm.Is[*menubutton.Menubutton](sibling) {
			return sibling == c
		}
	}

	return false
}

func menuItem(rd *rasm.Renderer, _, c, _ *rasm.Base, item flex.Item) flex.Item {
	if !rasm.Is[*menubutton.Menubutton](c) {
		item.Order = 1
		if firstTrailing(c) {
			item.AutoStart = true
		} else {
			item.Margin.Left += 0.2 * rd.LayoutUnit()
		}
	}

	return item
}

// Measure reserves one control band plus the bar's padding.
func (n *Menubar) Measure(rd *rasm.Renderer) (width, height float32) {
	width, _ = n.layout.Measure(rd)

	return width, rd.LayoutUnit() + 2*n.layout.Inset(rd)
}

// Arrange limits the menu to one control band.
func (n *Menubar) Arrange(rd *rasm.Renderer) {
	r := n.LayoutRect

	r.Ymax = r.Ymin + rd.LayoutUnit() + 2*n.layout.Inset(rd)
	n.layout.ArrangeIn(rd, r)
}

// Draw fills the bar with the header background.
func (n *Menubar) Draw(rd *rasm.Renderer) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.HeaderBg)
}
