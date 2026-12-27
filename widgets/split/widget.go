// SPDX-License-Identifier: GPL-3.0-or-later

// Package split divides a row between two children.
package split

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/divider"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Split allocates a row between two weighted panes.
type Split struct {
	flex.Flex
	Left, Right  rasm.Widget // Initial dynamic panes for Init or fixed pane fields for InitFor.
	InitialRatio float32     // Zero uses 0.4; CollapseLeft starts with the left pane closed.
	MinPaneUnits float32     // Minimum pane width during a drag, in layout units.
	Resizable    bool        // Applied at layout; SetResizable updates the divider immediately.
	dynamic      rasm.ChildList
	grip         *divider.Divider
	pending      *float32
}

// CollapseLeft gives the right pane the full width at initialization and reset.
const CollapseLeft = -1

// New gives the left pane the fraction of width specified by Factor.
func New(left, right rasm.Widget, o Opt) *Split {
	w := &Split{Left: left, Right: right, Align: o.Align, Padding: o.Padding, MinPaneUnits: o.MinPaneUnits}
	if o.Factor != nil {
		w.InitialRatio = float32(*o.Factor)
		if w.InitialRatio == 0 {
			w.InitialRatio = CollapseLeft
		}
	}

	w.Init()
	o.Apply(w)

	if o.Spacing != nil {
		w.SetSpacing(*o.Spacing)
	}

	w.SetResizable(o.Resizable)

	return w
}

// Init initializes the supplied panes or prepares an empty split for dynamic panes.
func (w *Split) Init() {
	w.InitFor(w, w.Left, w.Right)
}

// InitFor binds the enclosing widget and places its panes on either side of the optional divider.
func (w *Split) InitFor(owner, left, right rasm.Widget) {
	if w.Widget() != nil {
		return
	}

	layout := flex.Opt{Join: w.Align, DefaultItem: flex.Portion(1), Resolve: w.paneItem}

	if w.Spacing != 0 {
		layout.Gap = new(w.Spacing)
	}

	if owner != w {
		w.Left, w.Right = left, right
	}

	w.Layout.InitFor(owner, layout, nil, &w.dynamic)

	if owner == w {
		w.Left, w.Right = nil, nil
		w.dynamic.Add(left)
		w.dynamic.Add(right)
	}

	w.reset()
	w.updateDivider()
}

// ChildCount includes the divider only while it belongs to the split.
func (w *Split) ChildCount() int {
	if w.fixedPanes() {
		return 2 + w.dynamic.ChildCount()
	}

	return w.dynamic.ChildCount()
}

// Child returns panes and the optional divider in display order.
func (w *Split) Child(i int) rasm.Widget {
	if !w.fixedPanes() {
		return w.dynamic.Child(i)
	}

	switch i {
	case 0:
		return w.Left
	case w.ChildCount() - 1:
		return w.Right
	}

	return w.dynamic.Child(i - 1)
}

// WidgetInfo identifies the layout container.
func (*Split) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "split"}
}

// SetEnabled controls resizing without changing either pane's controls.
func (w *Split) SetEnabled(on bool) {
	if !on && w.grip != nil {
		w.grip.Cancel()
	}

	w.Base.SetEnabled(on)

	if w.grip != nil {
		w.grip.SetEnabled(on)
	}
}

// SetResizable installs the divider or cancels an active drag and removes it.
func (w *Split) SetResizable(on bool) {
	w.Resizable = on
	w.updateDivider()
}

// Divider returns the resize handle, or nil for a fixed split.
func (w *Split) Divider() *divider.Divider {
	return w.grip
}

// Add appends a dynamic pane, keeping the divider after the first pane.
func (w *Split) Add(pane rasm.Widget) bool {
	return w.AddAt(pane, -1)
}

// AddAt inserts a pane only when the standalone split has an open slot.
func (w *Split) AddAt(pane rasm.Widget, index int) bool {
	if w.Widget() != w || w.paneCount() >= 2 {
		return false
	}

	if w.ChildIndex(rasm.BaseOf(pane)) >= 0 || !w.dynamic.AddAt(pane, index) {
		return false
	}

	if w.grip != nil {
		w.dynamic.Move(w.grip, 1)
	}

	return true
}

// Remove detaches a dynamic pane, leaving fixed fields and the divider in place.
func (w *Split) Remove(pane rasm.Widget) {
	if w.grip == nil || rasm.BaseOf(pane) != &w.grip.Base {
		w.dynamic.Remove(pane)
	}
}

// ReplacePane swaps a dynamic pane, preserving the requested ratio and the other pane.
func (w *Split) ReplacePane(old, next rasm.Widget) bool {
	pane := rasm.BaseOf(old)
	if w.Widget() != w || pane == nil || pane.Detaching() || pane.Widget() == w.grip {
		return false
	}

	index := w.ChildIndex(pane)
	if index < 0 || w.ChildIndex(rasm.BaseOf(next)) >= 0 {
		return false
	}

	// Append so Detach can cancel a drag against the original pair.
	if !w.dynamic.Add(next) {
		return false
	}

	if !w.dynamic.Remove(pane) {
		w.dynamic.Remove(next)

		return false
	}

	moved := w.dynamic.Move(next, index)
	w.restore()

	return moved
}

// Detach cancels a departing divider or preserves the ratio while a pane is missing.
func (w *Split) Detach(child *rasm.Base) {
	grip := w.grip
	if grip != nil {
		grip.Cancel()

		if grip == w.grip && child != &grip.Base {
			grip.SetLayoutHidden(true)
		}
	}

	if w.pending == nil && (grip == nil || child != &grip.Base) {
		if w.paneCount() > 2 {
			// Transfer the weight even when the sibling is borrowed.
			w.Flex.SetItem(w.Child(w.ChildCount()-1), flex.Portion(w.Item(child).Grow))
		} else {
			w.pending = new(w.Factor())
		}
	}

	w.Flex.Detach(child)
}

// Detached releases the divider after input cleanup and damage tracking.
func (w *Split) Detached(child *rasm.Base) {
	if w.grip != nil && child == &w.grip.Base {
		w.grip = nil
		w.DefaultGapUnits = 0
	}

	w.Flex.Detached(child)
}

// SetItem applies an explicit layout rule after restoring the requested ratio.
func (w *Split) SetItem(child rasm.Widget, item flex.Item) {
	w.restore()
	w.Flex.SetItem(child, item)
}

// Measure restores both pane weights before measuring a replacement.
func (w *Split) Measure(rd *rasm.Renderer) (width, height float32) {
	w.restore()

	return w.Flex.Measure(rd)
}

// Arrange places the handle in the gap left by the two pane weights.
func (w *Split) Arrange(rd *rasm.Renderer) {
	grip := w.grip
	w.updateDivider()

	if w.grip != grip {
		w.Reflow()
	}

	w.restore()
	w.Flex.Arrange(rd)

	if w.grip == nil {
		return
	}

	left, right := w.panes()
	if right == nil || !left.Visible() || !right.Visible() {
		rasm.Arrange(w.grip, 0, 0, 0, 0, rd)
		w.grip.SetLayoutHidden(true)

		return
	}

	w.grip.SetLayoutHidden(false)

	x := left.X + left.W
	rasm.Arrange(w.grip, float32(x), float32(w.Y), float32(max(0, right.X-x)), float32(w.H), rd)
}

// Factor returns the first pane's share of the combined weights.
func (w *Split) Factor() float32 {
	if w.pending != nil {
		return *w.pending
	}

	a, b := w.panes()
	if b == nil {
		return 0
	}

	left, right := w.Item(a).Grow, w.Item(b).Grow
	if left+right <= 0 {
		return 0
	}

	return left / (left + right)
}

// SetSplit sets the fraction allocated to the first pane.
func (w *Split) SetSplit(f float32) {
	f = min(1, max(0, f))

	left, right := w.panes()

	if right == nil {
		w.pending = new(f)

		return
	}

	w.pending = nil
	w.Flex.SetItem(left, flex.Portion(f))
	w.Flex.SetItem(right, flex.Portion(1-f))
}

func (w *Split) fixedPanes() bool {
	owner := w.Widget()

	return owner != nil && owner != w
}

func (w *Split) updateDivider() {
	if w.Widget() == nil || w.Resizable == (w.grip != nil) {
		return
	}

	if w.grip != nil {
		w.dynamic.Remove(w.grip)

		return
	}

	var start float32

	w.grip = divider.New(divider.Opt{
		Disabled: !w.Enabled(),
		OnPress:  func() { start = w.Factor() },
		OnDrag:   func(dx int) { w.resize(start, dx) },
		OnReset:  w.reset,
	})
	w.DefaultGapUnits = 0.5

	if !w.dynamic.AddAt(w.grip, 1) {
		w.grip = nil
		w.DefaultGapUnits = 0
	}
}

func (w *Split) reset() {
	ratio := w.InitialRatio
	if ratio == 0 {
		ratio = 0.4
	}

	w.SetSplit(ratio)
}

func (w *Split) restore() {
	if w.pending == nil {
		return
	}

	if _, right := w.panes(); right != nil {
		w.SetSplit(*w.pending)
	}
}

func (w *Split) paneItem(_ *rasm.Renderer, _, child, _ *rasm.Base, item flex.Item) flex.Item {
	if w.grip != nil && child == &w.grip.Base {
		return flex.Item{Collapsed: true}
	}

	if w.pending != nil {
		item.Grow = 1
	}

	item.Collapsed = item.Grow <= 0

	return item
}

func (w *Split) paneCount() int {
	count := w.ChildCount()
	if w.grip != nil {
		count--
	}

	return count
}

func (w *Split) panes() (first, second *rasm.Base) {
	var left *rasm.Base

	for _, child := range w.ChildBases() {
		if w.grip != nil && child == &w.grip.Base {
			continue
		}

		if left != nil {
			return left, child
		}

		left = child
	}

	return left, nil
}

func (w *Split) resize(start float32, dx int) {
	left, right := w.panes()
	if !w.Enabled() || right == nil {
		return
	}

	width := float32(max(1, left.W+right.W))
	minimum := min(0.5, max(1, w.MinPaneUnits*float32(rasm.RendererOf(w).Unit()))/width)
	low, high := min(start, minimum), max(start, 1-minimum)
	w.SetSplit(max(low, min(high, start+float32(dx)/width)))
}
