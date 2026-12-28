// SPDX-License-Identifier: GPL-3.0-or-later

// Package grid arranges children in equal-width columns.
package grid

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Grid lays out children in equal-width columns.
type Grid struct {
	rasm.Base
	flex.Gutters
	Columns int
}

// New creates a grid with options.
func New(o Opt, children ...rasm.Widget) *Grid {
	n := &Grid{Columns: 2, Align: o.Align, Padding: o.Padding, Spacing: -1}
	if o.Spacing != nil {
		n.Spacing = *o.Spacing
	}

	n.InitFor(n, o.Opt, children)

	if o.Columns != nil {
		n.SetColumns(*o.Columns)
	}

	return n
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

// Measure uses the widest child for each column and the tallest in each row.
func (n *Grid) Measure(rd *rasm.Renderer) (width, height float32) {
	cols := max(1, n.Columns)
	gap, rowGap := gridGaps(rd, n)

	var cw, h, rowh float32

	k, rows := 0, 0

	for _, c := range n.ChildBases() {
		if !c.Visible() {
			continue
		}

		w, hh := rasm.Natural(c, rd)

		cw = max(cw, w)
		rowh = max(rowh, hh)
		k++

		if k%cols == 0 {
			h += rowh

			rowh = 0
			rows++
		}
	}

	if k%cols != 0 {
		h += rowh
		rows++
	}

	padding := 2 * n.Inset(rd)

	return cw*float32(cols) + gap*float32(cols-1) + padding, h + rowGap*float32(max(0, rows-1)) + padding
}

// Arrange fills equal-width columns in row-major order.
func (n *Grid) Arrange(rd *rasm.Renderer) {
	cols := max(1, n.Columns)
	gap, rowGap := gridGaps(rd, n)
	r := n.LayoutRect
	p := n.Inset(rd)

	r.Xmin += p

	r.Xmax -= p

	step := (r.W() + gap) / float32(cols)
	y := r.Ymin + p
	k := 0

	var rowh float32

	for _, c := range n.ChildBases() {
		if !c.Visible() {
			continue
		}

		_, h := rasm.Natural(c, rd)
		col := k % cols
		x := r.Xmin + float32(col)*step
		right := r.Xmin + float32(col+1)*step - gap

		if col == cols-1 {
			right = r.Xmax
		}

		rasm.Arrange(c, x, y, right-x, h, rd)

		rowh = max(rowh, h)
		if col == cols-1 {
			y += rowh + rowGap

			rowh = 0
		}

		k++
	}
}
