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
		n.translatable = false
	} else if width == n.natWidth {
		return n.natW, n.natH
	}

	w, h = measureWidget(n, rd, width)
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

// Arrange places the widget and delegates child placement to its layout.
func Arrange(widget Widget, x, y, w, h float32, rd *Renderer) {
	if rd.Ctx != nil && rd.Ctx.closed {
		return
	}

	n := BaseOf(widget)
	ctx := n.Ctx()
	all := ctx != nil && ctx.arrangeAll
	bounds := R(x, y, w, h)
	changed := n.LayoutRect != bounds

	if !all && !n.arrange && !changed && n.layoutScale == rd.ViewScale {
		n.reuseDamage = n.damageReady

		return // nothing it places from changed
	}

	n.staleDamage()

	n.arrange = false
	n.translatable = false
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

	if c, ok := n.widget.(Layouter); ok {
		c.LayoutWidget(rd, PhaseArrange, bounds.W())
	} else {
		n.translatable = n.ChildCount() == 0
	}
}

// AllowScrollTranslation opts in when vertical scrolling only translates every child's bounds.
func AllowScrollTranslation(w Widget) {
	n := w.BaseWidget()
	if n.widget == w {
		n.translatable = true
	}
}

func measureWidget(n *Base, rd *Renderer, width float32) (w, h float32) {
	c, ok := n.widget.(Layouter)
	if !ok {
		return 4 * rd.LayoutUnit(), rd.LayoutUnit()
	}

	scale := rd.TextScale
	defer func() { rd.TextScale = scale }()

	rd.TextScale = 1
	if n.FontScale > 0 {
		rd.TextScale = n.FontScale
	}

	w, h = c.LayoutWidget(rd, PhaseMeasure, width)

	return w, h * max(1, n.FontScale)
}
