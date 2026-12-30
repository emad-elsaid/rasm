// SPDX-License-Identifier: GPL-3.0-or-later

// Package flex arranges children along a flexible main axis with optional wrapping.
package flex

import (
	"cmp"
	"math"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
)

// Flex owns layout rules for its direct children, independent of tree order.
type Flex struct {
	rasm.Base
	Layouter

	Content []rasm.Widget
	growing map[*rasm.Base]bool
}

// Layouter sizes and positions a widget's children or an explicit group using Flex.
type Layouter struct {
	Gutters

	Items                             []Item
	DefaultItem                       Item
	Resolve                           ResolveItem
	Direction                         Direction
	Wrap                              Wrapping
	Justify, AlignItems, AlignContent Alignment
	Insets                            Insets

	boundItems   []Item
	index        map[*rasm.Base]int
	revision     uint64
	mask         int
	placed       bool
	lastMain     float32
	probeHeight  float32
	boxItem      Item
	boxDirection Direction
	boxAlign     Alignment
	ruleRevision uint64
	boxes        []box
	lines        []line
}

type axisOwner interface {
	rasm.Widget
	flexAxis() (bool, bool)
}

type growthKey [2]*rasm.Base

type edges struct{ before, after float32 }

type axes struct {
	main, cross                            edges
	start, top, size, height, gap, lineGap float32
	minSize                                float32
	reverse, relative, tightRow            bool
}

type limits struct{ low, high float32 }

type box struct {
	child                             *rasm.Base
	margin, inset                     edges
	main, cross                       limits
	basis, size, height, grow, shrink float32
	autoStart, collapsed, portion     bool
	resolved                          bool
	rule                              int
	revision                          uint64
	order                             int
	align                             Alignment
	factorValue, violation            float32
	intrinsicExtra                    float32
	naturalW, naturalH                float32
}

type line struct {
	start, end, count, auto int
	size, height, free      float32
	grow, shrink            bool
}

// Gutters controls child gaps and container insets.
type Gutters struct {
	rasm.Container

	Align                  bool
	DefaultGapUnits        float32 // Container fallback when neither pixel nor unit spacing is set.
	owner                  *rasm.Base
	Spacing, Padding       int
	GapUnits, paddingUnits float32
}

// Direction selects the main axis and its starting edge.
type Direction int

// Wrapping controls line breaks and the cross-axis starting edge.
type Wrapping int

// Alignment positions items or distributes spare space between them.
type Alignment int

// Insets describes physical edge distances in pixels.
type Insets struct{ Top, Right, Bottom, Left float32 }

// ResolveItem adjusts a child’s rules for the current renderer and visible neighbors.
// The resolver must not mutate the tree or the supplied basis.
type ResolveItem func(rd *rasm.Renderer, prev, child, next *rasm.Base, item Item) Item

// Item describes a direct child. Zero grow and shrink keep its preferred size.
type Item struct {
	Widget                                   rasm.Widget // Declare a child alongside its rules in Layouter.Items.
	Grow, Shrink                             float32
	Basis                                    float32 // Zero uses the natural size; ZeroBasis starts at zero pixels.
	MinWidth, MaxWidth, MinHeight, MaxHeight float32 // Zero maximum means unlimited.
	Margin                                   Insets
	AlignSelf                                Alignment
	Collapsed                                bool // Remove the item from sizing and leave an empty rectangle at its position.
	AutoStart                                bool // Absorb spare space before this item.
	Order                                    int
}

// NoGap places adjacent children together without joining their corners.
const NoGap = -1

// ZeroBasis starts a child at zero pixels instead of its natural size.
const ZeroBasis = -1

// Rows use the horizontal axis and columns use the vertical axis.
const (
	Row Direction = iota
	Column
	RowReverse
	ColumnReverse
)

// WrapReverse starts lines at the opposite cross edge.
const (
	NoWrap Wrapping = iota
	Wrap
	WrapReverse
)

// Auto inherits the container alignment, which defaults to stretch for children.
const (
	Auto Alignment = iota
	Start
	End
	Center
	Stretch
	SpaceBetween
	SpaceAround
	SpaceEvenly
)

// Init binds the flex at its final address.
func (f *Flex) Init() {
	f.InitFor(f)
}

// InitFor binds the outer widget and its components before configuring its children.
func (f *Flex) InitFor(owner rasm.Widget, parts ...rasm.Component) {
	if f.Widget() != nil {
		return
	}

	f.Bind(owner, f.Content, parts...)

	f.Content = nil
}

// Bind attaches a layout to its owner and associates rules with the initial children.
func (f *Layouter) Bind(owner rasm.Widget, children []rasm.Widget, parts ...rasm.Component) {
	paired := len(f.Items) > 0 && f.Items[0].Widget != nil
	for _, item := range f.Items {
		if (item.Widget != nil) != paired || paired && len(children) > 0 {
			panic("flex: specify children in Items or Content, not both")
		}
	}

	f.boundItems = make([]Item, 0, len(f.Items))

	f.Gutters.Bind(owner, children, parts...)

	for i, item := range f.Items {
		if paired && (!f.Add(item.Widget) || f.owner.ChildBase(i) != rasm.BaseOf(item.Widget)) {
			panic("flex: each item must supply a distinct child")
		}

		if c := f.owner.ChildBase(i); c != nil {
			f.storeItem(c, item)
		}
	}

	f.Items = nil
}

// Measure sizes a group with an unbound Layouter at the proposed width, or its intrinsic width for zero.
func Measure(rd *rasm.Renderer, available float32, f Layouter, children ...*rasm.Base) (width, height float32) {
	return f.preferredSize(rd, available, children)
}

// Arrange uses an unbound Layouter to place children; the caller owns visibility and reflow.
func Arrange(rd *rasm.Renderer, bounds rasm.Rect, f Layouter, children ...*rasm.Base) {
	f.mask = rasm.CnrAll

	a := f.axes(rd, bounds)
	_, cross := f.sizeLines(rd, a, children)
	f.placeLines(rd, a, cross)
}

// Portion divides available space from a zero basis in proportion to grow.
func Portion(grow float32) Item {
	return Item{Grow: grow, Basis: ZeroBasis}
}

// Axis reports whether the main axis runs horizontally and whether it is reversed.
func Axis(w rasm.Widget) (horizontal, reverse bool) {
	owner := rasm.As[axisOwner](w)

	if owner == nil {
		return false, false
	}

	return owner.flexAxis()
}

// ChildState suppresses the inner emboss of vertically joined controls.
func (f *Flex) ChildState(c *rasm.Base) int {
	if f.Align && f.vertical() && c.Corners&(rasm.CnrBL|rasm.CnrBR) == 0 {
		return rasm.STAlignDown
	}

	return 0
}

// AnimateGrow binds a numeric preset to a direct child's growth until detach.
func (f *Flex) AnimateGrow(w rasm.Widget, preset anim.Animation[float32]) {
	c := rasm.BaseOf(w)
	if c == nil || c.Parent() != &f.Base || c.Detaching() {
		return
	}

	if f.growing == nil {
		f.growing = make(map[*rasm.Base]bool)
	}

	f.growing[c] = true

	set := func(grow float32) {
		if c.Parent() != &f.Base {
			return
		}

		item := f.rules(c)

		item.Grow = grow
		f.storeItem(c, item)
	}
	get := func() float32 { return f.rules(c).Grow }
	preset.Bind(get, set).Key(growthKey{&f.Base, c}).Play(c.AnimationPlayer()).Release()
}

// Detach cancels growth before the child changes clocks.
func (f *Flex) Detach(child *rasm.Base) {
	if !f.growing[child] {
		return
	}

	delete(f.growing, child)
	child.AnimationPlayer().CancelKey(growthKey{&f.Base, child})
}

// Destroy releases references when the tree is freed without detach callbacks.
func (f *Flex) Destroy() {
	for c := range f.growing {
		if c.Retained {
			f.Detach(c)
		}
	}

	f.growing = nil
	f.Resolve = nil
	f.boundItems = nil
	f.index = nil
	f.boxes = nil
	f.lines = nil
}

// Metadata identifies the container.
func (*Flex) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "flex"}
}

// Layout defers origin-dependent rules until the window bounds are known.
func (f *Flex) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	return f.layoutLines(rd, c, f.Resolve == nil)
}

// Placed runs custom rules that read the final window coordinates.
func (f *Flex) Placed(rd *rasm.Renderer) {
	if f.Resolve != nil {
		f.Arrange(rd)
	}
}

// Layout resolves flexible lines and positions children relative to this container.
func (f *Layouter) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	return f.layoutLines(rd, c, true)
}

func rowSize(rd *rasm.Renderer, boxes []box, tight bool) (extra, height float32) {
	for i := range boxes {
		b := &boxes[i]
		if b.collapsed || tight && b.align == Stretch {
			continue
		}

		w, h := rasm.NaturalAtWidth(b.child, rd, b.size)
		if b.portion {
			extra += b.main.clamp(w) - b.main.clamp(0)
		}

		b.height = b.cross.clamp(h)
		height = max(height, b.height+b.inset.total())
	}

	return extra, height
}

// SetItem stores a child's layout rules on its owner, even while a popup borrows it.
func (f *Layouter) SetItem(w rasm.Widget, item Item) {
	c := rasm.BaseOf(w)
	if !f.owns(c) {
		return
	}

	f.storeItem(c, item)
}

// Item returns a copy of the child's layout rules.
func (f *Layouter) Item(w rasm.Widget) Item {
	c := rasm.BaseOf(w)
	if !f.owns(c) {
		return Item{}
	}

	return f.rules(c)
}

// Detached releases layout state when a child leaves the container.
func (f *Layouter) Detached(child *rasm.Base) {
	if i := f.itemIndex(child); i >= 0 {
		last := len(f.boundItems) - 1
		f.swapItems(i, last)
		delete(f.index, child)

		f.boundItems[last] = Item{}
		f.boundItems = f.boundItems[:last]
		f.revision = 0
	}

	f.owner.Stale()
}

// Measure reports the preferred size at the proposed width, or the last placement for zero.
func (f *Layouter) Measure(rd *rasm.Renderer, available float32) (width, height float32) {
	defer f.reset()

	return f.preferredSize(rd, available, nil)
}

// Arrange places children within the assigned rectangle.
func (f *Layouter) Arrange(rd *rasm.Renderer) {
	f.ArrangeIn(rd, f.owner.LayoutRect)
}

// ArrangeIn reserves space for decorations such as a reorder grip outside the content rectangle.
func (f *Layouter) ArrangeIn(rd *rasm.Renderer, r rasm.Rect) {
	defer f.reset()

	a := f.axes(rd, r)

	f.mask = f.owner.Corners

	_, cross := f.sizeLines(rd, a, nil)
	if f.Wrap != NoWrap && (!f.placed || f.lastMain != a.size) {
		f.placed = true
		f.lastMain = a.size

		if f.vertical() || !f.owner.MeasuredForPlacement() {
			f.owner.Reflow()
		}
	}

	f.placeLines(rd, a, cross)

	if w, ok := f.owner.Widget().(*Flex); ok && f.canTranslate(a) {
		rasm.AllowScrollTranslation(w)
	}
}

func (f *Layouter) sizeLines(rd *rasm.Renderer, a axes, kids []*rasm.Base) (main, cross float32) {
	f.collect(rd, kids, &a)

	main, cross = f.breakLines(a, true)
	if !f.vertical() {
		main, cross = 0, 0
	} else if a.relative {
		a.size = max(a.minSize, min(main, a.size))
	}

	for i := range f.lines {
		l := &f.lines[i]
		boxes := f.boxes[l.start:l.end]

		if a.reverse {
			slices.Reverse(boxes)
		}

		l.free = l.resolve(boxes, a.size)

		if f.vertical() {
			continue
		}

		extra, height := rowSize(rd, boxes, a.tightRow)

		l.height = height
		main = max(main, l.size+extra)

		if i > 0 {
			cross += a.lineGap
		}

		cross += l.height
	}

	return main, cross
}

func (f *Layouter) preferredSize(rd *rasm.Renderer, width float32, kids []*rasm.Base) (w, h float32) {
	if width > 0 && width < rasm.Unbounded {
		a := f.axes(rd, rasm.R(0, 0, width, rasm.Unbounded))
		main, cross := f.sizeLines(rd, a, kids)

		return f.xy(main+a.main.total(), cross+a.cross.total())
	}

	var bounds rasm.Rect

	if f.owner != nil {
		bounds = f.owner.LayoutRect
		if f.vertical() && f.Wrap != NoWrap {
			f.probeHeight = rasm.Unbounded
		}
	}

	a := f.axes(rd, bounds)
	f.collect(rd, kids, nil)

	main, cross := f.breakLines(a, f.placed)

	return f.xy(main+a.main.total(), cross+a.cross.total())
}

func (f *Layouter) layoutLines(rd *rasm.Renderer, c rasm.Constraints, relative bool) (width, height float32) {
	relative = relative && c.MinWidth == c.MaxWidth
	if c.MaxWidth == rasm.Unbounded && c.MaxHeight == rasm.Unbounded {
		return f.Measure(rd, 0)
	}

	defer f.reset()

	w, h := c.MaxWidth, c.MaxHeight
	if w == rasm.Unbounded {
		w, _ = f.Measure(rd, 0)
		w = max(w, c.MinWidth)
	}

	a := f.axes(rd, rasm.R(0, 0, w, h))

	a.relative = relative
	a.minSize = max(0, c.MinHeight-a.main.total())
	a.tightRow = relative && f.Wrap == NoWrap && c.MinHeight == c.MaxHeight

	wrapColumn := f.vertical() && f.Wrap != NoWrap
	main, cross := f.sizeLines(rd, a, nil)

	if !relative && wrapColumn {
		f.probeHeight = max(f.probeHeight, main)
		if f.placed && main > f.lastMain {
			// A bounded column can request more width without limiting the new stack height.
			a.size = f.lastMain
			f.lines = f.lines[:0]
			_, cross = f.breakLines(a, true)
		}
	}

	width, height = f.xy(main+a.main.total(), cross+a.cross.total())

	if !a.relative {
		return width, height
	}

	w, h = c.Clamp(w, height)

	final := f.axes(rd, rasm.R(0, 0, w, h))

	bounded := wrapColumn && c.MaxHeight != rasm.Unbounded
	if wrapColumn {
		f.checkWrapHeight(final.size, bounded)
	}

	final.relative = true
	f.mask = f.owner.Corners
	f.placed, f.lastMain = !f.vertical() || bounded, final.size
	f.placeLines(rd, final, cross)

	if w, ok := f.owner.Widget().(*Flex); ok && f.canTranslate(final) {
		rasm.AllowScrollTranslation(w)
	}

	return w, h
}

func (f *Layouter) checkWrapHeight(height float32, bounded bool) {
	if f.placed == bounded && f.lastMain == height {
		return
	}

	// Only a probe that could wrap under the old or new limit needs a retry.
	if f.placed && f.probeHeight > f.lastMain || bounded && f.probeHeight > height {
		f.probeHeight = 0
		f.owner.Reflow()
	}
}

func (f *Layouter) owns(c *rasm.Base) bool {
	return c != nil && f.owner != nil && (c.Parent() == f.owner || f.owner.ChildIndex(c) >= 0)
}

func (f *Layouter) storeItem(c *rasm.Base, item Item) {
	f.ruleRevision++

	item.Widget = c

	if i := f.itemIndex(c); i >= 0 {
		f.boundItems[i] = item
	} else {
		if f.index != nil {
			f.index[c] = len(f.boundItems)
		}

		f.boundItems = append(f.boundItems, item)
		f.revision = 0
	}

	f.owner.Relayout()
}

// Restrict vertical additions to exact pixel steps; centering may add a half pixel.
func (f *Layouter) canTranslate(a axes) bool {
	if f.Resolve != nil || f.Wrap != NoWrap || a.reverse {
		return false
	}

	if f.vertical() {
		if f.Justify != Auto && f.Justify != Start || !pixelStep(a.main.before) || !pixelStep(a.gap) {
			return false
		}

		for _, b := range f.boxes {
			if b.autoStart || !pixelStep(b.size) || !pixelStep(b.margin.before) || !pixelStep(b.margin.after) {
				return false
			}
		}

		return true
	}

	if !pixelStep(a.cross.before) || !pixelStep(a.height) {
		return false
	}

	for _, b := range f.boxes {
		if !pixelStep(b.inset.before) || !pixelStep(b.inset.after) {
			return false
		}

		if b.align == Stretch {
			b.height = b.cross.clamp(a.height - b.inset.total())
		}

		if !pixelStep(b.height) {
			return false
		}
	}

	return true
}

func pixelStep(v float32) bool {
	return v >= 0 && v <= 1<<21 && v == float32(int(v))
}

func (f *Flex) flexAxis() (horizontal, reverse bool) {
	return !f.vertical(), f.reversed()
}

func (f *Layouter) itemIndex(c *rasm.Base) int {
	// Small rows can scan their rules without allocating an edit index.
	if f.index == nil && len(f.boundItems) > 8 {
		f.index = make(map[*rasm.Base]int, len(f.boundItems))
		for i := range f.boundItems {
			f.index[rasm.BaseOf(f.boundItems[i].Widget)] = i
		}
	}

	if f.index != nil {
		if i, ok := f.index[c]; ok {
			return i
		}

		return -1
	}

	for i := range f.boundItems {
		if f.boundItems[i].Widget == c {
			return i
		}
	}

	return -1
}

func (f *Layouter) swapItems(i, j int) {
	f.ruleRevision++

	f.boundItems[i], f.boundItems[j] = f.boundItems[j], f.boundItems[i]

	if f.index != nil {
		f.index[rasm.BaseOf(f.boundItems[i].Widget)] = i
		f.index[rasm.BaseOf(f.boundItems[j].Widget)] = j
	}
}

func (f *Layouter) rules(c *rasm.Base) Item {
	if i := f.itemIndex(c); i >= 0 {
		item := f.boundItems[i]

		item.Widget = nil

		return item
	}

	return f.DefaultItem
}

// Keep only explicit rules, in logical child order including hidden and borrowed slots.
func (f *Layouter) orderedItems() []Item {
	revision := f.ChildRevision()
	if len(f.boundItems) < 2 || revision != 0 && revision == f.revision {
		return f.boundItems
	}

	f.revision = revision

	next := 0

	for i := range f.owner.ChildCount() {
		child := f.owner.ChildBase(i)
		if f.boundItems[next].Widget != child {
			j := f.itemIndex(child)
			if j < 0 {
				continue
			}

			f.swapItems(next, j)
		}

		next++
		if next == len(f.boundItems) {
			break
		}
	}

	return f.boundItems
}

func (f *Layouter) reset() {
	for i := range f.boxes {
		f.boxes[i].child = nil
	}

	f.boxes = f.boxes[:0]
	f.lines = f.lines[:0]
}

func (f *Layouter) reversed() bool {
	return f.Direction == RowReverse || f.Direction == ColumnReverse
}

func (f *Layouter) vertical() bool {
	return f.Direction == Column || f.Direction == ColumnReverse
}

func (f *Layouter) xy(x, y float32) (main, cross float32) {
	if f.vertical() {
		return y, x
	}

	return x, y
}

func (e edges) total() float32 {
	return e.before + e.after
}

func (f *Layouter) edges(p Insets) (main, cross edges) {
	x, y := edges{p.Left, p.Right}, edges{p.Top, p.Bottom}
	if f.vertical() {
		return y, x
	}

	return x, y
}

func (f *Layouter) axes(rd *rasm.Renderer, r rasm.Rect) axes {
	p := f.Inset(rd)
	main, cross := f.edges(f.Insets)

	main.before += p
	main.after += p
	cross.before += p
	cross.after += p

	x, y := f.xy(r.Xmin, r.Ymin)
	w, h := f.xy(r.W(), r.H())
	gap, lineGap := f.xy(rd.SpaceX(), rd.SpaceY())

	return axes{
		main:   main,
		cross:  cross,
		start:  x + main.before,
		top:    y + cross.before,
		size:   max(0, w-main.total()),
		height: max(0, h-cross.total()),
		gap:    f.Gap(rd, gap), lineGap: f.Gap(rd, lineGap),
		reverse: f.reversed(),
	}
}

func (l limits) clamp(v float32) float32 {
	if l.high > 0 {
		v = min(v, l.high)
	}

	return max(0, l.low, v)
}

func (f *Layouter) active(c *rasm.Base) bool {
	if f.owner == nil {
		return c != nil
	}

	return c != nil && c.Parent() == f.owner && c.Visible()
}

func (f *Layouter) nextVisible(start, count int, child func(int) *rasm.Base) *rasm.Base {
	for i := start; i < count; i++ {
		if c := child(i); f.active(c) {
			return c
		}
	}

	return nil
}

func (f *Layouter) reserveBoxes(count int) {
	if f.boxItem != f.DefaultItem || f.boxDirection != f.Direction || f.boxAlign != f.AlignItems {
		f.boxes = nil
		f.boxItem, f.boxDirection, f.boxAlign = f.DefaultItem, f.Direction, f.AlignItems
	}

	f.boxes = slices.Grow(f.boxes, count)
}

func (f *Layouter) collect(rd *rasm.Renderer, kids []*rasm.Base, a *axes) {
	ordered := false

	items := f.Items
	count := len(kids)
	child := func(i int) *rasm.Base { return kids[i] }

	if f.owner != nil {
		items = f.orderedItems()
		count = f.owner.ChildCount()
		child = f.owner.ChildBase
	}

	f.reserveBoxes(count)

	var prev *rasm.Base

	for i := range count {
		c := child(i)
		item := &f.DefaultItem
		rule := 1

		if len(items) != 0 && (f.owner == nil || items[0].Widget == c) {
			rule = len(items) + 1
			item = &items[0]
			items = items[1:]
		}

		if !f.active(c) {
			continue
		}

		if f.Resolve != nil {
			rules := *item

			rules.Widget = nil
			rules = f.Resolve(rd, prev, c, f.nextVisible(i+1, count, child), rules)
			item = &rules
		}

		n := len(f.boxes)

		f.boxes = f.boxes[:n+1]

		b := &f.boxes[n]
		f.prepareBox(b, rd, c, item, rule, a)

		prev = c
		ordered = ordered || b.order != 0
	}

	if ordered {
		slices.SortStableFunc(f.boxes, func(x, y box) int { return cmp.Compare(x.order, y.order) })
	}
}

func (f *Layouter) childSize(
	rd *rasm.Renderer,
	c *rasm.Base,
	item *Item,
	a *axes,
) (width, height float32, resolved bool) {
	if a == nil {
		proposal := c.LayoutRect.W()
		if !f.vertical() && item.Basis > 0 {
			proposal = limits{item.MinWidth, item.MaxWidth}.clamp(item.Basis)
		}

		width, height = rasm.NaturalAtWidth(c, rd, proposal)

		return width, height, false
	}

	if !f.vertical() {
		if item.Basis != 0 {
			return 0, 0, false
		}

		return rasm.NaturalW(c, rd), 0, false
	}

	bounds := limits{item.MinWidth, item.MaxWidth}
	available := max(0, a.height-item.Margin.Left-item.Margin.Right)
	stretch := cmp.Or(item.AlignSelf, f.AlignItems, Stretch) == Stretch

	if !stretch || f.Wrap != NoWrap && a.size != rasm.Unbounded {
		width = rasm.NaturalW(c, rd)
		if f.Wrap != NoWrap {
			width = min(width, available)
		}

		_, height = rasm.NaturalAtWidth(c, rd, bounds.clamp(width))

		return width, height, false
	}

	width = bounds.clamp(available)

	if a.relative && f.Wrap == NoWrap && item.Basis > 0 {
		return width, item.Basis, false
	}

	if a.relative && f.Wrap == NoWrap && !f.Align && fixedHeight(item) {
		setCorners(c, f.owner.Corners)

		_, height = rasm.Layout(c, rd, rasm.Constraints{MinWidth: width, MaxWidth: width, MaxHeight: rasm.Unbounded})

		return width, height, true
	}

	width, height = rasm.NaturalAtWidth(c, rd, width)
	if f.Wrap != NoWrap {
		width = min(width, available)
	}

	return width, height, false
}

func setCorners(c *rasm.Base, corners int) {
	if c.Corners != corners {
		c.Corners = corners
		c.ResetMeasurement()
	}
}

func fixedHeight(item *Item) bool {
	flexible := item.Basis != 0 || item.Grow != 0 || item.Shrink != 0

	return !flexible && item.MinHeight == 0 && item.MaxHeight == 0
}

func (f *Layouter) prepareBox(b *box, rd *rasm.Renderer, c *rasm.Base, item *Item, rule int, a *axes) {
	if item.Collapsed {
		*b = box{child: c, collapsed: true, order: item.Order}

		return
	}

	w, h, resolved := f.childSize(rd, c, item, a)

	current := rule == 1 || b.revision == f.ruleRevision
	if f.owner == nil || f.Resolve != nil {
		rule = 0
	} else if current && b.rule == rule && b.naturalW == w && b.naturalH == h {
		b.child = c
		b.resolved = resolved
		b.size = b.main.clamp(b.basis)

		return
	}

	*b = box{
		child:     c,
		resolved:  resolved,
		rule:      rule,
		revision:  f.ruleRevision,
		naturalW:  w,
		naturalH:  h,
		autoStart: item.AutoStart,
		grow:      item.Grow,
		shrink:    item.Shrink,
		order:     item.Order,
		align:     cmp.Or(item.AlignSelf, f.AlignItems, Stretch),
	}

	b.margin, b.inset = f.edges(item.Margin)
	b.main.low, b.cross.low = f.xy(item.MinWidth, item.MinHeight)
	b.main.high, b.cross.high = f.xy(item.MaxWidth, item.MaxHeight)
	b.basis, b.height = f.xy(w, h)

	if item.Basis != 0 {
		// A proportional child breaks lines at its zero basis, but contributes
		// its intrinsic size to the preferred width of the resulting line.
		if item.Grow > 0 && item.Basis == ZeroBasis {
			b.portion = true
			b.intrinsicExtra = b.main.clamp(b.basis) - b.main.clamp(0)
		}

		b.basis = max(0, item.Basis)
	}

	b.size = b.main.clamp(b.basis)
	b.height = b.cross.clamp(b.height)
}

func (l line) resolve(boxes []box, size float32) float32 {
	free := size - l.size
	if free > 0 && l.grow || free < 0 && l.shrink {
		return resolve(boxes, free)
	}

	return free
}

func (f *Layouter) breakLines(a axes, constrained bool) (mainSize, crossSize float32) {
	var main, cross, extra float32

	l := line{}

	for i := range f.boxes {
		b := &f.boxes[i]
		if b.collapsed {
			l.end = i + 1

			continue
		}

		width := b.size + b.margin.total()
		if l.count > 0 && constrained && f.Wrap != NoWrap && l.size+a.gap+width > a.size {
			f.lines = append(f.lines, l)

			cross += l.height + a.lineGap

			l = line{start: i}
			extra = 0
		}

		if l.count > 0 {
			l.size += a.gap
		}

		l.count++

		l.grow = l.grow || b.grow > 0
		l.shrink = l.shrink || b.shrink > 0

		if b.autoStart {
			l.auto++
		}

		l.size += width

		l.height = max(l.height, b.height+b.inset.total())
		l.end = i + 1

		extra += b.intrinsicExtra

		main = max(main, l.size+extra)
	}

	if l.end > 0 {
		f.lines = append(f.lines, l)
	}

	return main, cross + l.height
}

// Start from the flex bases, freezing only constraints that oppose the chosen direction.
func resolve(boxes []box, space float32) float32 {
	growing := space > 0

	for i := range boxes {
		b := &boxes[i]

		b.factorValue = b.factor(space)

		blocked := growing && b.basis > b.size || !growing && b.basis < b.size
		if blocked || !(b.factorValue > 0 && b.factorValue <= math.MaxFloat32) {
			b.factorValue = 0

			continue
		}

		space += b.size - b.basis

		b.size = b.basis
	}

	return distributeSizes(boxes, space)
}

func distributeSizes(boxes []box, space float32) float32 {
	for range len(boxes) + 1 {
		var total float32

		for i := range boxes {
			total += boxes[i].factorValue
		}

		if total <= 0 {
			return space
		}

		var violation float32

		for i := range boxes {
			b := &boxes[i]
			if b.factorValue <= 0 {
				continue
			}

			target := b.basis + space*b.factorValue/total

			b.size = b.main.clamp(target)
			b.violation = b.size - target

			violation += b.violation
		}

		if violation == 0 {
			return 0
		}

		for i := range boxes {
			b := &boxes[i]
			if b.factorValue > 0 && (b.violation > 0) == (violation > 0) && b.violation != 0 {
				space -= b.size - b.basis

				b.factorValue = 0
			}
		}
	}

	return 0
}

func (b *box) factor(space float32) float32 {
	if space < 0 {
		return max(0, b.shrink) * b.basis
	}

	return max(0, b.grow)
}

func distribute(mode Alignment, space float32, n int, reverse bool) (offset, gap float32) {
	if n == 0 {
		return 0, 0
	}

	count := float32(n)

	switch mode {
	case Auto, Start, End, Stretch:
	case Center:
		return space / 2, 0
	case SpaceBetween:
		if n > 1 && space > 0 {
			return 0, space / (count - 1)
		}
	case SpaceEvenly:
		if space > 0 {
			return space / (count + 1), space / (count + 1)
		}
	case SpaceAround:
		if space > 0 {
			return space / (2 * count), space / count
		}
	}

	if (mode == End) != reverse {
		return space, 0
	}

	return 0, 0
}

func (f *Layouter) placeLines(rd *rasm.Renderer, a axes, cross float32) {
	if len(f.lines) == 0 {
		return
	}

	reverse := f.Wrap == WrapReverse
	if reverse {
		slices.Reverse(f.lines)
	}

	extra := a.height - cross
	offset, gap := distribute(f.AlignContent, extra, len(f.lines), reverse)
	stretch := float32(0)

	if f.AlignContent == Auto || f.AlignContent == Stretch {
		stretch = max(0, extra) / float32(len(f.lines))
		if extra > 0 {
			offset = 0
		}
	}

	top := a.top + offset

	for _, l := range f.lines {
		height := l.height + stretch
		if f.Wrap == NoWrap {
			height = a.height
			top = a.top
		}

		f.placeLine(rd, a, l, top, height)

		top += height + a.lineGap + gap
	}
}

func (f *Layouter) placeLine(rd *rasm.Renderer, a axes, l line, top, height float32) {
	boxes := f.boxes[l.start:l.end]
	free := l.free

	var auto float32

	if free > 0 && l.auto > 0 {
		auto = free / float32(l.auto)
		free = 0
	}

	start, between := distribute(f.Justify, free, l.count, a.reverse)
	x := a.start + start

	i := 0

	for j := range boxes {
		b := &boxes[j]
		if b.collapsed {
			setCorners(b.child, f.mask)
			f.place(rd, b, x, top, height, a.relative)

			continue
		}

		if i > 0 {
			x += a.gap + between
		}

		if b.autoStart && !a.reverse {
			x += auto
		}

		setCorners(b.child, f.corners(i, l.count))
		f.place(rd, b, x, top, height, a.relative)

		if b.autoStart && a.reverse {
			x += auto
		}

		x += b.margin.total() + b.size
		i++
	}
}

func (f *Layouter) corners(i, count int) int {
	if f.vertical() {
		return f.joinCorners(i, count, rasm.CnrTL|rasm.CnrTR, rasm.CnrBL|rasm.CnrBR)
	}

	return f.joinCorners(i, count, rasm.CnrTL|rasm.CnrBL, rasm.CnrTR|rasm.CnrBR)
}

func (f *Layouter) joinCorners(i, count, first, last int) int {
	if !f.Align || count == 1 {
		return f.mask
	}

	c := 0
	if i == 0 {
		c |= first
	}

	if i == count-1 {
		c |= last
	}

	return c & f.mask
}

func (f *Layouter) place(rd *rasm.Renderer, b *box, x, top, height float32, relative bool) {
	available := height - b.inset.total()
	h := b.height

	if b.align == Stretch {
		h = b.cross.clamp(available)
	}

	offset, _ := distribute(b.align, available-h, 1, f.Wrap == WrapReverse)
	x, y := f.xy(x+b.margin.before, top+b.inset.before+offset)
	w, h := f.xy(b.size, h)

	if relative {
		if !b.resolved {
			rasm.Layout(b.child, rd, rasm.Tight(w, h))
		}

		rd.Position(b.child, x, y)

		return
	}

	rasm.Arrange(b.child, x, y, w, h, rd)
}

// Bind attaches a container and adds its dynamic children in order.
func (s *Gutters) Bind(owner rasm.Widget, children []rasm.Widget, parts ...rasm.Component) {
	s.owner = rasm.BaseOf(owner)
	rasm.InitBase(owner, append(parts, s.Component())...)

	for _, child := range children {
		s.Add(child)
	}
}

// ContainerGutters exposes shared spacing controls to the inspector.
func (s *Gutters) ContainerGutters() *Gutters {
	return s
}

// Gap resolves the spacing override or uses the container's default gap.
func (s *Gutters) Gap(rd *rasm.Renderer, fallback float32) float32 {
	if s.Align || s.Spacing == NoGap {
		return 0
	}

	if s.Spacing > 0 {
		return float32(s.Spacing)
	}

	if s.GapUnits > 0 {
		return s.GapUnits * rd.LayoutUnit()
	}

	if s.DefaultGapUnits > 0 {
		return s.DefaultGapUnits * rd.LayoutUnit()
	}

	return fallback
}

// Inset resolves the stack padding at the current layout scale.
func (s *Gutters) Inset(rd *rasm.Renderer) float32 {
	if s.Padding < 0 {
		return s.paddingUnits * rd.LayoutUnit()
	}

	return float32(s.Padding)
}

// SetPaddingUnits sizes the inset in layout units until SetPadding overrides it.
func (s *Gutters) SetPaddingUnits(units float32) {
	s.paddingUnits = units
	s.SetPadding(-1)
}

// SetSpacingUnits sizes the gap in layout units until SetSpacing overrides it.
func (s *Gutters) SetSpacingUnits(units float32) {
	if units == 0 {
		s.SetSpacing(NoGap)

		return
	}

	s.SetSpacing(0)

	s.GapUnits = units
}

// SetSpacing sets the gap between children in pixels.
func (s *Gutters) SetSpacing(px int) {
	n := s.owner
	n.Stale()

	s.Spacing = px
	s.GapUnits = 0

	n.Relayout()
}

// SetPadding sets the inset around children in pixels.
func (s *Gutters) SetPadding(px int) {
	n := s.owner
	n.Stale()

	s.Padding = px

	n.Relayout()
}

// SetAlign joins adjacent controls into an aligned group.
func (s *Gutters) SetAlign(on bool) {
	n := s.owner
	n.UpdateStyle(&s.Align, on, true)
}
