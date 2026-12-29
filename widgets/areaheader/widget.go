// SPDX-License-Identifier: GPL-3.0-or-later

// Package areaheader lays out editor toolbar controls and flexible spacers.
package areaheader

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/separator"
)

// Areaheader lays out a toolbar with flexible spacers in an area header.
type Areaheader struct {
	rasm.Base
	rasm.Container

	Content []rasm.Widget
	layout  flex.Layouter
}

// Init binds the areaheader at its final address.
func (n *Areaheader) Init() {
	if n.Widget() != nil {
		return
	}

	n.layout = flex.Layouter{Spacing: flex.NoGap, Resolve: headerItem}
	n.layout.Bind(n, n.Content, n.Component())

	n.Content = nil
}

// Detached clears the removed control's layout rules and cached size.
func (n *Areaheader) Detached(child *rasm.Base) {
	n.layout.Detached(child)
}

// Metadata exposes the header as a toolbar.
func (*Areaheader) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "areaheader", A11yRole: a11y.RoleToolbar}
}

func isHeaderSpacer(c *rasm.Base) bool {
	return rasm.Is[*separator.Separator](c)
}

func headerItem(rd *rasm.Renderer, _, c, _ *rasm.Base, item flex.Item) flex.Item {
	if isHeaderSpacer(c) {
		return flex.Portion(1)
	}

	item.Margin.Right += 0.2 * rd.LayoutUnit()

	return item
}

// Layout adds the scaled toolbar border.
func (n *Areaheader) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	p, h := 8*rd.Scale(), 26*rd.Scale()
	_, ch := c.Clamp(0, h)
	l := n.layout
	gap := (ch - rd.LayoutUnit()) / 2

	l.Insets = flex.Insets{Left: p, Right: p, Top: gap, Bottom: gap}
	c.MinHeight, c.MaxHeight = ch, ch
	width, _ = l.Layout(rd, c)

	return width, h
}

// Draw fills the header band with the theme background.
func (n *Areaheader) Draw(rd *rasm.Renderer) {
	rd.Background = rd.Theme.AreaHeader
	rd.Fill(float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(rd.Bounds.W), float32(rd.Bounds.H), rd.Background)
}
