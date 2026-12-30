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
	if n.basisWidth >= 0 && n.natGen == rd.LayoutEpoch() && n.natScale == rd.ViewScale && n.natFont == n.fontScale(rd) {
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
	font := n.fontScale(rd)
	epoch := rd.LayoutEpoch()

	if n.natGen != epoch || n.natScale != scale || n.natFont != font {
		n.basisWidth = -1
	} else if width == n.natWidth {
		return n.natW, n.natH
	}

	c := Constraints{MaxWidth: width, MaxHeight: Unbounded}
	if width <= 0 {
		c.MaxWidth = Unbounded
	}

	w, h = layoutSize(n, rd, c, font)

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
	n.natFont = font
	n.natGen = epoch
	n.measurePending = false

	return n.natW, n.natH
}

// Layout resolves a child's size and descendants without publishing absolute bounds.
func Layout(widget Widget, rd *Renderer, c Constraints) (w, h float32) {
	if rd.Ctx != nil && rd.Ctx.closed {
		return 0, 0
	}

	if rd.probing {
		if c.MinWidth == c.MaxWidth && c.MinHeight == c.MaxHeight {
			return c.MinWidth, c.MinHeight
		}

		return c.Clamp(NaturalAtWidth(widget, rd, c.MaxWidth))
	}

	n := BaseOf(widget)
	epoch := rd.LayoutEpoch()
	font := n.fontScale(rd)
	current := !n.arrange && !n.measurePending && n.layoutGen == epoch && n.layoutFont == font

	if current && n.layoutScale == rd.ViewScale && n.constraints == c {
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

	if c.MinWidth != c.MaxWidth {
		w, _ = layoutSize(n, rd, c, font)
		if rd.Ctx != nil && rd.Ctx.closed {
			return 0, 0
		}

		w, _ = c.Clamp(w, 0)
		c.MinWidth, c.MaxWidth = w, w
	}

	n.constraints = request
	n.layoutGen = epoch
	n.layoutFont = font
	n.arrange = true
	n.measurePending = false
	n.translatable = false

	w, h = layoutSize(n, rd, c, font)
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

	n.relative = false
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

	p, placed := n.widget.(Placer)
	if placed {
		scale := rd.TextScale

		rd.TextScale = n.layoutFont
		p.Placed(rd)

		rd.TextScale = scale
	} else {
		n.translatable = true
	}

	for _, k := range n.ChildBases() {
		if !placed && !k.relative && !k.unplacedLeaf() {
			n.translatable = false
		}

		if k.relative && k.Visible() {
			publish(k, n.LayoutRect.Xmin+k.localX, n.LayoutRect.Ymin+k.localY, rd)
		}
	}
}

func layoutSize(n *Base, rd *Renderer, c Constraints, font float32) (w, h float32) {
	l, ok := n.widget.(Layouter)
	if !ok {
		return 4 * rd.LayoutUnit(), rd.LayoutUnit()
	}

	scale, probing := rd.TextScale, rd.probing
	defer func() { rd.TextScale, rd.probing = scale, probing }()

	rd.TextScale, rd.probing = font, c.MinWidth != c.MaxWidth

	return l.Layout(rd, c)
}
