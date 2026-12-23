// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// LayoutEpoch identifies a measurement pass by pointer identity across independent contexts.
type LayoutEpoch byte

// Stale invalidates cached measurements up the parent chain.
func Stale(w Widget) {
	BaseOf(w).Stale()
}

// NaturalW is the width of Natural.
func NaturalW(widget Widget, rd *Renderer) float32 {
	n := BaseOf(widget)
	w, _ := Natural(n, rd)

	return w
}

// Natural caches the measured size for the current layout epoch and view scale.
func Natural(widget Widget, rd *Renderer) (w, h float32) {
	n := BaseOf(widget)
	scale := rd.ViewScale
	epoch := rd.epoch

	if rd.Ctx != nil {
		epoch = rd.Ctx.measureEpoch
	} else if epoch == nil {
		epoch = new(LayoutEpoch)
		rd.epoch = epoch
	}

	if epoch != nil && n.NatGen == epoch && n.natScale == scale {
		return n.NatW, n.NatH
	}

	w, h = 4*rd.LayoutUnit(), rd.LayoutUnit()
	if c, ok := n.Widget.(Measurer); ok {
		ts := rd.TextScale

		rd.TextScale = 1

		if n.FontScale > 0 {
			rd.TextScale = n.FontScale
		}

		w, h = c.Measure(rd)
		rd.TextScale = ts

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

	n.NatW, n.NatH = w, h
	n.natScale = scale
	n.NatGen = epoch

	return n.NatW, n.NatH
}

// Arrange places the widget and delegates child placement to its layout.
func Arrange(widget Widget, x, y, w, h float32, rd *Renderer) {
	n := BaseOf(widget)
	ctx := n.Ctx()
	all := ctx != nil && ctx.arrangeAll
	bounds := R(x, y, w, h)
	changed := n.LayoutRect != bounds

	if !all && !n.arrange && !changed && n.layoutScale == rd.ViewScale {
		return // nothing it places from changed
	}

	n.arrange = false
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

	if c, ok := n.Widget.(Arranger); ok {
		c.Arrange(rd)
	}
}

type stackWidget interface {
	Widget
	StackState() *StackLayout
}

// InitStack initializes a stack, applies shared options and attaches its children in order.
func InitStack[T stackWidget](w T, o StackOpt, children []Widget) T {
	n := InitBase(w, w.StackState())
	o.Apply(n)

	layout := w.StackState()
	if o.Align {
		layout.SetAlign(true)
	}

	if o.Spacing != nil {
		layout.SetSpacing(*o.Spacing)
	}

	if o.Padding != 0 {
		layout.SetPadding(o.Padding)
	}

	for _, c := range children {
		n.Add(c)
	}

	return w
}

// IsHorizontalStack reports whether n lays its children left to right: a
// row, or a split (which arranges like a row).
func IsHorizontalStack(widget Widget) bool {
	n := BaseOf(widget)

	return n != nil && (n.Has(CapRow) || n.Has(CapSplit))
}
