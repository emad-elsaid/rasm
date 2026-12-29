// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// LayoutEpoch identifies a measurement pass by pointer identity across independent contexts.
type LayoutEpoch byte

// NaturalW is the width of Natural.
func NaturalW(widget Widget, rd *Renderer) float32 {
	if rd.Ctx != nil && rd.Ctx.closed {
		return 0
	}

	n := BaseOf(widget)
	if n.basisWidth >= 0 && n.natGen == rd.LayoutEpoch() && n.natScale == rd.ViewScale {
		return n.basisWidth
	}

	w, _ := Natural(n, rd)
	if n.natGen == rd.LayoutEpoch() && n.natScale == rd.ViewScale {
		n.basisWidth = w
	}

	return w
}

// Natural returns the preferred size at the widget's current width.
func Natural(widget Widget, rd *Renderer) (w, h float32) {
	n := BaseOf(widget)

	return NaturalAtWidth(n, rd, n.LayoutRect.W())
}

// NaturalAtWidth returns the preferred width and the height at the proposed width without placing the widget.
func NaturalAtWidth(widget Widget, rd *Renderer, width float32) (w, h float32) {
	if rd.Ctx != nil && rd.Ctx.closed {
		return 0, 0
	}

	n := BaseOf(widget)
	scale := rd.ViewScale
	epoch := rd.LayoutEpoch()

	if n.natGen != epoch || n.natScale != scale {
		n.basisWidth = -1
	} else if width == n.natWidth {
		return n.natW, n.natH
	}

	probing := rd.probing
	defer func() { rd.probing = probing }()

	rd.probing = true
	w, h = layoutSize(n, rd, Constraints{MaxWidth: width, MaxHeight: Unbounded})

	h *= max(1, n.FontScale)

	if rd.Ctx != nil && rd.Ctx.closed {
		return 0, 0
	}

	if n.Geom != nil { // Tk width=/height=, Qt fixed size
		if n.Geom.Reqw > 0 {
			w = n.Geom.Reqw
		}

		if n.Geom.Reqh > 0 {
			h = n.Geom.Reqh
		}
	}

	n.natW, n.natH = w, h
	n.natWidth = width
	n.natScale = scale
	n.natGen = epoch
	n.measurePending = false

	return n.natW, n.natH
}

// Layout resolves a child's size and descendants without publishing absolute bounds.
func Layout(widget Widget, rd *Renderer, c Constraints) (w, h float32) {
	if rd.Ctx != nil && rd.Ctx.closed {
		return 0, 0
	}

	n := BaseOf(widget)
	epoch := rd.LayoutEpoch()
	current := !n.arrange && !n.measurePending && n.layoutGen == epoch

	if !rd.probing && current && n.layoutScale == rd.ViewScale && n.constraints == c {
		return n.localW, n.localH
	}

	request := c

	if n.Geom != nil {
		if n.Geom.Reqw > 0 {
			w, _ = c.Clamp(n.Geom.Reqw, 0)
			c.MinWidth, c.MaxWidth = w, w
		}

		if n.Geom.Reqh > 0 {
			_, h = c.Clamp(0, n.Geom.Reqh)
			c.MinHeight, c.MaxHeight = h, h
		}
	}

	if n.FontScale > 1 && c.MinHeight != c.MaxHeight {
		_, intrinsic := NaturalAtWidth(n, rd, c.MaxWidth)
		if rd.Ctx != nil && rd.Ctx.closed {
			return 0, 0
		}

		_, c.MinHeight = c.Clamp(0, intrinsic)
	}

	if rd.probing {
		return c.Clamp(layoutSize(n, rd, c))
	}

	n.constraints = request
	n.layoutGen = epoch
	n.arrange = true
	n.measurePending = false
	n.translatable = false

	w, h = layoutSize(n, rd, c)
	if rd.Ctx != nil && rd.Ctx.closed {
		return 0, 0
	}

	n.localW, n.localH = c.Clamp(w, h)

	return n.localW, n.localH
}

// Arrange assigns an absolute rectangle to a subtree.
func Arrange(widget Widget, x, y, w, h float32, rd *Renderer) {
	if rd.probing || rd.Ctx != nil && rd.Ctx.closed {
		return
	}

	n := BaseOf(widget)

	n.placement = absoluteBounds
	Layout(n, rd, Tight(w, h))
	publish(n, x, y, rd)
}

// AllowScrollTranslation opts in when vertical scrolling only translates every child's bounds.
func AllowScrollTranslation(w Widget) {
	n := w.BaseWidget()
	if n.widget == w {
		n.translatable = true
	}
}

func assign(n *Base, bounds Rect, rd *Renderer) bool {
	ctx := n.Ctx()
	all := ctx != nil && ctx.arrangeAll
	changed := n.LayoutRect != bounds

	if !all && !n.arrange && !changed && n.layoutScale == rd.ViewScale {
		n.reuseDamage = n.damageReady

		return false
	}

	n.staleDamage()

	n.arrange = false
	n.layoutScale = rd.ViewScale

	if n.EventsEnabled() && changed {
		n.configured = true // reported after layout (Tk's <Configure>)

		if ctx != nil {
			ctx.configurePending = true
		}
	}

	if n.LayoutRect.W() != bounds.W() {
		n.basisWidth = -1
	}

	n.LayoutRect = bounds

	pixels := bounds.Snap()

	n.X, n.Y, n.W, n.H = pixels.Min.X, pixels.Min.Y, pixels.Dx(), pixels.Dy()

	return true
}

func publish(n *Base, x, y float32, rd *Renderer) {
	if rd.Ctx != nil && rd.Ctx.closed {
		return
	}

	if !assign(n, R(x, y, n.localW, n.localH), rd) {
		return
	}

	if p, ok := n.widget.(Placer); ok {
		p.Placed(rd)
	} else if n.ChildCount() == 0 {
		n.translatable = true

		return
	}

	for _, k := range n.ChildBases() {
		switch k.placement {
		case absoluteBounds:
		case fillBounds:
			k.FontScale = n.FontScale
			Layout(k, rd, Tight(float32(n.W), float32(n.H)))
			publish(k, float32(n.X), float32(n.Y), rd)
		case relativeBounds:
			if k.Visible() {
				publish(k, n.LayoutRect.Xmin+k.localX, n.LayoutRect.Ymin+k.localY, rd)
			}
		}
	}
}

func layoutSize(n *Base, rd *Renderer, c Constraints) (w, h float32) {
	l, ok := n.widget.(Layouter)
	if !ok {
		return 4 * rd.LayoutUnit(), rd.LayoutUnit()
	}

	scale := rd.TextScale
	defer func() { rd.TextScale = scale }()

	rd.TextScale = 1
	if n.FontScale > 0 {
		rd.TextScale = n.FontScale
	}

	return l.Layout(rd, c)
}
