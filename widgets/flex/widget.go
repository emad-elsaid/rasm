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

// NoGap places adjacent children together without joining their corners.
const NoGap = -1

// ZeroBasis starts a child at zero pixels instead of its natural size.
const ZeroBasis = -1

// Flex owns layout rules for its direct children, independent of tree order.
type Flex struct {
	Content []rasm.Widget
	rasm.Base
	Layout
	growing map[*rasm.Base]bool
}

// Layout runs Flex on the direct children of a widget. Keep it in a private
// field when the widget owns the controls and their sizing rules.
type Layout struct {
	Items []Item
	flow
	placed   bool
	lastMain float32
}

// flow is shared by containers and explicit groups of existing children.
type flow struct {
	Gutters
	mask                              int
	Resolve                           ResolveItem
	Direction                         Direction
	Wrap                              Wrapping
	Justify, AlignItems, AlignContent Alignment
	Insets                            Insets
	items                             map[*rasm.Base]Item
	DefaultItem                       Item

	boxItem      Item
	boxDirection Direction
	boxAlign     Alignment
	boxes        []box
	lines        []line
}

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
func (f *Layout) Bind(owner rasm.Widget, children []rasm.Widget, parts ...rasm.Component) {
	f.Gutters.Bind(owner, children, parts...)

	for i, item := range f.Items {
		if i < f.owner.ChildCount() {
			f.SetItem(f.owner.Child(i), item)
		}
	}

	f.Items = nil
}

// Measure returns the intrinsic size of an explicit group without changing ownership.
func Measure(rd *rasm.Renderer, o Layout, children ...*rasm.Base) (width, height float32) {
	f := o.flow

	f.mask = rasm.CnrAll
	f.collect(rd, children, o.Items)

	return f.measure(f.axes(rd, rasm.Rect{}), false)
}

// Arrange places the supplied group inside bounds without reparenting it.
// The caller selects the children and owns visibility and reflow.
func Arrange(rd *rasm.Renderer, bounds rasm.Rect, o Layout, children ...*rasm.Base) {
	f := o.flow

	f.mask = rasm.CnrAll
	f.collect(rd, children, o.Items)

	a := f.axes(rd, bounds)
	_, cross := f.breakLines(a, true)
	f.placeLines(rd, a, cross)
}

// Portion divides available space from a zero basis in proportion to grow.
func Portion(grow float32) Item {
	return Item{Grow: grow, Basis: ZeroBasis}
}

type axisOwner interface {
	rasm.Widget
	flexAxis() (bool, bool)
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

type growthKey [2]*rasm.Base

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
	f.items = nil
	f.boxes = nil
	f.lines = nil
}

// WidgetInfo identifies the container.
func (*Flex) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "flex"}
}

// SetItem stores a child's layout rules on its owner, even while a popup borrows it.
func (f *Layout) SetItem(w rasm.Widget, item Item) {
	c := rasm.BaseOf(w)
	if !f.owns(c) {
		return
	}

	f.storeItem(c, item)
}

// Item returns a copy of the child's layout rules.
func (f *Layout) Item(w rasm.Widget) Item {
	c := rasm.BaseOf(w)
	if !f.owns(c) {
		return Item{}
	}

	return f.rules(c)
}

// Detached releases layout state when a child leaves the container.
func (f *Layout) Detached(child *rasm.Base) {
	delete(f.items, child)
	f.owner.Stale()
}

// Measure reports the preferred size, using the last assigned extent for line breaks.
func (f *Layout) Measure(rd *rasm.Renderer) (width, height float32) {
	defer f.reset()

	a := f.axes(rd, f.owner.LayoutRect)
	f.collect(rd, nil, nil)

	return f.measure(a, f.placed)
}

func (f *flow) measure(a axes, constrained bool) (width, height float32) {
	main, cross := f.breakLines(a, constrained)

	return f.xy(main+a.main.total(), cross+a.cross.total())
}

// Arrange places children within the assigned rectangle.
func (f *Layout) Arrange(rd *rasm.Renderer) {
	f.ArrangeIn(rd, f.owner.LayoutRect)
}

// ArrangeIn reserves space for decorations such as a reorder grip outside the content rectangle.
func (f *Layout) ArrangeIn(rd *rasm.Renderer, r rasm.Rect) {
	defer f.reset()

	a := f.axes(rd, r)

	f.mask = f.owner.Corners
	f.collect(rd, nil, nil)

	_, cross := f.breakLines(a, true)
	if f.Wrap != NoWrap && (!f.placed || f.lastMain != a.size) {
		f.placed = true
		f.lastMain = a.size
		f.owner.Reflow()
	}

	f.placeLines(rd, a, cross)

	if w, ok := f.owner.Widget().(*Flex); ok && f.canTranslate(a) {
		rasm.AllowScrollTranslation(w)
	}
}

func (f *Layout) owns(c *rasm.Base) bool {
	return c != nil && f.owner != nil && (c.Parent() == f.owner || f.owner.ChildIndex(c) >= 0)
}

func (f *Layout) storeItem(c *rasm.Base, item Item) {
	if f.items == nil {
		f.items = make(map[*rasm.Base]Item)
	}

	f.items[c] = item
	f.owner.Relayout()
}

// Restrict vertical additions to exact pixel steps; centering may add a half pixel.
func (f *Layout) canTranslate(a axes) bool {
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

func (f *flow) rules(c *rasm.Base) Item {
	if item, ok := f.items[c]; ok {
		return item
	}

	return f.DefaultItem
}

func (f *flow) reset() {
	for i := range f.boxes {
		f.boxes[i].child = nil
	}

	f.boxes = f.boxes[:0]
	f.lines = f.lines[:0]
}

func (f *flow) reversed() bool {
	return f.Direction == RowReverse || f.Direction == ColumnReverse
}

func (f *flow) vertical() bool {
	return f.Direction == Column || f.Direction == ColumnReverse
}

func (f *flow) xy(x, y float32) (main, cross float32) {
	if f.vertical() {
		return y, x
	}

	return x, y
}

type edges struct{ before, after float32 }

func (e edges) total() float32 {
	return e.before + e.after
}

func (f *flow) edges(p Insets) (main, cross edges) {
	x, y := edges{p.Left, p.Right}, edges{p.Top, p.Bottom}
	if f.vertical() {
		return y, x
	}

	return x, y
}

type axes struct {
	main, cross                            edges
	start, top, size, height, gap, lineGap float32
	reverse                                bool
}

func (f *flow) axes(rd *rasm.Renderer, r rasm.Rect) axes {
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

type limits struct{ low, high float32 }

func (l limits) clamp(v float32) float32 {
	if l.high > 0 {
		v = min(v, l.high)
	}

	return max(0, l.low, v)
}

type box struct {
	child                             *rasm.Base
	margin, inset                     edges
	main, cross                       limits
	basis, size, height, grow, shrink float32
	autoStart, collapsed, defaults    bool
	order                             int
	align                             Alignment
	factorValue, violation            float32
	intrinsicExtra                    float32
	naturalW, naturalH                float32
}

func nextVisible(start, count int, child func(int) *rasm.Base) *rasm.Base {
	for i := start; i < count; i++ {
		if c := child(i); c != nil {
			return c
		}
	}

	return nil
}

func (f *flow) reserveBoxes(count int) {
	if f.boxItem != f.DefaultItem || f.boxDirection != f.Direction || f.boxAlign != f.AlignItems {
		f.boxes = nil
		f.boxItem, f.boxDirection, f.boxAlign = f.DefaultItem, f.Direction, f.AlignItems
	}

	f.boxes = slices.Grow(f.boxes, count)
}

func (f *flow) collect(rd *rasm.Renderer, kids []*rasm.Base, items []Item) {
	ordered := false

	count := len(kids)
	child := func(i int) *rasm.Base {
		c := kids[i]
		if c == nil || c.Borrowed() {
			return nil
		}

		return c
	}

	if f.owner != nil {
		count = f.owner.ChildCount()
		child = func(i int) *rasm.Base {
			c := f.owner.ChildBase(i)
			if c == nil || c.Parent() != f.owner || !c.Visible() {
				return nil
			}

			return c
		}
	}

	f.reserveBoxes(count)

	var prev *rasm.Base

	for i := range count {
		c := child(i)
		if c == nil {
			continue
		}

		item, override := f.items[c]
		if i < len(items) {
			item = items[i]
		} else if !override {
			item = f.DefaultItem
		}

		if f.Resolve != nil {
			item = f.Resolve(rd, prev, c, nextVisible(i+1, count, child), item)
		}

		n := len(f.boxes)

		f.boxes = f.boxes[:n+1]

		b := &f.boxes[n]
		f.prepareBox(b, rd, c, item, !override && f.owner != nil && f.Resolve == nil)

		prev = c
		ordered = ordered || b.order != 0
	}

	if ordered {
		slices.SortStableFunc(f.boxes, func(x, y box) int { return cmp.Compare(x.order, y.order) })
	}
}

func (f *flow) prepareBox(b *box, rd *rasm.Renderer, c *rasm.Base, item Item, defaults bool) {
	if item.Collapsed {
		*b = box{child: c, collapsed: true, order: item.Order}

		return
	}

	w, h := rasm.Natural(c, rd)

	if defaults && b.defaults && b.naturalW == w && b.naturalH == h {
		b.child = c
		b.size = b.main.clamp(b.basis)

		return
	}

	*b = box{
		child:     c,
		defaults:  defaults,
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
			b.intrinsicExtra = b.main.clamp(b.basis) - b.main.clamp(0)
		}

		b.basis = max(0, item.Basis)
	}

	b.size = b.main.clamp(b.basis)
	b.height = b.cross.clamp(b.height)
}

type line struct {
	start, end, count, auto int
	size, height            float32
	grow, shrink            bool
}

func (f *flow) breakLines(a axes, constrained bool) (mainSize, crossSize float32) {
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

func (f *flow) placeLines(rd *rasm.Renderer, a axes, cross float32) {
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

func (f *flow) placeLine(rd *rasm.Renderer, a axes, l line, top, height float32) {
	boxes := f.boxes[l.start:l.end]
	if a.reverse {
		slices.Reverse(boxes)
	}

	free := a.size - l.size
	if free > 0 && l.grow || free < 0 && l.shrink {
		free = resolve(boxes, free)
	}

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
			b.child.Corners = f.mask
			f.place(rd, b, x, top, height)

			continue
		}

		if i > 0 {
			x += a.gap + between
		}

		if b.autoStart && !a.reverse {
			x += auto
		}

		b.child.Corners = f.corners(i, l.count)
		f.place(rd, b, x, top, height)

		if b.autoStart && a.reverse {
			x += auto
		}

		x += b.margin.total() + b.size
		i++
	}
}

func (f *flow) corners(i, count int) int {
	if f.vertical() {
		return f.joinCorners(i, count, rasm.CnrTL|rasm.CnrTR, rasm.CnrBL|rasm.CnrBR)
	}

	return f.joinCorners(i, count, rasm.CnrTL|rasm.CnrBL, rasm.CnrTR|rasm.CnrBR)
}

func (f *flow) joinCorners(i, count, first, last int) int {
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

func (f *flow) place(rd *rasm.Renderer, b *box, x, top, height float32) {
	available := height - b.inset.total()
	h := b.height

	if b.align == Stretch {
		h = b.cross.clamp(available)
	}

	offset, _ := distribute(b.align, available-h, 1, f.Wrap == WrapReverse)
	x, y := f.xy(x+b.margin.before, top+b.inset.before+offset)
	w, h := f.xy(b.size, h)
	rasm.Arrange(b.child, x, y, w, h, rd)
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

// Direction selects the main axis and its starting edge.
type Direction int

// Rows use the horizontal axis and columns use the vertical axis.
const (
	Row Direction = iota
	Column
	RowReverse
	ColumnReverse
)

// Wrapping controls line breaks and the cross-axis starting edge.
type Wrapping int

// WrapReverse starts lines at the opposite cross edge.
const (
	NoWrap Wrapping = iota
	Wrap
	WrapReverse
)

// Alignment positions items or distributes spare space between them.
type Alignment int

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

// Insets describes physical edge distances in pixels.
type Insets struct{ Top, Right, Bottom, Left float32 }

// ResolveItem adjusts a child’s rules for the current renderer and visible neighbors.
// The resolver must not mutate the tree or the supplied basis.
type ResolveItem func(rd *rasm.Renderer, prev, child, next *rasm.Base, item Item) Item

// Item describes a direct child. Zero grow and shrink keep its preferred size.
type Item struct {
	Grow, Shrink                             float32
	Basis                                    float32 // Zero uses the natural size; ZeroBasis starts at zero pixels.
	MinWidth, MaxWidth, MinHeight, MaxHeight float32 // Zero maximum means unlimited.
	Margin                                   Insets
	AlignSelf                                Alignment
	Collapsed                                bool // Remove the item from sizing and leave an empty rectangle at its position.
	AutoStart                                bool // Absorb spare space before this item.
	Order                                    int
}
