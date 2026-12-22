// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// LayoutEpoch identifies a measurement pass by pointer identity across independent contexts.
type LayoutEpoch byte

// NaturalW is the width of Natural.
func NaturalW(widget Widget, rd *Renderer) int {
	n := BaseOf(widget)
	w, _ := Natural(n, rd)

	return w
}

// Natural caches the measured size for the current layout epoch and view scale.
func Natural(widget Widget, rd *Renderer) (w, h int) {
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

	w, h = 4*rd.Unit(), rd.Unit()
	if c, ok := n.Widget.(Measurer); ok {
		ts := rd.TextScale

		rd.TextScale = 1

		if n.FontScale > 0 {
			rd.TextScale = n.FontScale
		}

		w, h = c.Measure(rd)
		rd.TextScale = ts

		if n.FontScale > 1 { // taller text needs a taller widget
			h = max(h, int(float32(h)*n.FontScale+0.5))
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
func Arrange(widget Widget, x, y, w, h int, rd *Renderer) {
	n := BaseOf(widget)
	ctx := n.Ctx()
	all := ctx != nil && ctx.arrangeAll
	changed := n.X != x || n.Y != y || n.W != w || n.H != h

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

	n.X, n.Y, n.W, n.H = x, y, w, h
	if c, ok := n.Widget.(Arranger); ok {
		c.Arrange(rd)
	}
}

type stackWidget interface {
	Widget
	StackState() *StackLayout
}

// StackOpt configures the spacing, padding and alignment of a stack.
type StackOpt struct {
	Opt
	Align   bool // join the children into one block
	Spacing *int // gap in px; nil keeps the theme gap
	Padding int  // inside padding in px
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
