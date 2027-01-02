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
func (n *Areaheader) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	width, height = n.layout.Measure(rd, 0)

	return width + 16*rd.Scale(), max(rd.LayoutUnit(), height) + rd.SpaceY()
}

// Placed centers the toolbar between the header insets.
func (n *Areaheader) Placed(rd *rasm.Renderer) {
	r, p := n.LayoutRect, 8*rd.Scale()
	_, height := n.layout.Measure(rd, 0)
	u := min(r.H(), max(rd.LayoutUnit(), height))
	n.layout.ArrangeIn(rd, rasm.R(r.Xmin+p, r.Ymin+(r.H()-u)/2, max(0, r.W()-2*p), u))
}

// Draw fills the header band with the theme background.
func (n *Areaheader) Draw(rd *rasm.Renderer) {
	rd.Background = rd.Theme.AreaHeader
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Background)
}
