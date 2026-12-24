// SPDX-License-Identifier: GPL-3.0-or-later

// Package areaheader lays out editor toolbar controls and flexible spacers.
package areaheader

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/separator"
)

// Areaheader lays out a toolbar with flexible spacers in an area header.
type Areaheader struct {
	rasm.Base
}

// New keeps non-spacer children at their natural width.
func New(o rasm.Opt, children ...rasm.Widget) *Areaheader {
	n := &Areaheader{}
	rasm.InitBase(n)
	o.Apply(n)

	for _, w := range children {
		n.Add(w)

		c := rasm.BaseOf(w)
		if c != nil && !isHeaderSpacer(c) {
			c.SetWeight(float32(0))
		}
	}

	return n
}

// WidgetInfo exposes the header as a toolbar.
func (*Areaheader) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "areaheader", A11yRole: rasm.RoleToolbar}
}

// HeaderH returns the default renderer’s scaled 26-pixel header height.
func HeaderH() int {
	return scalar.IRound(scaledHeaderHeight(rasm.RendererOf(nil)))
}

func scaledHeaderHeight(rd *rasm.Renderer) float32 {
	return 26 * rd.Scale()
}

func isHeaderSpacer(c *rasm.Base) bool {
	return rasm.Is[*separator.Separator](c) && c.Weight > 0
}

// Measure counts visible controls and gaps at the scaled header height.
func (n *Areaheader) Measure(rd *rasm.Renderer) (float32, float32) {
	gap := 0.2 * rd.LayoutUnit()
	w := 16 * rd.Scale()

	for _, c := range n.Kids {
		if c.Visible() && !isHeaderSpacer(c) {
			cw := rasm.NaturalW(c, rd)

			w += cw + gap
		}
	}

	return w, scaledHeaderHeight(rd)
}

// Arrange shares spare width equally among visible spacers.
func (n *Areaheader) Arrange(rd *rasm.Renderer) {
	gap, ofs := 0.2*rd.LayoutUnit(), 8*rd.Scale()

	var used float32

	spacers := 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		if isHeaderSpacer(c) {
			spacers++

			continue
		}

		cw := rasm.NaturalW(c, rd)

		used += cw + gap
	}

	r, u := n.LayoutRect, rd.LayoutUnit()
	sw := max(0, r.W()-2*ofs-used) / float32(max(1, spacers))
	y := r.Ymin + (r.H()-u)/2

	x := r.Xmin + ofs

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		if isHeaderSpacer(c) {
			rasm.Arrange(c, x, y, sw, u, rd)

			x += sw

			continue
		}

		cw := rasm.NaturalW(c, rd)
		rasm.Arrange(c, x, y, cw, u, rd)

		x += cw + gap
	}
}

// Draw fills the header band with the theme background.
func (n *Areaheader) Draw(rd *rasm.Renderer) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.AreaHeader)
}
