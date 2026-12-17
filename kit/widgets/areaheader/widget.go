// SPDX-License-Identifier: GPL-3.0-or-later

// Package areaheader lays out editor toolbar controls and flexible spacers.
package areaheader

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
)

// Areaheader lays out a toolbar with flexible spacers in an area header.
type Areaheader struct {
	kit.Base
}

// New keeps non-spacer children at their natural width.
func New(o Opt, children ...kit.Widget) *Areaheader {
	n := &Areaheader{}
	kit.InitBase(n)
	o.Apply(n)

	for _, w := range children {
		n.Add(w)
		c := kit.BaseOf(w)
		if c != nil && !isHeaderSpacer(c) {
			c.SetWeight(float32(0))
		}
	}

	return n
}

// WidgetInfo exposes the header as a toolbar.
func (*Areaheader) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "areaheader", A11yRole: kit.RoleToolbar}
}

// HeaderH returns the default renderer’s scaled 26-pixel header height.
func HeaderH() int {
	return scaledHeaderHeight(kit.RendererOf(nil))
}

func scaledHeaderHeight(rd *kit.Renderer) int {
	return kit.IRound(26 * rd.Scale())
}

func isHeaderSpacer(c *kit.Base) bool {
	return kit.Is[*separator.Separator](c) && c.Weight > 0
}

// Measure counts visible controls and gaps at the scaled header height.
func (n *Areaheader) Measure(rd *kit.Renderer) (int, int) {
	gap := kit.IRound(0.2 * float32(rd.Unit()))
	w := kit.IRound(8*rd.Scale()) * 2

	for _, c := range n.Kids {
		if c.Visible() && !isHeaderSpacer(c) {
			cw := kit.NaturalW(c, rd)
			w += cw + gap
		}
	}

	return w, scaledHeaderHeight(rd)
}

// Arrange shares spare width equally among visible spacers.
func (n *Areaheader) Arrange(rd *kit.Renderer) {
	gap, ofs := kit.IRound(0.2*float32(rd.Unit())), kit.IRound(8*rd.Scale())
	used, spacers := 0, 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		if isHeaderSpacer(c) {
			spacers++
			continue
		}
		cw := kit.NaturalW(c, rd)
		used += cw + gap
	}
	spare := max(0, n.W-2*ofs-used)
	y := n.Y + (n.H-rd.Unit())/2

	x := n.X + ofs
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		if isHeaderSpacer(c) {
			sw := 0
			if spacers > 0 {
				sw = spare / spacers
			}
			kit.Arrange(c, x, y, sw, rd.Unit(), rd)
			x += sw
			continue
		}
		cw := kit.NaturalW(c, rd)
		kit.Arrange(c, x, y, cw, rd.Unit(), rd)
		x += cw + gap
	}
}

// Draw fills the header band with the theme background.
func (n *Areaheader) Draw(rd *kit.Renderer) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.AreaHeader)
}
