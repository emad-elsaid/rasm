// SPDX-License-Identifier: GPL-3.0-or-later

// Package menubar arranges pulldown buttons and trailing controls.
package menubar

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
)

// Menubar groups pulldowns on the left and other controls on the right.
type Menubar struct {
	rasm.Base
}

// New places pulldowns on the left and the Right group on the right.
func New(opt Opt, items ...rasm.Widget) *Menubar {
	n := &Menubar{}
	rasm.InitBase(n)
	opt.Apply(n)

	for _, m := range items {
		n.Add(m)
	}

	for _, w := range opt.Right {
		c := rasm.BaseOf(w)
		if c != nil {
			c.SetWeight(float32(0))
			n.Add(c)
		}
	}

	return n
}

// WidgetInfo exposes the container as a menu bar.
func (*Menubar) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "menubar", A11yRole: rasm.RoleMenuBar}
}

// Measure sums natural child widths and adds edge padding.
func (n *Menubar) Measure(rd *rasm.Renderer) (int, int) {
	p := core.IRound(0.2 * float32(rasm.RendererOf(n).Unit()))
	w := 0

	for _, c := range n.Kids {
		cw, _ := rasm.Natural(c, rd)

		w += cw
	}

	return w + 2*p, rasm.RendererOf(n).Unit() + 2*p
}

// Arrange places menu buttons at the left and other children at the right.
func (n *Menubar) Arrange(rd *rasm.Renderer) {
	// menu buttons on the left, other components (weight 0) on the right
	p := core.IRound(0.2 * float32(rasm.RendererOf(n).Unit()))

	xl, xr := n.X+p, n.X+n.W-p
	for _, c := range n.Kids {
		if !rasm.Is[*menubutton.Menubutton](c) {
			continue
		}

		cw, _ := rasm.Natural(c, rd)
		rasm.Arrange(c, xl, n.Y+p, cw, rasm.RendererOf(n).Unit(), rd)

		xl += cw
	}

	for _, c := range slices.Backward(n.Kids) {
		if rasm.Is[*menubutton.Menubutton](c) {
			continue
		}

		cw, _ := rasm.Natural(c, rd)

		xr -= cw
		rasm.Arrange(c, xr, n.Y+p, cw, rasm.RendererOf(n).Unit(), rd)

		xr -= core.IRound(0.2 * float32(rasm.RendererOf(n).Unit()))
	}
}

// Draw fills the bar with the header background.
func (n *Menubar) Draw(rd *rasm.Renderer) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.HeaderBg)
}
