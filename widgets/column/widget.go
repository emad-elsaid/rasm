// SPDX-License-Identifier: GPL-3.0-or-later

// Package column stacks children vertically.
package column

import "github.com/emad-elsaid/rasm"

// Column stacks visible children vertically.
type Column struct {
	rasm.Base
	rasm.StackLayout
}

// New stacks children with options.
func New(o Opt, children ...rasm.Widget) *Column {
	return rasm.InitStack(&Column{}, rasm.StackOpt(o), children)
}

// WidgetInfo returns the column widget's class metadata.
func (*Column) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "column", Caps: rasm.CapColumn}
}

// Measure computes the natural size of the vertical stack.
func (w *Column) Measure(rd *rasm.Renderer) (float32, float32) {
	return Measure(rd, &w.Base, &w.StackLayout)
}

// Arrange stacks children within the column padding.
func (w *Column) Arrange(rd *rasm.Renderer) {
	Arrange(rd, &w.Base, &w.StackLayout)
}

// Measure sizes a padded vertical stack.
func Measure(rd *rasm.Renderer, n *rasm.Base, layout *rasm.StackLayout) (float32, float32) {
	gap, p := layout.Gap(rd, rd.SpaceY()), layout.Inset(rd)

	var w, h float32

	count := 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		cw, ch := rasm.Natural(c, rd)

		w = max(w, cw)

		h += ch

		if count > 0 {
			h += gap
		}

		count++
	}

	return w + 2*p, h + 2*p
}

// Arrange shares spare vertical space between filling children.
func Arrange(rd *rasm.Renderer, n *rasm.Base, layout *rasm.StackLayout) {
	gap, p := layout.Gap(rd, rd.SpaceY()), layout.Inset(rd)
	// spare height goes to the children marked `fill`
	count, fills := 0, 0

	var used float32

	for _, c := range n.Kids {
		if c.Visible() {
			_, ch := rasm.Natural(c, rd)
			count++

			used += ch

			if c.Fill != 0 {
				fills++
			}
		}
	}

	r := n.LayoutRect

	var extra float32

	if fills > 0 {
		extra = max(0, r.H()-2*p-used-gap*float32(count-1)) / float32(fills)
	}

	y := r.Ymin + p
	k := 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		c.Corners = layout.JoinCorners(k, count, rasm.CnrTL|rasm.CnrTR, rasm.CnrBL|rasm.CnrBR)

		_, ch := rasm.Natural(c, rd)

		if c.Fill != 0 && k == count-1 && extra > 0 {
			ch = max(0, r.Ymax-p-y)
		} else if c.Fill != 0 {
			ch += extra
		}

		rasm.Arrange(c, r.Xmin+p, y, r.W()-2*p, ch, rd)

		y += ch + gap
		k++
	}
}
