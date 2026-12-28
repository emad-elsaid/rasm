// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// LayoutEpoch identifies a measurement pass by pointer identity across independent contexts.
type LayoutEpoch byte

// NaturalW is the width of Natural.
func NaturalW(widget Widget, rd *Renderer) float32 {
	n := BaseOf(widget)
	w, _ := Natural(n, rd)

	return w
}

// Natural caches the measured size for the current layout epoch and view scale.
func Natural(widget Widget, rd *Renderer) (w, h float32) {
	if rd.Ctx != nil && rd.Ctx.closed {
		return 0, 0
	}

	n := BaseOf(widget)
	scale := rd.ViewScale
	epoch := rd.LayoutEpoch()

	if n.natGen == epoch && n.natScale == scale {
		return n.natW, n.natH
	}

	n.translatable = false
	w, h = 4*rd.LayoutUnit(), rd.LayoutUnit()

	if c, ok := n.widget.(Measurer); ok {
		ts := rd.TextScale

		rd.TextScale = 1

		if n.FontScale > 0 {
			rd.TextScale = n.FontScale
		}

		w, h = c.Measure(rd)
		rd.TextScale = ts

		if rd.Ctx != nil && rd.Ctx.closed {
			return 0, 0
		}

		if n.FontScale > 1 { // taller text needs a taller widget
			h *= n.FontScale
		}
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

	n.LayoutRect = bounds

	pixels := bounds.Snap()

	n.X, n.Y, n.W, n.H = pixels.Min.X, pixels.Min.Y, pixels.Dx(), pixels.Dy()

	if c, ok := n.widget.(Arranger); ok {
		c.Arrange(rd)
	} else {
		n.translatable = n.ChildCount() == 0
	}
}

// AllowScrollTranslation lets Arrange opt in when vertical scrolling only translates every child's bounds.
func AllowScrollTranslation(w Widget) {
	n := w.BaseWidget()
	if n.widget == w {
		n.translatable = true
	}
}
