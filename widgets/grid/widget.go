// SPDX-License-Identifier: GPL-3.0-or-later

// Package grid arranges children in equal-width columns.
package grid

import (
	"cmp"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Grid lays out children in equal-width columns.
type Grid struct {
	rasm.Base
	flex.Gutters

	Content []rasm.Widget
	Columns int
}

// Init binds the grid at its final address.
func (n *Grid) Init() {
	if n.Widget() != nil {
		return
	}

	n.Columns = n.columns()

	n.Bind(n, n.Content)

	n.Content = nil
}

// WidgetInfo returns the grid widget's class metadata.
func (*Grid) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "grid"}
}

// SetColumns sets the requested column count.
func (n *Grid) SetColumns(c int) {
	n.Stale()

	n.Columns = c

	n.Relayout()
}

func gridGaps(rd *rasm.Renderer, s *Grid) (horizontal, vertical float32) {
	return s.Gap(rd, rd.SpaceX()), s.Gap(rd, rd.SpaceY())
}

// LayoutWidget sizes equal-width cells and advances each row by its tallest child.
func (n *Grid) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, available float32) (width, height float32) {
	cols := max(1, n.columns())
	gap, rowGap := gridGaps(rd, n)
	p := n.Inset(rd)
	start, end := n.LayoutRect.Xmin+p, n.LayoutRect.Xmin+available-p

	if phase == rasm.PhaseArrange {
		end = n.LayoutRect.Xmax - p
	}

	step := (end - start + gap) / float32(cols)
	y := n.LayoutRect.Ymin + p

	var cw, h, rowh float32

	k := 0

	for _, c := range n.ChildBases() {
		if !c.Visible() {
			continue
		}

		col := k % cols
		if col == 0 && k > 0 {
			h += rowh + rowGap
			y += rowh + rowGap

			rowh = 0
		}

		x := start + float32(col)*step
		right := start + float32(col+1)*step - gap

		if col == cols-1 {
			right = end
		}

		w, hh := rasm.NaturalAtWidth(c, rd, max(0, right-x))
		if phase == rasm.PhaseArrange {
			rasm.Arrange(c, x, y, right-x, hh, rd)
		}

		cw = max(cw, w)
		rowh = max(rowh, hh)
		k++
	}

	return cw*float32(cols) + gap*float32(cols-1) + 2*p, h + rowh + 2*p
}

func (n *Grid) columns() int {
	return cmp.Or(n.Columns, 2)
}
