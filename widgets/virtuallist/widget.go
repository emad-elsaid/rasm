// SPDX-License-Identifier: GPL-3.0-or-later

// Package virtuallist mounts only the visible rows of a variable-height vertical list.
package virtuallist

import (
	"cmp"
	"math"
	"sort"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/scroll"
)

// VirtualList owns its mounted widgets and caches measured heights by model index.
type VirtualList struct {
	rasm.Base
	scroll.Viewport
	Count     int                         // Model length; use SetCount or Prepend after Init.
	Build     func(index int) rasm.Widget // Return a fresh detached widget for each zero-based index.
	Rows      int                         // Viewport height in layout units; zero uses eight.
	Height    int                         // Preferred pixel height, overriding Rows when positive.
	Estimate  int                         // Estimated row height in pixels; zero uses one layout unit.
	FollowEnd bool                        // Start at the bottom and follow growth until the user scrolls away.

	width         float32
	epoch         *rasm.LayoutEpoch
	scale         float32
	heights       heights
	pending       map[int]bool
	adding        *rasm.Base
	start         int // Model index of Child(0).
	first         int // Scroll anchor for the next layout.
	appliedScroll int // Last input consumed by the row anchor.
	inset         float32
	pinned        bool
}

// New builds rows on demand; build must return a fresh detached widget for each zero-based index.
func New(count int, build func(index int) rasm.Widget, o Opt) *VirtualList {
	v := &VirtualList{
		Count: count, Build: build, Height: o.Height, Estimate: o.Estimate, FollowEnd: o.FollowEnd,
	}
	v.Init()
	o.Apply(v)

	return v
}

// Init binds the viewport once without building any rows.
func (v *VirtualList) Init() {
	if v.OwnerBase() != nil {
		return
	}

	v.Count = max(0, v.Count)
	v.pinned = v.FollowEnd
	rasm.InitBase(v, &v.Viewport)
}

// Accept admits only the row being mounted by the list.
func (v *VirtualList) Accept(child *rasm.Base) bool {
	return child != nil && child == v.adding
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
	if total == v.Count {
		return
	}

	v.anchor()

	if total == 0 {
		clear(v.pending)
		v.heights.reset(v.heights.estimate)

		v.first, v.inset = 0, 0
		v.pinned = v.FollowEnd
	} else if total < v.Count {
		for key := range v.heights.rows {
			i := key - v.heights.origin
			if i >= total {
				v.heights.set(i, 0)
			}
		}
	}

	v.Count = total
	v.releaseFrom(max(0, total-v.start))
	v.Relayout()
}

// Prepend keeps measured heights and the viewport anchor, rebuilding visible rows with their new indices.
func (v *VirtualList) Prepend(added int) {
	if added <= 0 {
		return
	}

	v.anchor()
	clear(v.pending)

	if v.Count > 0 {
		v.first += added

		v.heights.origin -= added
	}

	v.Count += added
	v.releaseFrom(0)
	v.Relayout()
}

// Refresh invalidates one changed model row and rebuilds it when visible.
func (v *VirtualList) Refresh(index int) {
	if index < 0 || index >= v.Count {
		return
	}

	if v.pending == nil {
		v.pending = make(map[int]bool)
	}

	v.pending[index] = true
	v.Relayout()
}

// ScrollToItem aligns index to the top where possible, ignoring invalid indices.
func (v *VirtualList) ScrollToItem(index int) {
	if index < 0 || index >= v.Count {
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
	h := float32(v.Height)
	if h <= 0 {
		h = float32(cmp.Or(v.Rows, 8)) * rd.LayoutUnit()
	}

	return 12 * rd.LayoutUnit(), h
}

// Arrange fills the viewport around the current row anchor, reserving a stable scrollbar lane.
func (v *VirtualList) Arrange(rd *rasm.Renderer) {
	v.anchor()
	rasm.Natural(v, rd)

	r := v.LayoutRect
	width := max(1, r.W()-scroll.BarWidth(rd))

	estimate := float32(v.Estimate)
	if estimate <= 0 {
		estimate = max(1, rd.LayoutUnit())
	}

	if width != v.width || v.scale != rd.ViewScale || v.epoch != rd.LayoutEpoch() || estimate != v.heights.estimate {
		v.width, v.scale, v.epoch = width, rd.ViewScale, rd.LayoutEpoch()
		v.heights.reset(estimate)
	}

	if r.H() <= 0 || r.W() <= 0 {
		clear(v.pending)
		v.releaseFrom(0)

		return
	}

	v.mount(rd)

	y := r.Ymin - v.inset

	for slot := range v.ChildCount() {
		h := v.heights.rows[v.heights.origin+v.start+slot]
		rasm.Arrange(v.Child(slot), r.Xmin, y, width, h, rd)

		y += h
	}

	total := v.heights.top(v.Count)
	v.SetExtent(float32(total))

	v.appliedScroll = int(math.Round(v.heights.top(v.first) + float64(v.inset)))
	if v.ScrollPos() != v.appliedScroll {
		v.Invalidate()
	}

	v.Scroll = v.appliedScroll
	v.pinned = v.FollowEnd && v.appliedScroll >= int(math.Round(total-float64(r.H())))
}

func (v *VirtualList) anchor() {
	// Interpret input against the same heights that set the scrollbar range.
	v.applyScroll()

	if v.inset < -v.LayoutRect.H() {
		v.seek(int(math.Round(v.heights.top(v.first) + float64(v.inset))))
	}

	for i := range v.pending {
		v.heights.set(i, 0)
	}
}

func (v *VirtualList) applyScroll() {
	pos := v.ScrollPos()
	if pos == v.appliedScroll {
		return
	}

	delta := pos - v.appliedScroll

	v.appliedScroll = pos
	v.pinned = pos > 0 && pos >= int(math.Round(v.heights.top(v.Count)-float64(v.LayoutRect.H())))

	if pos > 0 && delta < 0 && delta >= -v.H {
		v.inset += float32(delta)

		return
	}

	v.seek(pos)
}

func (v *VirtualList) seek(pos int) {
	v.first = v.heights.at(max(0, pos), v.Count)
	v.inset = max(0, float32(float64(pos)-v.heights.top(v.first)))
}

func (v *VirtualList) mount(rd *rasm.Renderer) {
	if v.pinned || v.first >= v.Count {
		v.first, v.inset = v.Count, 0
	}

	refresh := v.pending

	v.pending = nil

	anchor, old := v.first, v.ChildCount()
	last := v.fill(func(index int) float32 {
		// Expanding left puts every new row after this index; expanding right puts them before it.
		slot := min(max(0, index-v.start), old)
		if index >= anchor {
			slot += v.ChildCount() - old
		}

		if index >= v.start && index < v.start+old && !refresh[index] {
			return v.rowHeight(rd, index, v.Child(slot).BaseWidget())
		}

		row := v.buildRow(index)
		height := v.rowHeight(rd, index, row)
		v.add(row, slot)

		return height
	})
	v.trim(v.start+old, last, refresh)

	v.start = v.first

	if v.pending != nil {
		v.Reflow()
	} else {
		clear(refresh)

		v.pending = refresh
	}
}

func (v *VirtualList) add(row *rasm.Base, slot int) {
	v.adding = row

	ok := v.AddAt(row, slot)

	v.adding = nil

	if !ok {
		panic("virtuallist: cannot mount row")
	}
}

func (v *VirtualList) buildRow(index int) *rasm.Base {
	if v.Build == nil {
		panic("virtuallist: non-empty list requires Build")
	}

	row := rasm.InitBase(v.Build(index))
	if row == nil || row.ParentWidget() != nil || row.Ctx() != nil || v.IsWithin(row) {
		panic("virtuallist: Build must return a fresh detached widget")
	}

	return row
}

func (v *VirtualList) fill(rowHeight func(int) float32) int {
	last, bottom := v.first, -v.inset

	for v.inset < 0 && v.first > 0 {
		v.first--

		v.inset += rowHeight(v.first)
	}

	if v.inset < 0 {
		bottom, v.inset = bottom+v.inset, 0
	}

	height := v.LayoutRect.H()

	for last < v.Count && bottom < height {
		h := rowHeight(last)
		if last == v.first && v.inset >= h {
			v.inset = h - 1
			bottom = -v.inset
		}

		bottom += h
		last++
	}

	if bottom < height {
		bottom += v.inset
		for bottom < height && v.first > 0 {
			v.first--

			bottom += rowHeight(v.first)
		}

		v.inset = max(0, bottom-height)
	}

	return last
}

func (v *VirtualList) rowHeight(rd *rasm.Renderer, index int, row *rasm.Base) float32 {
	if h := v.heights.rows[v.heights.origin+index]; h == 0 {
		rasm.Arrange(row, v.LayoutRect.Xmin, v.LayoutRect.Ymin, v.width, v.heights.estimate, rd)

		row.ResetMeasurement()
	} else if row.ParentWidget() == nil {
		return h
	}

	_, height := rasm.Natural(row, rd)

	height = max(1, height)
	v.heights.set(index, height)

	return height
}

func (v *VirtualList) trim(oldEnd, last int, refresh map[int]bool) {
	// Walk both ranges backwards; a replacement sits just before the old row at the same index.
	for slot := v.ChildCount() - 1; oldEnd > v.start; slot-- {
		if last > v.first && last > oldEnd {
			last--

			continue
		}

		if last > v.first && last == oldEnd && !refresh[last-1] {
			last--
		} else {
			v.Child(slot).BaseWidget().Free()
		}

		oldEnd--
	}
}

func (v *VirtualList) releaseFrom(slot int) {
	for i := v.ChildCount() - 1; i >= slot; i-- {
		v.Child(i).BaseWidget().Free()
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
