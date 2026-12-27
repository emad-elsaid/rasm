// SPDX-License-Identifier: GPL-3.0-or-later

// Package virtuallist mounts only the visible rows of a variable-height vertical list.
package virtuallist

import (
	"math"
	"sort"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/scroll"
)

// VirtualList owns its mounted widgets and caches measured heights by model index.
type VirtualList struct {
	rasm.Base
	scroll.Viewport
	children                rasm.ChildList
	Rows                    int
	build                   func(int) rasm.Widget
	count, height, estimate int
	width                   float32
	epoch                   *rasm.LayoutEpoch
	scale                   float32
	heights                 heights
	mounted                 map[int]*rasm.Base
	pending                 map[int]bool
	start                   int
	first                   int
	appliedScroll           int // Last input consumed by the row anchor.
	inset                   float32
	follow, pinned          bool
}

// New builds rows on demand; build must return a fresh detached widget for each zero-based index.
func New(count int, build func(index int) rasm.Widget, o Opt) *VirtualList {
	v := &VirtualList{
		build: build, count: max(0, count), height: o.Height, estimate: o.Estimate,
		follow: o.FollowEnd, pinned: o.FollowEnd, mounted: make(map[int]*rasm.Base),
		pending: make(map[int]bool), Rows: 8,
	}
	rasm.InitBase(v, &v.Viewport, &v.children)
	o.Apply(v)

	return v
}

// WidgetInfo identifies the interactive scrolling viewport.
func (*VirtualList) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "virtuallist", Flags: rasm.ClsInteractive}
}

// SetRows sets the viewport height in rows when no pixel height is configured.
func (v *VirtualList) SetRows(rows int) {
	v.Rows = rows
	v.Relayout()
}

// SetCount appends or removes rows at the end after the backing model changes.
func (v *VirtualList) SetCount(total int) {
	total = max(0, total)
	if total == v.count {
		return
	}

	v.anchor()

	if total == 0 {
		clear(v.mounted)
		v.heights.reset(v.heights.estimate)

		v.first, v.inset = 0, 0
		v.pinned = v.follow
	} else if total < v.count {
		for key := range v.heights.rows {
			i := key - v.heights.origin
			if i >= total {
				delete(v.mounted, i)
				v.heights.set(i, 0)
			}
		}
	}

	v.count = total
	v.Relayout()
}

// Prepend keeps measured heights and the viewport anchor, rebuilding visible rows with their new indices.
func (v *VirtualList) Prepend(added int) {
	if added <= 0 {
		return
	}

	v.anchor()

	if v.count > 0 {
		v.first += added

		v.heights.origin -= added
	}

	v.count += added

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
	v.appliedScroll = v.ScrollPos()
	v.pinned = false
	v.Relayout()
}

// ScrollToEnd shows the last row's bottom and resumes FollowEnd when enabled.
func (v *VirtualList) ScrollToEnd() {
	v.appliedScroll = v.ScrollPos()
	v.pinned = true
	v.Relayout()
}

// Measure reports the viewport size without constructing rows.
func (v *VirtualList) Measure(rd *rasm.Renderer) (width, height float32) {
	h := float32(v.height)
	if h <= 0 {
		h = float32(v.Rows) * rd.LayoutUnit()
	}

	return 12 * rd.LayoutUnit(), h
}

// Arrange fills the viewport around the current row anchor, reserving a stable scrollbar lane.
func (v *VirtualList) Arrange(rd *rasm.Renderer) {
	v.anchor()
	rasm.Natural(v, rd)

	r := v.LayoutRect
	width := max(1, r.W()-scroll.BarWidth(rd))

	if width != v.width || v.scale != rd.ViewScale || v.epoch != rd.LayoutEpoch() {
		v.width, v.scale, v.epoch = width, rd.ViewScale, rd.LayoutEpoch()

		estimate := float32(v.estimate)

		if estimate <= 0 {
			estimate = max(1, rd.LayoutUnit())
		}

		v.heights.reset(estimate)
	}

	if r.H() <= 0 || r.W() <= 0 {
		v.trim(0, 0)

		return
	}

	last := v.fill(rd)
	v.trim(v.first, last)

	v.start = v.first

	y := r.Ymin - v.inset

	for i := v.first; i < last; i++ {
		row := v.mounted[i]
		slot := i - v.first

		if slot >= v.ChildCount() || v.ChildBase(slot) != row {
			v.children.AddAt(row, slot)
		}

		h := v.heights.rows[v.heights.origin+i]
		if row.Parent() == &v.Base {
			rasm.Arrange(row, r.Xmin, y, width, h, rd)
		}

		y += h
	}

	total := v.heights.top(v.count)
	v.SetExtent(float32(total))

	v.appliedScroll = int(math.Round(v.heights.top(v.first) + float64(v.inset)))
	if v.ScrollPos() != v.appliedScroll {
		v.Invalidate()
	}

	v.Scroll = v.appliedScroll
	v.pinned = v.follow && v.appliedScroll >= int(math.Round(total-float64(r.H())))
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
	if pos == v.appliedScroll {
		return
	}

	delta := pos - v.appliedScroll

	v.appliedScroll = pos
	v.pinned = pos > 0 && pos >= int(math.Round(v.heights.top(v.count)-float64(v.LayoutRect.H())))

	if pos > 0 && delta < 0 && delta >= -v.H {
		v.inset += float32(delta)

		return
	}

	v.first = v.heights.at(max(0, pos), v.count)
	v.inset = max(0, float32(float64(pos)-v.heights.top(v.first)))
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
		if h := v.rowHeight(rd, v.first); v.inset >= h {
			v.inset = h - 1
		}
	}

	height := v.LayoutRect.H()
	last, bottom := v.first, -v.inset

	for last < v.count && bottom < height {
		bottom += v.rowHeight(rd, last)
		last++
	}

	if bottom < height {
		bottom += v.inset
		for bottom < height && v.first > 0 {
			v.first--

			bottom += v.rowHeight(rd, v.first)
		}

		v.inset = max(0, bottom-height)
	}

	return last
}

func (v *VirtualList) rowHeight(rd *rasm.Renderer, index int) float32 {
	row := v.mounted[index]
	if row == nil {
		row = rasm.InitWidget(v.build(index))
		if row == nil || row.Parent() != nil || row.Ctx() != nil {
			panic("virtuallist: build must return a fresh detached widget")
		}

		v.mounted[index] = row
	}

	h := v.heights.rows[v.heights.origin+index]
	if row.Parent() != nil && row.Parent() != &v.Base {
		if h == 0 {
			h = v.heights.estimate
			v.heights.set(index, h)
		}

		return h
	}

	if h == 0 {
		rasm.Arrange(row, v.LayoutRect.Xmin, v.LayoutRect.Ymin, v.width, v.heights.estimate, rd)

		row.ResetMeasurement()
	} else if row.Parent() == nil {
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

	for i := v.ChildCount() - 1; i >= 0; i-- {
		row := v.ChildBase(i)
		if v.mounted[v.start+i] != row && v.children.Remove(row) {
			row.Free()
		}
	}
}

// Stable keys grow backward for prepends and forward for appends.
type heights struct {
	estimate    float32
	origin      int
	rows        map[int]float32
	front, back fenwick
}

func (h *heights) reset(estimate float32) {
	*h = heights{estimate: estimate, rows: make(map[int]float32)}
}

func (h *heights) set(index int, height float32) {
	key := h.origin + index
	prev := h.rows[key]

	if prev == height {
		return
	}

	if prev == 0 {
		prev = h.estimate
	}

	if height == 0 {
		delete(h.rows, key)

		height = h.estimate
	} else {
		h.rows[key] = height
	}

	if height == prev {
		return
	}

	delta := float64(height) - float64(prev)
	if key < 0 {
		h.front.add(uint(-key), delta)
	} else {
		h.back.add(uint(key)+1, delta)
	}
}

func (h *heights) top(index int) float64 {
	key := h.origin + index
	y := float64(index)*float64(h.estimate) + h.offset(key) - h.offset(h.origin)

	// Repeated prepends and tail removals can wrap the stable keys.
	if key < h.origin {
		y += h.front.sum(h.front.root) + h.back.sum(h.back.root)
	}

	return y
}

func (h *heights) offset(key int) float64 {
	if key < 0 {
		return -h.front.sum(uint(-key))
	}

	return h.back.sum(uint(key))
}

func (h *heights) at(pixel, count int) int {
	return sort.Search(count, func(i int) bool {
		return h.top(i+1) > float64(pixel)
	})
}

// Each sparse tree covers only the measured deviations on one side of zero.
type fenwick struct {
	root   uint
	deltas map[uint]float64
}

func (f *fenwick) add(index uint, delta float64) {
	if f.root == 0 {
		f.root = 1
		f.deltas = make(map[uint]float64)
	}

	for f.root < index {
		f.deltas[2*f.root] = f.deltas[f.root]

		f.root *= 2
	}

	for i := index; i > 0 && i <= f.root; i += i & -i {
		f.deltas[i] += delta
		if f.deltas[i] == 0 {
			delete(f.deltas, i)
		}
	}
}

func (f *fenwick) sum(count uint) float64 {
	var sum float64

	for i := min(count, f.root); i > 0; i &= i - 1 {
		sum += f.deltas[i]
	}

	return sum
}
