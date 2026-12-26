// SPDX-License-Identifier: GPL-3.0-or-later

// Package areaheader lays out editor toolbar controls and flexible spacers.
package areaheader

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/separator"
)

// Areaheader lays out a toolbar with flexible spacers in an area header.
type Areaheader struct {
	rasm.Base
	layout flex.Layout
}

// New keeps non-spacer children at their natural width.
func New(o rasm.Opt, children ...rasm.Widget) *Areaheader {
	n := &Areaheader{}
	n.layout.Init(n, flex.Opt{Opt: o, Gap: new(0), Resolve: headerItem}, children)

	return n
}

// Detached clears the removed control's layout rules and cached size.
func (w *Areaheader) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// WidgetInfo exposes the header as a toolbar.
func (*Areaheader) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "areaheader", A11yRole: a11y.RoleToolbar}
}

// HeaderH returns the default renderer’s scaled 26-pixel header height.
func HeaderH() int {
	return scalar.IRound(scaledHeaderHeight(rasm.RendererOf(nil)))
}

func scaledHeaderHeight(rd *rasm.Renderer) float32 {
	return 26 * rd.Scale()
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

// Measure adds the scaled toolbar border.
func (n *Areaheader) Measure(rd *rasm.Renderer) (float32, float32) {
	width, _ := n.layout.Measure(rd)

	return width + 16*rd.Scale(), scaledHeaderHeight(rd)
}

// Arrange centers a single control band inside the header.
func (n *Areaheader) Arrange(rd *rasm.Renderer) {
	r, u, p := n.LayoutRect, rd.LayoutUnit(), 8*rd.Scale()
	n.layout.ArrangeIn(rd, rasm.R(r.Xmin+p, r.Ymin+(r.H()-u)/2, max(0, r.W()-2*p), u))
}

// Draw fills the header band with the theme background.
func (n *Areaheader) Draw(rd *rasm.Renderer) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.AreaHeader)
}
