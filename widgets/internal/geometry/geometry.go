// SPDX-License-Identifier: GPL-3.0-or-later

// Package geometry shares placement, clipping and picking for frames and canvases.
package geometry

import (
	"slices"

	"github.com/emad-elsaid/rasm"
)

// ChildSize measures a child including internal padding.
func ChildSize(rd *rasm.Renderer, c *rasm.Base) (int, int) {
	w, h := rasm.Natural(c, rd)
	if c.Geom != nil {
		w += 2 * c.Geom.Ipadx
		h += 2 * c.Geom.Ipady
	}

	return w, h
}

// AnchorOffset offsets an anchored child within spare space.
func AnchorOffset(anchor, extra, loBit, hiBit int) int {
	lo, hi := anchor&loBit != 0, anchor&hiBit != 0
	if lo && !hi {
		return 0
	}

	if hi && !lo {
		return extra
	}

	return extra / 2
}

// Managed reports whether a visible child uses the manager.
func Managed(c *rasm.Base, manager int) bool {
	return c.Visible() && c.Geom != nil && c.Geom.Manager == manager
}

// Place positions a child using absolute and relative coordinates.
func Place(rd *rasm.Renderer, c *rasm.Base, x0, y0, pw, ph int) {
	g := c.Geom
	rw, rh := ChildSize(rd, c)
	x := g.Relx*float32(pw) + g.X
	y := g.Rely*float32(ph) + g.Y
	ww := g.Relwidth*float32(pw) + g.Width
	hh := g.Relheight*float32(ph) + g.Height

	if !g.HasWidth && g.Width == 0 && g.Relwidth == 0 {
		ww = float32(rw)
	}

	if !g.HasHeight && g.Height == 0 && g.Relheight == 0 {
		hh = float32(rh)
	}

	// place defaults to nw
	a := g.Anchor
	if a == 0 {
		a = rasm.AnchorN | rasm.AnchorW
	}

	x -= float32(AnchorOffset(a, int(ww), rasm.AnchorW, rasm.AnchorE))
	y -= float32(AnchorOffset(a, int(hh), rasm.AnchorN, rasm.AnchorS))
	rasm.Arrange(c, x0+int(x), y0+int(y), int(ww), int(hh), rd)
}

func geomShown(c *rasm.Base) bool {
	return c.Visible() && c.Geom != nil && c.Geom.Manager != rasm.GeomNone
}

// DrawTree paints a container and clips its managed children.
func DrawTree(rd *rasm.Renderer, n *rasm.Base) {
	if !n.Visible() {
		return
	}

	r := rasm.R(n.X-3, n.Y-3, n.W+6, n.H+6)
	if !rd.ClipVisible(r) {
		return
	}

	if c, ok := n.Widget.(rasm.Drawer); ok {
		c.Draw(rd)
	}

	rd.ClipPush(n.X, n.Y, n.W, n.H+2) // Clip children to the container.
	rasm.DrawFilteredKids(n, rd, geomShown)
	rd.ClipPop()
}

// Hit checks managed children in reverse paint order.
func Hit(n *rasm.Base, x, y int) *rasm.Base {
	for _, c := range slices.Backward(n.Kids) {
		if geomShown(c) {
			if f := rasm.Hit(c, x, y); f != nil {
				return f
			}
		}
	}

	return nil
}
