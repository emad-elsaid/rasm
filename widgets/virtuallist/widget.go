// SPDX-License-Identifier: GPL-3.0-or-later

// Package virtuallist mounts only the visible rows of a variable-height vertical list.
package virtuallist

import (
	"cmp"
	"math"
	"slices"
	"sort"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/scroll"
)

// VirtualList owns its mounted widgets and caches measured heights by model index.
type VirtualList struct {
	rasm.Base
	scroll.Viewport

	Count     int                         // Model length; use SetCount or Prepend after Init.
	Build     func(index int) rasm.Widget // Return a fresh detached widget for each zero-based index.
	Estimate  int                         // Estimated row height in pixels; zero uses one layout unit.
	FollowEnd bool                        // Start at the bottom and follow growth until the user scrolls away.

	width         float32
	epoch         *rasm.LayoutEpoch
	scale         float32
	fontScale     float32
	heights       heights
	probeRect     rasm.Rect
	overflowCount int
	fits          map[int]rowFit
	pending       map[int]bool
	mounted       rasm.ChildList
	gaps          []int // Missing model indices until the next layout.
	start         int   // Start of the mounted model range.
	first         int   // Scroll anchor for the next layout.
	appliedScroll int   // Last input consumed by the row anchor.
	inset         float32
	following     bool
	seekEnd       bool
	arranging     bool
	changed       bool // A callback requested another layout.
	discard       bool // A callback invalidated staged rows.
}

type rowFit struct {
	full, narrow float32
	revision     uint64
}

type incoming struct {
	index int
	row   *rasm.Base
}

// Stable keys grow backward for prepends and forward for appends.
type heights struct {
	estimate    float32
	origin      int
	rows        map[int]float32
	front, back fenwick
}

// Each sparse tree covers only the measured deviations on one side of zero.
type fenwick struct {
	root   uint
	deltas map[uint]float64
}

// Init binds the viewport and its child list once without building any rows.
func (v *VirtualList) Init() {
	if v.Widget() != nil {
		return
	}

	v.Count = max(0, v.Count)
	v.following = v.FollowEnd
	rasm.InitBase(v, &v.Viewport, &v.mounted)
}

// Metadata identifies the interactive scrolling viewport.
func (*VirtualList) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "virtuallist", Flags: rasm.FlagInteractive}
}

// SetCount appends or removes rows at the end after the backing model changes.
func (v *VirtualList) SetCount(total int) {
	total = max(0, total)
	if total == v.Count {
		return
	}

	v.anchor(v.LayoutRect.H())

	shrink := total < v.Count

	v.Count = total

	if total == 0 {
		clear(v.pending)
		v.heights.reset(v.heights.estimate)

		v.first, v.inset = 0, 0
		v.following, v.seekEnd = v.FollowEnd, false
	} else if shrink {
		for key := range v.heights.rows {
			i := key - v.heights.origin
			if i >= total {
				v.heights.set(i, 0)
			}
		}
	}

	if shrink {
		clear(v.fits)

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

	v.anchor(v.LayoutRect.H())
	clear(v.pending)
	clear(v.fits)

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

	v.queueRefresh(index)
	v.requestLayout()
}

// Detach publishes a gap only after popup cleanup allows the row to leave.
func (v *VirtualList) Detach(row *rasm.Base) {
	if row == v.ChildBase(v.ChildCount()-1) {
		return
	}

	active := 0

	for slot := range v.ChildCount() {
		child := v.ChildBase(slot)
		if child == row {
			i := v.modelIndex(active)

			v.gaps = slices.Insert(v.gaps, i-v.start-active, i)

			return
		}

		if !child.Detaching() {
			active++
		}
	}
}

// ScrollToItem aligns index to the top where possible, ignoring invalid indices.
func (v *VirtualList) ScrollToItem(index int) {
	if index < 0 || index >= v.Count {
		return
	}

	v.first, v.inset = index, 0
	v.appliedScroll = v.ScrollPos()
	v.following, v.seekEnd = false, false
	v.requestLayout()
}

// ScrollToEnd shows the last row's bottom and resumes FollowEnd when enabled.
func (v *VirtualList) ScrollToEnd() {
	v.appliedScroll = v.ScrollPos()
	v.seekEnd = true
	v.requestLayout()
}

// Layout returns the viewport's preferred size without building rows.
func (v *VirtualList) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	unit := rd.LayoutUnit()

	width, height = 12*unit, 8*unit

	if rd.Ctx != nil && rd.Ctx.Root() == &v.Base {
		height = 0
	}

	return width, height
}

// Destroy tells an in-progress mount to free its staged rows instead of inserting them.
func (v *VirtualList) Destroy() {
	v.discard = true
}

// Placed mounts only the rows needed for the final viewport.
func (v *VirtualList) Placed(rd *rasm.Renderer) {
	if v.arranging {
		return
	}

	v.arranging = true
	defer func() { v.arranging = false }()

	w, h := v.LayoutRect.W(), v.LayoutRect.H()

	v.changed, v.discard = false, false
	v.anchor(h)

	estimate := float32(v.Estimate)
	if estimate <= 0 {
		estimate = max(1, rd.LayoutUnit())
	}

	if h <= 0 || w <= 0 {
		clear(v.pending)
		v.trim(0, 0, nil)

		return
	}

	staged := make(map[int]*rasm.Base)
	width := v.rowWidth(rd, h, staged)

	if v.changed {
		v.overflowCount = 0
	} else {
		v.probeRect = v.LayoutRect
		v.resetHeights(rd, width, estimate)
		v.mount(rd, h, staged)
	}

	for _, row := range staged {
		row.Free()
	}

	v.placeRows(rd)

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
	v.seekEnd = false
	v.following = v.FollowEnd && v.appliedScroll >= int(math.Round(total-float64(h)))
}

func (v *VirtualList) resetHeights(rd *rasm.Renderer, width, estimate float32) {
	rescaled := v.scale != rd.ViewScale || v.fontScale != rd.TextScale
	if width != v.width || rescaled || v.epoch != rd.LayoutEpoch() || estimate != v.heights.estimate {
		v.width, v.scale, v.fontScale, v.epoch = width, rd.ViewScale, rd.TextScale, rd.LayoutEpoch()
		v.heights.reset(estimate)
	}
}

func (v *VirtualList) rowWidth(rd *rasm.Renderer, height float32, staged map[int]*rasm.Base) float32 {
	full := v.LayoutRect.W()
	narrow := max(1, full-scroll.BarWidth(rd))
	sameRenderer := v.scale == rd.ViewScale && v.fontScale == rd.TextScale && v.epoch == rd.LayoutEpoch()

	if !v.Ctx().Reflowing() {
		v.overflowCount = 0
	}

	if v.probeRect.W() != full || !sameRenderer {
		clear(v.fits)
	}

	// Each row occupies at least one pixel, so this guarantees overflow.
	if scalar.IRound(v.LayoutRect.Ymin+float32(v.Count)) > v.Y+v.H {
		v.fits = nil
		v.overflowCount = 0

		return narrow
	}

	sameViewport := v.probeRect == v.LayoutRect && v.Count > 0 && v.overflowCount == v.Count
	settled := len(v.pending) == 0

	if v.Ctx().Reflowing() && sameViewport && sameRenderer && settled {
		if v.width == narrow && !v.probe(rd, height, narrow, staged, false) {
			return full
		}

		return v.width
	}

	if !v.probe(rd, height, full, staged, true) {
		v.overflowCount = 0

		return full
	}

	if v.Ctx().Reflowing() {
		v.overflowCount = v.Count
	}

	if v.probe(rd, height, narrow, staged, false) {
		return narrow
	}

	return full
}

func (v *VirtualList) probe(rd *rasm.Renderer, height, width float32, staged map[int]*rasm.Base, full bool) bool {
	var total float32

	first, last, _ := v.fill(height, func(index int) float32 {
		h := v.probeHeight(rd, index, width, staged, full)

		total += h

		return h
	})

	return first > 0 || last < v.Count || scalar.IRound(v.LayoutRect.Ymin+total) > v.Y+v.H
}

func (v *VirtualList) probeHeight(r *rasm.Renderer, i int, width float32, rows map[int]*rasm.Base, full bool) float32 {
	offset, missing := slices.BinarySearch(v.gaps, i)
	row := v.ChildBase(i - v.start - offset)

	if missing || v.pending[i] {
		row = nil
	}

	fit := v.fits[i]
	mounted := row != nil && row.Parent() == &v.Base

	if mounted && fit.revision != row.PaintRevision() {
		fit = rowFit{}
	}

	h := fit.narrow
	if full {
		h = fit.full
	}

	if h > 0 && (!v.Ctx().Reflowing() || !mounted) {
		return h
	}

	if row == nil {
		row = rows[i]
		if row == nil {
			row = v.buildRow(i)
			rows[i] = row
		}
	}

	if row.Parent() != nil && !mounted {
		return cmp.Or(v.heights.rows[v.heights.origin+i], v.heights.estimate, 1)
	}

	c := rasm.Constraints{MinWidth: width, MaxWidth: width, MinHeight: 1, MaxHeight: rasm.Unbounded}

	_, h = rasm.Layout(row, r, c)
	h = max(1, h)

	if v.changed || v.discard {
		return h
	}

	if full {
		fit.full = h
	} else {
		fit.narrow = h
	}

	fit.revision = row.PaintRevision()

	if v.fits == nil {
		v.fits = make(map[int]rowFit)
	}

	v.fits[i] = fit

	return h
}

func (v *VirtualList) queueRefresh(index int) {
	delete(v.fits, index)

	if v.pending == nil {
		v.pending = make(map[int]bool)
	}

	v.pending[index] = true
}

func (v *VirtualList) requestLayout() {
	v.changed = true
	v.Relayout()
}

func (v *VirtualList) anchor(height float32) {
	// Interpret input against the same heights that set the scrollbar range.
	v.applyScroll(height)

	if v.inset < -height {
		v.seek(int(math.Round(v.heights.top(v.first) + float64(v.inset))))
	}

	for i := range v.pending {
		v.heights.set(i, 0)
	}
}

func (v *VirtualList) applyScroll(height float32) {
	pos := v.ScrollPos()
	if pos == v.appliedScroll {
		return
	}

	delta := pos - v.appliedScroll

	v.appliedScroll = pos
	v.following = false
	v.seekEnd = pos > 0 && pos >= int(math.Round(v.heights.top(v.Count)-float64(height)))

	if pos > 0 && delta < 0 && float32(delta) >= -height {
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

func (v *VirtualList) mount(rd *rasm.Renderer, height float32, staged map[int]*rasm.Base) {
	entering := make([]incoming, 0, 8)
	refresh := v.pending

	v.pending = nil

	first, last, inset := v.fill(height, func(index int) float32 {
		offset, missing := slices.BinarySearch(v.gaps, index)
		row := v.ChildBase(index - v.start - offset)

		if missing || row == nil || refresh[index] {
			row = staged[index]
			delete(staged, index)

			if row == nil {
				row = v.buildRow(index)
			}

			fit := v.fits[index]
			h := fit.narrow

			if v.width == v.LayoutRect.W() {
				h = fit.full
			}

			if h > 0 {
				v.heights.set(index, h)
			}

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
	} else {
		entering = v.insert(first, entering)
	}

	for _, next := range entering {
		next.row.Free()
	}
}

// A mount can interrupt a motion and invalidate the remaining rows.
func (v *VirtualList) insert(first int, entering []incoming) []incoming {
	v.start = first

	slices.SortFunc(entering, func(a, b incoming) int { return cmp.Compare(a.index, b.index) })

	// Only holes before retained rows affect their model indices.
	gaps := v.gaps[:0]
	for i, next := range entering {
		if next.index-first == v.ChildCount()+i {
			break
		}

		gaps = append(gaps, next.index)
	}

	for i, next := range entering {
		v.gaps = gaps[min(i+1, len(gaps)):]
		if next.row.Parent() != nil || !v.mounted.AddAt(next.row, next.index-first) {
			panic("virtuallist: Build must return a fresh detached widget")
		}

		if v.discard {
			return entering[i+1:]
		}
	}

	v.gaps = gaps[:0]

	return nil
}

func (v *VirtualList) buildRow(index int) *rasm.Base {
	if v.Build == nil {
		panic("virtuallist: non-empty list requires Build")
	}

	row := rasm.InitWidget(v.Build(index))
	if row == nil || row.Parent() != nil || row.Ctx() != nil || v.IsWithin(row) {
		panic("virtuallist: Build must return a fresh detached widget")
	}

	return row
}

func (v *VirtualList) fill(height float32, rowHeight func(int) float32) (first, last int, inset float32) {
	first, inset = v.first, v.inset
	if v.seekEnd || (v.FollowEnd && v.following) || first >= v.Count {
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
	h := v.heights.rows[v.heights.origin+index]
	if parent := row.Parent(); parent != &v.Base && parent != nil {
		return cmp.Or(h, v.heights.estimate)
	}

	c := rasm.Constraints{MinWidth: v.width, MaxWidth: v.width, MinHeight: 1, MaxHeight: rasm.Unbounded}
	if row.Parent() == nil && h > 0 {
		c = rasm.Tight(v.width, h)
	}

	_, height := rasm.Layout(row, rd, c)
	if !v.discard {
		v.heights.set(index, height)
	}

	return height
}

func (v *VirtualList) placeRows(rd *rasm.Renderer) {
	y := -v.inset

	for slot := 0; !v.changed && slot < v.ChildCount(); slot++ {
		h := cmp.Or(v.heights.rows[v.heights.origin+v.start+slot], v.heights.estimate)
		if row := v.ChildBase(slot); row.Parent() == &v.Base {
			rd.Position(row, 0, y)
		}

		y += h
	}
}

func (v *VirtualList) trim(first, last int, refresh map[int]bool) {
	if !v.arranging {
		v.arranging = true
		defer func() { v.arranging = false }()
	}

	// Focus cleanup sees departing rows still linked; motion cleanup sees the gaps.
	leaving := 0

	if v.discard {
		for _, row := range v.ChildBases() {
			if row.Detaching() {
				leaving++
			}
		}
	}

	for slot := v.ChildCount() - 1; slot >= 0; slot = min(slot, v.ChildCount()) - 1 {
		row := v.ChildBase(slot)
		if row.Detaching() {
			leaving--

			continue
		}

		i := v.modelIndex(slot - leaving)
		if i >= first && i < last && !refresh[i] {
			continue
		}

		if v.mounted.Remove(row) {
			row.Free()
		} else if row.Parent() != &v.Base {
			// A closing popup still owns this slot, even if the model refills.
			v.queueRefresh(i)
		}
	}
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
