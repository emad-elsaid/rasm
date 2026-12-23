// SPDX-License-Identifier: GPL-3.0-or-later

// Package grid arranges children in equal-width columns.
package grid

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
)

// Grid lays out children in equal-width columns.
type Grid struct {
	rasm.Base
	rasm.StackLayout
	Columns int
}

// New creates a grid with options.
func New(o Opt, children ...rasm.Widget) *Grid {
	n := rasm.InitStack(&Grid{Columns: 2}, o.StackOpt, children)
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
func (v *Grid) SetColumns(c int) {
	n := &v.Base
	n.Stale()

	v.Columns = c

	rasm.Relayout(n)
}

func gridGaps(rd *rasm.Renderer, s *Grid) (int, int) {
	if s.Spacing >= 0 {
		return s.Spacing, s.Spacing
	}

	return rd.SpaceX(), rd.SpaceY()
}

// Measure uses the widest child for each column and the tallest in each row.
func (n *Grid) Measure(rd *rasm.Renderer) (int, int) {
	cols := max(1, n.Columns)
	gap, rowGap := gridGaps(rd, n)
	cw, h, rowh, k, rows := 0, 0, 0, 0, 0

	for _, c := range n.Kids {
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

	return cw*cols + gap*(cols-1), h + rowGap*max(0, rows-1)
}

// Arrange fills equal-width columns in row-major order.
func (n *Grid) Arrange(rd *rasm.Renderer) {
	cols := max(1, n.Columns)
	gap, rowGap := gridGaps(rd, n)
	cw := float32(n.W-gap*(cols-1)) / float32(cols)
	y := n.Y
	k, rowh := 0, 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}

		_, h := rasm.Natural(c, rd)
		col := k % cols
		x0 := core.IRound(float32(n.X) + float32(col)*(cw+float32(gap)))
		x1 := core.IRound(float32(n.X) + float32(col)*(cw+float32(gap)) + cw)
		rasm.Arrange(c, x0, y, x1-x0, h, rd)

		rowh = max(rowh, h)
		if col == cols-1 {
			y += rowh + rowGap

			rowh = 0
		}

		k++
	}
}
