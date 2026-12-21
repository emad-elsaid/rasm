// SPDX-License-Identifier: GPL-3.0-or-later

package richtext

import "github.com/emad-elsaid/rasm"

func (w *Richtext) blocks() ([]*Richtext, int) {
	return w.siblings(false)
}

func (w *Richtext) siblings(includeInactive bool) ([]*Richtext, int) {
	if w.Parent == nil {
		return []*Richtext{w}, 0
	}

	var blocks []*Richtext

	index := -1

	for _, kid := range w.Parent.Kids {
		b, ok := kid.Widget.(*Richtext)
		if !ok || !includeInactive && (!kid.Visible() || !kid.Enabled()) {
			if index >= 0 {
				break
			}

			blocks = blocks[:0]

			continue
		}

		if b == w {
			index = len(blocks)
		}

		blocks = append(blocks, b)
	}

	if index < 0 {
		return []*Richtext{w}, 0
	}

	return blocks, index
}

func nearest(blocks []*Richtext, x, y int) int {
	best, distance := 0, 0

	for i, b := range blocks {
		dx := x - rasm.ClampI(x, b.X, b.X+b.W)
		dy := y - rasm.ClampI(y, b.Y, b.Y+b.H)
		d := dx*dx + dy*dy

		if i == 0 || d < distance {
			best, distance = i, d
		}
	}

	return best
}

// Cleanup must reach the original selection even if a block is now hidden.
func (w *Richtext) clearSelection(keepAnchor bool) {
	blocks, _ := w.siblings(true)

	for _, b := range blocks {
		b.pressed = -1
		if !keepAnchor {
			b.anchor = -1
		}

		if b.start >= 0 {
			b.start, b.end = -1, -1
			b.Invalidate()
		}
	}
}

// Base setters can drop focus without calling FinishEdit.
func (w *Richtext) discardBlurred() {
	if w.start >= 0 && !w.hasSelectionFocus() {
		w.clearSelection(false)
	}
}

func (w *Richtext) hasSelectionFocus() bool {
	ctx := w.Ctx()
	if ctx == nil {
		return true
	}

	if ctx.Focus == nil || ctx.Focus.Parent != w.Parent {
		return false
	}

	_, ok := ctx.Focus.Widget.(*Richtext)

	return ok
}

func setAnchor(blocks []*Richtext, index, pos int) {
	for _, b := range blocks {
		b.anchor = -1
	}

	blocks[index].anchor = pos
}

func extend(blocks []*Richtext, index, pos int) {
	for i, b := range blocks {
		if b.anchor >= 0 {
			selectRange(blocks, i, b.anchor, index, pos)

			return
		}
	}

	blocks[index].anchor = 0
	selectRange(blocks, index, 0, index, pos)
}

func selectRange(blocks []*Richtext, first, start, last, end int) {
	if first > last || (first == last && start > end) {
		first, last = last, first
		start, end = end, start
	}

	for i, b := range blocks {
		a, z := -1, -1
		if i >= first && i <= last {
			a, z = 0, len(b.text)
			if i == first {
				a = start
			}

			if i == last {
				z = end
			}
		}

		if b.start != a || b.end != z {
			b.start, b.end = a, z
			b.Invalidate()
		}
	}
}
