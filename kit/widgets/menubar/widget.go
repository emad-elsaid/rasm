// SPDX-License-Identifier: GPL-3.0-or-later

// Package menubar arranges pulldown buttons and trailing controls.
package menubar

import (
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
)

// Menubar groups pulldowns on the left and other controls on the right.
type Menubar struct {
	kit.Base
}

// New is Blender's top bar: pulldowns on the left, Right on the right.
func New(opt Opt, items ...kit.Widget) *Menubar {
	n := &Menubar{}
	kit.InitBase(n)
	opt.Apply(n)

	for _, m := range items {
		n.Add(m)
	}

	for _, w := range opt.Right {
		c := kit.BaseOf(w)
		if c != nil {
			c.SetWeight(float32(0))
			n.Add(c)
		}
	}

	return n
}

// WidgetInfo exposes the container as a menu bar.
func (*Menubar) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "menubar", A11yRole: kit.RoleMenuBar}
}

// Measure sums natural child widths and adds edge padding.
func (n *Menubar) Measure(rd *kit.Renderer) (int, int) {
	p := kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
	w := 0

	for _, c := range n.Kids {
		cw, _ := kit.Natural(c, rd)
		w += cw
	}

	return w + 2*p, kit.RendererOf(n).Unit() + 2*p
}

// Arrange places menu buttons at the left and other children at the right.
func (n *Menubar) Arrange(rd *kit.Renderer) {
	// menu buttons on the left, other components (weight 0) on the right
	p := kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))

	xl, xr := n.X+p, n.X+n.W-p
	for _, c := range n.Kids {
		if !kit.Is[*menubutton.Menubutton](c) {
			continue
		}
		cw, _ := kit.Natural(c, rd)
		kit.Arrange(c, xl, n.Y+p, cw, kit.RendererOf(n).Unit(), rd)
		xl += cw
	}

	for _, c := range slices.Backward(n.Kids) {
		if kit.Is[*menubutton.Menubutton](c) {
			continue
		}
		cw, _ := kit.Natural(c, rd)
		xr -= cw
		kit.Arrange(c, xr, n.Y+p, cw, kit.RendererOf(n).Unit(), rd)
		xr -= kit.IRound(0.2 * float32(kit.RendererOf(n).Unit()))
	}
}

// Draw fills the bar with the header background.
func (n *Menubar) Draw(rd *kit.Renderer) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.HeaderBg)
}
