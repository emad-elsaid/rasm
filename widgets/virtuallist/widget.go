// SPDX-License-Identifier: GPL-3.0-or-later

// Package virtuallist mounts only the visible rows of a variable-height vertical list.
package virtuallist

import (
	"slices"
	"sort"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/scroll"
)

// VirtualList owns its mounted widgets and caches measured heights by model index.
type VirtualList struct {
	scroll.Scroll
	build                   func(int) rasm.Widget
	count, height, estimate int
	width                   int
	epoch                   *rasm.LayoutEpoch
	scale                   float32
	heights                 heights
	mounted                 map[int]*rasm.Base
	pending                 map[int]bool
	start                   int
	first, inset, position  int
	follow, pinned          bool
}

// New builds rows on demand; build must return a fresh detached widget for each zero-based index.
func New(count int, build func(index int) rasm.Widget, o Opt) *VirtualList {
	v := &VirtualList{
		build: build, count: max(0, count), height: o.Height, estimate: o.Estimate,
		follow: o.FollowEnd, pinned: o.FollowEnd, mounted: make(map[int]*rasm.Base),
		pending: make(map[int]bool),
	}
	rasm.InitBase(v, &v.VerticalScroll, &v.RowCount)
	v.SetRows(8)
	o.Apply(v)

	return v
}

// WidgetInfo identifies the interactive scrolling viewport.
func (*VirtualList) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "virtuallist", Flags: rasm.ClsInteractive}
}

// SetCount appends or removes rows at the end after the backing model changes.
func (v *VirtualList) SetCount(total int) {
	total = max(0, total)
	if total == v.count {
		return
	}

	v.anchor()

	if total < v.count {
		for i := range v.heights.rows {
			if i >= total {
				delete(v.mounted, i)
				v.heights.set(i, 0)
			}
		}
	}

	if total == 0 {
		v.first, v.inset = 0, 0
		v.pinned = v.follow
	}

	v.count = total
	v.Relayout()
}

// Prepend accounts for added history while keeping the same row and pixel inset in view.
func (v *VirtualList) Prepend(added int) {
	if added <= 0 {
		return
	}

	v.anchor()

	if v.count > 0 {
		v.first += added
	}

	v.count += added

	rows := v.heights.rows
	v.heights.reset(v.heights.estimate)

	for i, height := range rows {
		v.heights.set(i+added, height)
	}

	clear(v.mounted)
	v.Relayout()
}

// Refresh invalidates one changed model row and rebuilds it when visible.
func (v *VirtualList) Refresh(index int) {
	if index < 0 || index >= v.count {
		return
	}

	v.pending[index] = true
	v.Relayout()
}

// ScrollToItem aligns index to the top where possible, ignoring invalid indices.
func (v *VirtualList) ScrollToItem(index int) {
	if index < 0 || index >= v.count {
		return
	}

	v.first, v.inset = index, 0
	v.position = v.ScrollPos()
	v.pinned = false
	v.Relayout()
}

// ScrollToEnd shows the last row's bottom and resumes FollowEnd when enabled.
func (v *VirtualList) ScrollToEnd() {
	v.position = v.ScrollPos()
	v.pinned = true
	v.Relayout()
}

// Measure reports the viewport size without constructing rows.
func (v *VirtualList) Measure(rd *rasm.Renderer) (int, int) {
	h := v.height
	if h <= 0 {
		h = v.Rows * rd.Unit()
	}

	return 12 * rd.Unit(), h
}

// Arrange fills the viewport around the current row anchor, reserving a stable scrollbar lane.
func (v *VirtualList) Arrange(rd *rasm.Renderer) {
	v.anchor()
	rasm.Natural(v, rd)

	width := max(1, v.W-scroll.BarWidth(rd))
	if width != v.width || v.scale != rd.ViewScale || v.epoch != v.NatGen {
		v.width, v.scale, v.epoch = width, rd.ViewScale, v.NatGen

		estimate := v.estimate

		if estimate <= 0 {
			estimate = max(1, rd.Unit())
		}

		v.heights.reset(estimate)
	}

	if v.H <= 0 || v.W <= 0 {
		v.trim(0, 0)

		return
	}

	last := v.fill(rd)
	v.trim(v.first, last)

	v.start = v.first

	y := v.Y - v.inset

	for i := v.first; i < last; i++ {
		row := v.mounted[i]
		slot := i - v.first

		if slot >= len(v.Kids) || v.Kids[slot] != row {
			v.AddAt(row, slot)
		}

		h := v.heights.rows[i]
		rasm.Arrange(row, v.X, y, width, h, rd)

		y += h
	}

	total := v.heights.top(v.count)
	v.SetExtent(total)

	v.position = v.heights.top(v.first) + v.inset
	if v.ScrollPos() != v.position {
		v.Invalidate()
	}

	v.VerticalScroll.Scroll = v.position
	v.pinned = v.follow && v.position+v.H >= total
}

func (v *VirtualList) anchor() {
	// Interpret input against the same heights that set the scrollbar range.
	v.applyScroll()

	for i := range v.pending {
		delete(v.mounted, i)
		v.heights.set(i, 0)
	}

	clear(v.pending)
}

func (v *VirtualList) applyScroll() {
	pos := v.ScrollPos()
	if pos == v.position {
		return
	}

	delta := pos - v.position

	v.position = pos
	v.pinned = pos > 0 && pos+v.H >= v.heights.top(v.count)

	if pos > 0 && delta < 0 && delta >= -v.H {
		v.inset += delta

		return
	}

	v.first = v.heights.at(max(0, pos), v.count)
	v.inset = max(0, pos-v.heights.top(v.first))
}

func (v *VirtualList) fill(rd *rasm.Renderer) int {
	if v.pinned || v.first >= v.count {
		v.first, v.inset = v.count, 0
	}

	for v.inset < 0 && v.first > 0 {
		v.first--

		v.inset += v.rowHeight(rd, v.first)
	}

	v.inset = max(0, v.inset)
	if v.first < v.count {
		v.inset = min(v.inset, v.rowHeight(rd, v.first)-1)
	}

	last, bottom := v.first, -v.inset
	for last < v.count && bottom < v.H {
		bottom += v.rowHeight(rd, last)
		last++
	}

	if bottom < v.H {
		bottom += v.inset
		for bottom < v.H && v.first > 0 {
			v.first--

			bottom += v.rowHeight(rd, v.first)
		}

		v.inset = max(0, bottom-v.H)
	}

	return last
}

func (v *VirtualList) rowHeight(rd *rasm.Renderer, index int) int {
	row := v.mounted[index]
	if row == nil {
		row = rasm.BaseOf(v.build(index))
		v.mounted[index] = row
	}

	if h := v.heights.rows[index]; h == 0 {
		rasm.Arrange(row, v.X, v.Y, v.width, v.heights.estimate, rd)

		row.NatGen = nil
	} else if row.Parent == nil {
		return h
	}

	_, height := rasm.Natural(row, rd)

	height = max(1, height)
	v.heights.set(index, height)

	return height
}

func (v *VirtualList) trim(first, last int) {
	for i := range v.mounted {
		if i < first || i >= last {
			delete(v.mounted, i)
		}
	}

	for i, row := range slices.Backward(v.Kids) {
		if v.mounted[v.start+i] != row {
			row.Free()
		}
	}
}

// heights stores measured rows and a sparse Fenwick tree of deviations from the estimate.
type heights struct {
	estimate int
	rows     map[int]int
	deltas   map[int]int
}

func (h *heights) reset(estimate int) {
	h.estimate = estimate
	h.rows = make(map[int]int)
	h.deltas = make(map[int]int)
}

func (h *heights) set(index, height int) {
	prev := h.rows[index]
	if prev == height {
		return
	}

	if prev == 0 {
		prev = h.estimate
	}

	if height == 0 {
		delete(h.rows, index)

		height = h.estimate
	} else {
		h.rows[index] = height
	}

	if height == prev {
		return
	}

	// Include future appends without resizing the tree.
	for i := index + 1; i > 0; i += i & -i {
		h.deltas[i] += height - prev
		if h.deltas[i] == 0 {
			delete(h.deltas, i)
		}
	}
}

func (h *heights) top(index int) int {
	y := index * h.estimate

	for i := index; i > 0; i &= i - 1 {
		y += h.deltas[i]
	}

	return y
}

func (h *heights) at(pixel, count int) int {
	return sort.Search(count, func(i int) bool {
		return h.top(i+1) > pixel
	})
}
