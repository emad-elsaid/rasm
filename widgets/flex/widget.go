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

	boundItems []Item
	index      map[*rasm.Base]int
}

type lines struct {
	*Layouter

	boxes []box
	lines []line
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
	corners                           int
	order                             int
	align                             Alignment
	factorValue, violation            float32
	intrinsicExtra                    float32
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

// Group places a group of existing children in a parent-relative rectangle.
func Group(rd *rasm.Renderer, bounds rasm.Rect, f Layouter, children ...*rasm.Base) {
	l := lines{Layouter: &f}
	a := l.axes(rd, bounds)

	a.relative = true
	a.minSize = a.size

	_, cross := l.sizeLines(rd, a, children)
	l.placeLines(rd, a, cross)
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
	if f.Align && f.vertical() && c.Box().Corners&(rasm.CnrBL|rasm.CnrBR) == 0 {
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
}

// Metadata identifies the container.
func (*Flex) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "flex"}
}

// Layout sizes the lines and positions children relative to this container.
func (f *Flex) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	if f.Resolve != nil {
		c.MinWidth = 0
	}

	return f.Layouter.Layout(rd, c)
}

// Placed runs custom rules that read the final window coordinates.
func (f *Flex) Placed(rd *rasm.Renderer) {
	if f.Resolve != nil {
		l := lines{Layouter: &f.Layouter}
		a := l.axes(rd, f.Box().LayoutRect)
		_, cross := l.sizeLines(rd, a, nil)
		l.placeLines(rd, a, cross)
	} else if f.Wrap == NoWrap && !f.reversed() {
		rasm.AllowScrollTranslation(f)
	}
}

// Layout resolves a bound layout or the specified group of children.
func (f *Layouter) Layout(rd *rasm.Renderer, c rasm.Constraints, children ...*rasm.Base) (width, height float32) {
	pool := rasm.Cache[[]lines](rd.Ctx)

	var l lines

	if n := len(*pool); n != 0 {
		l = (*pool)[n-1]
		*pool = (*pool)[:n-1]
	}

	l.Layouter = f

	defer func() {
		clear(l.boxes)

		if len(*pool) < 64 && cap(l.boxes) <= 16384 {
			*pool = append(*pool, lines{boxes: l.boxes[:0], lines: l.lines[:0]})
		}
	}()

	return l.layoutLines(rd, c, children)
}

func rowSize(rd *rasm.Renderer, boxes []box, tight bool) (extra, height float32) {
	for i := range boxes {
		b := &boxes[i]
		if b.collapsed || tight && b.align == Stretch {
			continue
		}

		w, h := rasm.Layout(b.child, rd, rasm.Loose(b.size)).Preferred()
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
	}

	f.owner.Stale()
}

func (f *lines) sizeLines(rd *rasm.Renderer, a axes, kids []*rasm.Base) (main, cross float32) {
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

func (f *lines) layoutLines(rd *rasm.Renderer, c rasm.Constraints, kids []*rasm.Base) (width, height float32) {
	w, h := c.MaxWidth, c.MaxHeight
	if w == rasm.Unbounded {
		a := f.axes(rd, rasm.R(0, 0, w, h))
		f.collect(rd, kids, nil)

		main, cross := f.breakLines(a, h != rasm.Unbounded && f.vertical())

		width, height = f.xy(main+a.main.total(), cross+a.cross.total())

		if h == rasm.Unbounded || f.vertical() {
			return width, height
		}

		w = max(width, c.MinWidth)

		clear(f.boxes)

		f.boxes = f.boxes[:0]
		f.lines = f.lines[:0]
	}

	a := f.axes(rd, rasm.R(0, 0, w, h))

	a.relative = c.MinWidth == c.MaxWidth
	a.minSize = max(0, c.MinHeight-a.main.total())
	a.tightRow = a.relative && f.Wrap == NoWrap && c.MinHeight == c.MaxHeight

	main, cross := f.sizeLines(rd, a, kids)

	width, height = f.xy(main+a.main.total(), cross+a.cross.total())

	if !a.relative {
		return width, height
	}

	w, h = c.Clamp(w, height)

	final := f.axes(rd, rasm.R(0, 0, w, h))

	final.relative = true
	f.placeLines(rd, final, cross)

	return w, h
}

func (f *Layouter) owns(c *rasm.Base) bool {
	return c != nil && f.owner != nil && (c.Parent() == f.owner || f.owner.ChildIndex(c) >= 0)
}

func (f *Layouter) storeItem(c *rasm.Base, item Item) {
	item.Widget = c

	if i := f.itemIndex(c); i >= 0 {
		f.boundItems[i] = item
	} else {
		if f.index != nil {
			f.index[c] = len(f.boundItems)
		}

		f.boundItems = append(f.boundItems, item)
		if f.index == nil && len(f.boundItems) > 8 {
			f.index = make(map[*rasm.Base]int, len(f.boundItems))
			for i, rule := range f.boundItems {
				f.index[rasm.BaseOf(rule.Widget)] = i
			}
		}
	}

	f.owner.Relayout()
}

func (f *Flex) flexAxis() (horizontal, reverse bool) {
	return !f.vertical(), f.reversed()
}

func (f *Layouter) itemIndex(c *rasm.Base) int {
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

func (f *lines) collect(rd *rasm.Renderer, kids []*rasm.Base, a *axes) {
	ordered := false

	items := f.Items
	count := len(kids)
	child := func(i int) *rasm.Base { return kids[i] }

	if f.owner != nil {
		items = f.boundItems
		count = f.owner.ChildCount()
		child = f.owner.ChildBase
	}

	f.boxes = slices.Grow(f.boxes, count)

	var prev *rasm.Base

	for i := range count {
		c := child(i)
		item := &f.DefaultItem

		if f.owner != nil {
			if j := f.itemIndex(c); j >= 0 {
				item = &items[j]
			}
		} else if i < len(items) {
			item = &items[i]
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
		f.prepareBox(b, rd, c, item, a)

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
		proposal := float32(0)
		if !f.vertical() && item.Basis > 0 {
			proposal = limits{item.MinWidth, item.MaxWidth}.clamp(item.Basis)
		}

		width, height = rasm.Layout(c, rd, rasm.Loose(proposal)).Preferred()

		return width, height, false
	}

	if !f.vertical() {
		if item.Basis != 0 {
			return 0, 0, false
		}

		limits := rasm.Loose(0)
		if item.MaxHeight > 0 {
			limits.MaxHeight = item.MaxHeight
		}

		return rasm.Layout(c, rd, limits).PreferredWidth, 0, false
	}

	return f.columnSize(rd, c, item, a)
}

func (f *Layouter) columnSize(
	rd *rasm.Renderer,
	c *rasm.Base,
	item *Item,
	a *axes,
) (width, height float32, resolved bool) {
	bounds := limits{item.MinWidth, item.MaxWidth}
	available := max(0, a.height-item.Margin.Left-item.Margin.Right)
	stretch := cmp.Or(item.AlignSelf, f.AlignItems, Stretch) == Stretch

	if !stretch || f.Wrap != NoWrap && a.size != rasm.Unbounded {
		width = rasm.Layout(c, rd, rasm.Loose(0)).PreferredWidth
		if f.Wrap != NoWrap {
			width = min(width, available)
		}

		_, height = rasm.Layout(c, rd, rasm.Loose(bounds.clamp(width))).Preferred()

		return width, height, false
	}

	width = bounds.clamp(available)

	if a.relative && f.Wrap == NoWrap && item.Basis > 0 {
		return width, item.Basis, false
	}

	if a.relative && f.Wrap == NoWrap && !f.Align && fixedHeight(item) {
		_, height = rasm.Layout(c, rd, rasm.Constraints{MinWidth: width, MaxWidth: width, MaxHeight: rasm.Unbounded}).
			Size()

		return width, height, true
	}

	width, height = rasm.Layout(c, rd, rasm.Loose(width)).Preferred()
	if f.Wrap != NoWrap {
		width = min(width, available)
	}

	return width, height, false
}

func fixedHeight(item *Item) bool {
	flexible := item.Basis != 0 || item.Grow != 0 || item.Shrink != 0

	return !flexible && item.MinHeight == 0 && item.MaxHeight == 0
}

func (f *Layouter) prepareBox(b *box, rd *rasm.Renderer, c *rasm.Base, item *Item, a *axes) {
	if item.Collapsed {
		*b = box{child: c, collapsed: true, order: item.Order}

		return
	}

	w, h, resolved := f.childSize(rd, c, item, a)

	*b = box{
		child:     c,
		resolved:  resolved,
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

func (f *lines) breakLines(a axes, constrained bool) (mainSize, crossSize float32) {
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

func (f *lines) placeLines(rd *rasm.Renderer, a axes, cross float32) {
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

func (f *lines) placeLine(rd *rasm.Renderer, a axes, l line, top, height float32) {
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
			b.corners = rasm.CnrAll
			f.place(rd, b, x, top, height, a.relative)

			continue
		}

		if i > 0 {
			x += a.gap + between
		}

		if b.autoStart && !a.reverse {
			x += auto
		}

		b.corners = f.corners(i, l.count)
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
		return rasm.CnrAll
	}

	c := 0
	if i == 0 {
		c |= first
	}

	if i == count-1 {
		c |= last
	}

	return c & rasm.CnrAll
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

	limits := rasm.Tight(w, h)
	if b.resolved {
		limits.MaxHeight = rasm.Unbounded
		limits.MinHeight = 0
	}

	result := rasm.Layout(b.child, rd, limits).WithCorners(b.corners)
	if relative {
		rd.Place(result, x, y)
	} else {
		result.At(rd, x, y)
	}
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
