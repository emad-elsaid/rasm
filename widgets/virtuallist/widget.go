// SPDX-License-Identifier: GPL-3.0-or-later

// Package virtuallist mounts only the visible rows of a variable-height vertical list.
package virtuallist

import (
	"cmp"
	"math"
	"slices"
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
	gaps          []int // Missing model indices until the next layout.
	start         int   // Start of the mounted model range.
	first         int   // Scroll anchor for the next layout.
	appliedScroll int   // Last input consumed by the row anchor.
	inset         float32
	pinned        bool
	arranging     bool
	changed       bool // A callback requested another layout.
	discard       bool // Truncation or prepend invalidated staged rows.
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

// Detach keeps later rows at their model indices when a child leaves the middle of the list.
func (v *VirtualList) Detach(child *rasm.Base) {
	if !child.Detaching() {
		return
	}

	v.Stale()

	for slot := v.ChildCount() - 1; slot >= 0; slot-- {
		if v.Child(slot).BaseWidget() != child {
			continue
		}

		if slot+1 < v.ChildCount() {
			index := v.modelIndex(slot)

			v.gaps = slices.Insert(v.gaps, index-v.start-slot, index)
		}

		return
	}
}

// WidgetInfo identifies the interactive scrolling viewport.
func (*VirtualList) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "virtuallist", Flags: rasm.ClsInteractive}
}

// SetRows sets the viewport height in rows when no pixel height is configured.
func (v *VirtualList) SetRows(rows int) {
	v.Rows = rows
	v.requestLayout()
}

// SetCount appends or removes rows at the end after the backing model changes.
func (v *VirtualList) SetCount(total int) {
	total = max(0, total)
	if total == v.Count {
		return
	}

	v.anchor()

	shrink := total < v.Count

	v.Count = total

	if total == 0 {
		clear(v.pending)
		v.heights.reset(v.heights.estimate)

		v.first, v.inset = 0, 0
		v.pinned = v.FollowEnd
	} else if shrink {
		for key := range v.heights.rows {
			i := key - v.heights.origin
			if i >= total {
				v.heights.set(i, 0)
			}
		}
	}

	if shrink {
		v.discard = true
		v.trim(0, total, nil)
	}

	v.requestLayout()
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

	v.discard = true
	v.trim(0, 0, nil)
	v.requestLayout()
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
	v.requestLayout()
}

// ScrollToItem aligns index to the top where possible, ignoring invalid indices.
func (v *VirtualList) ScrollToItem(index int) {
	if index < 0 || index >= v.Count {
		return
	}

	v.first, v.inset = index, 0
	v.appliedScroll = v.ScrollPos()
	v.pinned = false
	v.requestLayout()
}

// ScrollToEnd shows the last row's bottom and resumes FollowEnd when enabled.
func (v *VirtualList) ScrollToEnd() {
	v.appliedScroll = v.ScrollPos()
	v.pinned = true
	v.requestLayout()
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
	if v.arranging {
		return
	}

	v.arranging = true
	defer func() { v.arranging = false }()

	v.changed, v.discard = false, false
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
		v.trim(0, 0, nil)

		return
	}

	v.mount(rd)

	y := r.Ymin - v.inset

	for slot := 0; !v.changed && slot < v.ChildCount(); slot++ {
		h := v.heights.rows[v.heights.origin+v.start+slot]
		rasm.Arrange(v.Child(slot), r.Xmin, y, width, h, rd)

		y += h
	}

	if v.changed || v.ScrollPos() != v.appliedScroll {
		v.Reflow()

		return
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

func (v *VirtualList) requestLayout() {
	v.changed = true
	v.Relayout()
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

func (v *VirtualList) modelIndex(slot int) int {
	index := v.start + slot
	for _, gap := range v.gaps {
		if gap > index {
			break
		}

		index++
	}

	return index
}

func (v *VirtualList) mount(rd *rasm.Renderer) {
	type incoming struct {
		index int
		row   *rasm.Base
	}

	entering := make([]incoming, 0, 8)
	refresh := v.pending

	v.pending = nil

	first, last, inset := v.fill(func(index int) float32 {
		offset, missing := slices.BinarySearch(v.gaps, index)
		row := rasm.BaseOf(v.Child(index - v.start - offset))

		if missing || row == nil || refresh[index] {
			row = v.buildRow(index)
			entering = append(entering, incoming{index, row})
		}

		return v.rowHeight(rd, index, row)
	})
	if !v.changed {
		v.first, v.inset = first, inset
	}

	if v.discard {
		v.trim(0, v.Count, refresh)
	} else {
		v.trim(first, last, refresh)
	}

	if v.pending == nil {
		clear(refresh)

		v.pending = refresh
	}

	if v.discard || v.ChildCount()+len(entering) != last-first {
		v.changed = true

		for _, next := range entering {
			next.row.Free()
		}

		return
	}

	v.start, v.gaps = first, v.gaps[:0]

	slices.SortFunc(entering, func(a, b incoming) int { return cmp.Compare(a.index, b.index) })

	for _, next := range entering {
		v.add(next.row, next.index-first)
	}
}

func (v *VirtualList) add(row *rasm.Base, slot int) {
	v.adding = row

	ok := row.ParentWidget() == nil && v.AddAt(row, slot)

	v.adding = nil

	if !ok {
		panic("virtuallist: Build must return a fresh detached widget")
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

func (v *VirtualList) fill(rowHeight func(int) float32) (first, last int, inset float32) {
	first, inset = v.first, v.inset
	if v.pinned || first >= v.Count {
		first, inset = v.Count, 0
	}

	last, bottom := first, -inset
	for inset < 0 && first > 0 && !v.discard {
		first--

		inset += rowHeight(first)
	}

	if inset < 0 {
		bottom, inset = bottom+inset, 0
	}

	height := v.LayoutRect.H()

	for last < v.Count && bottom < height && !v.discard {
		h := rowHeight(last)
		if last == first && inset >= h {
			inset = h - 1
			bottom = -inset
		}

		bottom += h
		last++
	}

	if bottom < height {
		bottom += inset
		for bottom < height && first > 0 && !v.discard {
			first--

			bottom += rowHeight(first)
		}

		inset = max(0, bottom-height)
	}

	return first, last, inset
}

func (v *VirtualList) rowHeight(rd *rasm.Renderer, index int, row *rasm.Base) float32 {
	if h := v.heights.rows[v.heights.origin+index]; h == 0 {
		if row.ParentWidget() == nil {
			// Supply the measurement width without consuming configure events before mount.
			row.LayoutRect = rasm.R(v.LayoutRect.Xmin, v.LayoutRect.Ymin, v.width, 0)
			row.W = row.LayoutRect.Snap().Dx()
		} else {
			rasm.Arrange(row, v.LayoutRect.Xmin, v.LayoutRect.Ymin, v.width, v.heights.estimate, rd)
		}

		row.ResetMeasurement()
	} else if row.ParentWidget() == nil {
		return h
	}

	_, height := rasm.Natural(row, rd)

	height = max(1, height)
	if !v.discard {
		v.heights.set(index, height)
	}

	return height
}

func (v *VirtualList) trim(first, last int, refresh map[int]bool) {
	for slot := v.ChildCount() - 1; slot >= 0; slot = min(slot, v.ChildCount()) - 1 {
		i := v.modelIndex(slot)
		if i >= first && i < last && !refresh[i] {
			continue
		}

		row := v.Child(slot).BaseWidget()
		if !row.Detaching() {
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
