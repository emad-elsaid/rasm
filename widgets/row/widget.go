// SPDX-License-Identifier: GPL-3.0-or-later

// Package row shares horizontal space by child weight.
package row

import "github.com/emad-elsaid/rasm"

// Row arranges visible children horizontally by width and weight.
type Row struct {
	rasm.Base
	rasm.StackLayout
}

// New lays out children with options.
func New(o Opt, children ...rasm.Widget) *Row {
	return rasm.InitStack(&Row{}, rasm.StackOpt(o), children)
}

// WidgetInfo returns the row widget's class metadata.
func (*Row) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "row", Caps: rasm.CapRow}
}

// Measure computes the natural size of the horizontal stack.
func (n *Row) Measure(rd *rasm.Renderer) (float32, float32) {
	gap, p := n.Gap(rd, rd.SpaceX()), n.Inset(rd)

	var w, h float32

	count := 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		cw, ch := rasm.Natural(c, rd)

		w += cw

		if count > 0 {
			w += gap
		}

		h = max(h, ch)
		count++
	}

	return w + 2*p, h + 2*p
}

// Arrange shares space by weight after reserving fixed widths.
func (n *Row) Arrange(rd *rasm.Renderer) {
	gap, p := n.Gap(rd, rd.SpaceX()), n.Inset(rd)
	count := 0

	var fixed, total float32

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		count++

		if c.Weight <= 0 { // weight 0: natural width (icon buttons)
			cw, _ := rasm.Natural(c, rd)

			fixed += cw
		} else {
			total += c.Weight
		}
	}

	if count == 0 {
		return
	}

	r := n.LayoutRect
	avail := max(0, r.W()-2*p-gap*float32(count-1)-fixed)

	x := r.Xmin + p
	k := 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		c.Corners = n.JoinCorners(k, count, rasm.CnrTL|rasm.CnrBL, rasm.CnrTR|rasm.CnrBR)

		var cw float32

		switch {
		case c.Weight <= 0:
			cw, _ = rasm.Natural(c, rd)
		case k == count-1 && avail > 0:
			cw = max(0, r.Xmax-p-x)
		default:
			cw = avail * c.Weight / total
		}

		rasm.Arrange(c, x, r.Ymin+p, cw, r.H()-2*p, rd)

		x += cw + gap
		k++
	}
}
