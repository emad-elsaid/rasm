// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// LayoutResult holds a constrained size and the selected child layouts at relative offsets.
type LayoutResult struct {
	W, H            float32
	PreferredWidth  float32
	preferredHeight float32
	node            *Base
	children        []placement
	font, scale     float32
	corners         int
}

// Size returns the dimensions accepted by the parent.
func (r LayoutResult) Size() (w, h float32) {
	return r.W, r.H
}

// Preferred returns intrinsic width and height at the proposed width before clamping.
func (r LayoutResult) Preferred() (w, h float32) {
	return r.PreferredWidth, r.preferredHeight
}

// WithCorners selects the edges exposed by a group of joined controls.
func (r LayoutResult) WithCorners(mask int) LayoutResult {
	r.corners = mask + 1

	return r
}

// At selects this layout at a window origin for drawing and input.
func (r LayoutResult) At(rd *Renderer, x, y float32) {
	if r.node == nil || r.node.freed || rd.Ctx != nil && rd.Ctx.closed {
		return
	}

	for p := r.node.parent; p != nil && p != rd.placing; p = p.parent {
		p.current.arrange = true
	}

	r.selectAt(rd, x, y, CnrAll)
}

func sameLayout(r, other *LayoutResult) bool {
	if r.node != other.node || r.W != other.W || r.H != other.H {
		return false
	}

	if r.font != other.font || r.scale != other.scale || r.corners != other.corners {
		return false
	}

	if r.PreferredWidth != other.PreferredWidth || r.preferredHeight != other.preferredHeight {
		return false
	}

	return len(r.children) == len(other.children) && (len(r.children) == 0 || &r.children[0] == &other.children[0])
}

func (r LayoutResult) selectAt(rd *Renderer, x, y float32, mask int) {
	if rd.Ctx != nil && rd.Ctx.closed {
		return
	}

	n := r.node
	g := n.current
	bounds := R(x, y, r.W, r.H)
	ctx := n.Ctx()

	if r.corners != 0 {
		mask &= r.corners - 1
	} else {
		mask = n.Corners
	}

	changed := g.LayoutRect != bounds
	reuse := !changed && !g.arrange && g.layoutGen == rd.LayoutEpoch() && g.Corners == mask

	if reuse && sameLayout(&g.selected, &r) && (ctx == nil || !ctx.arrangeAll) {
		g.reuseDamage = g.damageReady

		return
	}

	if g.damageReady {
		n.staleDamage()
	}

	g.arrange, g.translatable = false, false
	g.selected = r
	g.layoutGen = rd.LayoutEpoch()

	g.Bounds = snappedBounds(bounds, mask, g.Reach)

	if changed && n.EventsEnabled() {
		n.configured = true

		if ctx != nil {
			ctx.configurePending = true
		}
	}

	if p, ok := n.widget.(Placer); ok {
		parent, font, scale := rd.placing, rd.TextScale, rd.ViewScale

		rd.placing, rd.TextScale, rd.ViewScale = n, r.font, r.scale
		p.Placed(rd)

		rd.placing, rd.TextScale, rd.ViewScale = parent, font, scale
	} else {
		g.translatable = true
	}

	if !n.freed && n.Ctx() == ctx {
		r.selectChildren(rd, x, y, mask)
	}
}

func (r LayoutResult) selectChildren(rd *Renderer, x, y float32, mask int) {
	for i := range r.children {
		child := &r.children[i]
		k := child.result.node

		if k.parent != r.node || k.freed {
			continue
		}

		if child.omitted {
			k.current.Bounds = Bounds{Corners: k.Corners}
			k.current.selected = LayoutResult{}
			k.current.layoutGen = nil
		} else if k.Visible() {
			child.result.selectAt(rd, x+child.x, y+child.y, mask)
		}
	}
}
