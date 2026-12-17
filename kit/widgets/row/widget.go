// SPDX-License-Identifier: GPL-3.0-or-later

// Package row shares horizontal space by child weight.
package row

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// Row arranges visible children horizontally by width and weight.
type Row struct {
	kit.Base
	kit.StackLayout
}

// New lays out children with options.
func New(o Opt, children ...kit.Widget) *Row {
	return kit.InitStack(&Row{}, o, children)
}

// WidgetInfo returns the row widget's class metadata.
func (*Row) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "row", Caps: kit.CapRow}
}

// Measure computes the natural size of the horizontal stack.
func (n *Row) Measure(rd *kit.Renderer) (int, int) {
	gap, p := n.Gap(true), n.Padding
	w, h, count := 0, 0, 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		cw, ch := kit.Natural(c, rd)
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
func (n *Row) Arrange(rd *kit.Renderer) {
	gap, p := n.Gap(true), n.Padding
	count, fixed := 0, 0
	total := float32(0)

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		count++
		if c.Weight <= 0 { // weight 0: natural width (icon buttons)
			cw, _ := kit.Natural(c, rd)
			fixed += cw
		} else {
			total += c.Weight
		}
	}
	if count == 0 {
		return
	}
	avail := float32(max(0, n.W-2*p-gap*(count-1)-fixed))
	if total <= 0 {
		total = 1
	}
	x := float32(n.X + p)
	k := 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		c.Corners = n.JoinCorners(k, count, kit.CnrTL|kit.CnrBL, kit.CnrTR|kit.CnrBR)
		var cw float32
		if c.Weight <= 0 {
			nw, _ := kit.Natural(c, rd)
			cw = float32(nw)
		} else {
			cw = avail * c.Weight / total
		}
		x0, x1 := kit.IRound(x), kit.IRound(x+cw)
		kit.Arrange(c, x0, n.Y+p, x1-x0, n.H-2*p, rd)
		x += cw + float32(gap)
		k++
	}
}
