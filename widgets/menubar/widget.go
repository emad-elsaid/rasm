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
	layout  flex.Layouter
}

// Init binds the menubar at its final address.
func (n *Menubar) Init() {
	if n.Widget() != nil {
		return
	}

	n.layout = flex.Layouter{Spacing: flex.NoGap, Resolve: menuItem}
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

// Metadata exposes the container as a menu bar.
func (*Menubar) Metadata() rasm.Metadata {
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

// Layout reserves one control band plus the bar's padding.
func (n *Menubar) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	_, contentHeight := n.layout.Measure(rd, c.MaxWidth)

	height = max(rd.LayoutUnit()+2*n.layout.Inset(rd), contentHeight)
	c.MinHeight, c.MaxHeight = height, height
	width, _ = n.layout.Layout(rd, c)

	return width, height
}

// Draw fills the bar with the header background.
func (n *Menubar) Draw(rd *rasm.Renderer) {
	rd.Background = rd.Theme.HeaderBg
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Background)
}
