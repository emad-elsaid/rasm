// SPDX-License-Identifier: GPL-3.0-or-later

package rowview

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Viewport tracks whole-row scrolling for fixed-height text views.
type Viewport struct {
	First int
	Rows  int
}

// Init starts at the first row and defaults to a ten-row view.
func (v *Viewport) Init(rows int) {
	if rows <= 0 {
		rows = 10
	}

	*v = Viewport{Rows: rows}
}

// LastStart returns the first row of the last page.
func (v *Viewport) LastStart(n *rasm.Base, rd *rasm.Renderer, count int) int {
	return max(0, count-max(1, n.H/rd.Unit()))
}

// ScrollRows moves by whole rows and lets the parent scroll at either end.
func (v *Viewport) ScrollRows(n *rasm.Base, end, delta int) int {
	next := scalar.ClampI(v.First-delta, 0, end)
	if next == v.First {
		return 0
	}

	v.First = next

	n.Invalidate()

	return 1
}

// DrawRows clips the viewport and paints only rows intersecting it.
func (v *Viewport) DrawRows(n *rasm.Base, rd *rasm.Renderer, count int, draw func(index, y int)) {
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	defer rd.ClipPop()

	y := n.Y
	for i := v.First; i < count && y < n.Y+n.H; i++ {
		draw(i, y)

		y += rd.Unit()
	}
}
