// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"sort"

	"github.com/emad-elsaid/rasm"
)

// Arrange keeps the highlighted row in view when the window or menu changes size.
func (n *Menu) Arrange(_ *rasm.Renderer) {
	n.offsets = n.offsets[:0]
	n.scroll = min(n.scroll, n.scrollLimit())
	n.reveal(n.Hot)
}

// Wheel scrolls the rows beneath a fixed header and closes displaced submenus.
func (n *Menu) Wheel(e *rasm.InputEvent) int {
	limit := n.scrollLimit()
	step := e.Delta * menuRowH(n) * 2

	if e.WheelY != 0 {
		step = rasm.ScrollTake(&n.wheelRem, e.WheelY)
	}

	next := rasm.ClampI(n.scroll-step, 0, limit)
	if rasm.ScrollAtEnd(next, limit, e.WheelY) {
		n.wheelRem = 0
	}

	if next != n.scroll {
		n.scroll = next
		n.Hot = menuRowAt(n, e.Y)

		if menuChildRow(n) >= 0 {
			n.Ctx().ClosePopupsAfter(n)
		}

		rasm.Invalidate(n)
	}

	return 1
}

func (n *Menu) rowOffsets() []int {
	if len(n.offsets) == 0 {
		row, sep := menuRowH(n), menuSepH(n)
		items := menuItems(n)

		if cap(n.offsets) < len(items)+1 || len(items)+1 < cap(n.offsets)/4 {
			n.offsets = make([]int, len(items)+1)
		} else {
			n.offsets = n.offsets[:len(items)+1]
		}

		for i := range items {
			h := row
			if menuSpecIsSep(&items[i]) {
				h = sep
			}

			n.offsets[i+1] = n.offsets[i] + h
		}
	}

	return n.offsets
}

func (n *Menu) viewport() rasm.Rect {
	p := min(menuPad(n), n.H/4, n.W/4)
	title := menuTitleH(n)

	if n.H-2*p < title+menuRowH(n) {
		title = 0
	}

	return rasm.R(n.X+p, n.Y+p+title, n.W-2*p, n.H-2*p-title)
}

func (n *Menu) scrollLimit() int {
	offsets := n.rowOffsets()

	return max(0, offsets[len(offsets)-1]-n.viewport().H())
}

func (n *Menu) reveal(row int) {
	if row < 0 || row >= n.RowCount() {
		return
	}

	offsets := n.rowOffsets()

	n.scroll = min(offsets[row], max(n.scroll, offsets[row+1]-n.viewport().H()))
}

func (n *Menu) rowIndex(y int) int {
	offsets := n.rowOffsets()
	pos := y - n.viewport().Ymin + n.scroll

	return sort.Search(len(offsets)-1, func(i int) bool { return offsets[i+1] > pos })
}

func menuRowGeom(n *Menu, row int) (y, h int) {
	offsets := n.rowOffsets()
	if row < 0 || row >= len(offsets)-1 {
		return n.viewport().Ymin + offsets[len(offsets)-1] - n.scroll, 0
	}

	return n.viewport().Ymin + offsets[row] - n.scroll, offsets[row+1] - offsets[row]
}

func menuRowAt(n *Menu, y int) int {
	v := n.viewport()
	if y < v.Ymin || y >= v.Ymax {
		return -1
	}

	items := menuItems(n)
	i := n.rowIndex(y)

	if i >= len(items) || menuSpecIsSep(&items[i]) || items[i].Enabled == 0 {
		return -1
	}

	return i
}
