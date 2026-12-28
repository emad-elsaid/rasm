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
	ready        bool
	reserved     int
	weightsDue   int
	pending      [2]float32
	dynamic      rasm.ChildList
	grip         *divider.Divider
	rejected     *divider.Divider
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

	w.ready = true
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
		// The list keeps the grip first so a single move can swap panes.
		if (i == 0 || i == 1) && w.hasGrip() && w.dynamic.ChildCount() > 1 {
			i = 1 - i
		}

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
	if !w.ready || w.Widget() != w || w.paneCount()+w.reserved >= 2 {
		return false
	}

	if w.ChildIndex(rasm.BaseOf(pane)) >= 0 {
		return false
	}

	if w.hasGrip() && index >= 0 {
		index++
	}

	w.reserved++

	added := w.dynamic.AddAt(pane, index)

	w.reserved--

	if added {
		w.restore()
	}

	return added
}

// Move reorders a standalone pane by child index, keeping the divider between panes.
func (w *Split) Move(pane rasm.Widget, index int) bool {
	if w.Widget() != w {
		return false
	}

	if w.hasGrip() {
		if index == 1 || rasm.BaseOf(pane) == &w.grip.Base {
			return false
		}

		if index == 0 {
			index = 1
		}
	}

	return w.dynamic.Move(pane, index)
}

// Remove detaches a dynamic pane, leaving fixed fields and the divider in place.
func (w *Split) Remove(pane rasm.Widget) {
	if w.grip == nil || rasm.BaseOf(pane) != &w.grip.Base {
		w.dynamic.Remove(pane)
	}
}

// ReplacePane swaps a dynamic pane, preserving the requested ratio and the other pane.
func (w *Split) ReplacePane(old, next rasm.Widget) bool {
	if w.Widget() != w || w.grip != nil && rasm.BaseOf(old) == &w.grip.Base {
		return false
	}

	if !w.dynamic.Replace(old, next) {
		return false
	}

	w.restore()

	return true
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

	if grip == nil || child != &grip.Base {
		w.pending = w.weights()
		w.weightsDue = 2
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
	previous := w.grip
	w.updateDivider()

	if w.grip != previous {
		w.Reflow()
	}

	w.restore()
	w.Flex.Arrange(rd)

	grip := w.grip
	if grip == nil || grip.Parent() != &w.Base {
		return
	}

	left, right := w.activePanes()
	if right == nil || !left.Visible() || !right.Visible() {
		grip.Cancel()

		if grip.Parent() == &w.Base {
			rasm.Arrange(grip, 0, 0, 0, 0, rd)
			grip.SetLayoutHidden(true)
		}

		return
	}

	grip.SetLayoutHidden(false)

	x := left.X + left.W
	rasm.Arrange(grip, float32(x), float32(w.Y), float32(max(0, right.X-x)), float32(w.H), rd)
}

// Factor returns the first pane's share of the combined weights.
func (w *Split) Factor() float32 {
	weights := w.weights()
	total := weights[0] + weights[1]

	if total <= 0 {
		return 0
	}

	return weights[0] / total
}

// SetSplit sets the fraction allocated to the first pane.
func (w *Split) SetSplit(f float32) {
	f = min(1, max(0, f))
	w.pending = [2]float32{f, 1 - f}
	w.weightsDue = 2
	w.restore()
}

func (w *Split) weights() [2]float32 {
	if w.weightsDue != 0 {
		return w.pending
	}

	left, right := w.panes()
	if right == nil {
		return [2]float32{}
	}

	return [2]float32{w.Item(left).Grow, w.Item(right).Grow}
}

func (w *Split) fixedPanes() bool {
	owner := w.Widget()

	return owner != nil && owner != w
}

func (w *Split) hasGrip() bool {
	return w.grip != nil && w.dynamic.ChildBase(0) == &w.grip.Base
}

func (w *Split) updateDivider() {
	if !w.Resizable {
		w.rejected = nil
	}

	if !w.ready || w.Resizable == (w.grip != nil) {
		return
	}

	if grip := w.grip; grip != nil {
		// Returning a borrowed divider clears its grab before Detach.
		grip.Cancel()

		if !w.Resizable && w.grip == grip {
			w.dynamic.Remove(grip)
		}

		return
	}

	w.grip = w.nextDivider()
	w.DefaultGapUnits = 0.5

	if !w.dynamic.AddAt(w.grip, 0) {
		w.rejected, w.grip = w.grip, nil
		w.DefaultGapUnits = 0
	}
}

func (w *Split) nextDivider() *divider.Divider {
	if d := w.rejected; d != nil {
		w.rejected = nil

		if d.Parent() == nil && d.Ctx() == nil && rasm.InitWidget(d) != nil {
			d.SetEnabled(w.Enabled())

			return d
		}
	}

	var start float32

	return divider.New(divider.Opt{
		Disabled: !w.Enabled(),
		OnPress:  func() { start = w.Factor() },
		OnDrag:   func(dx int) { w.resize(start, dx) },
		OnReset:  w.reset,
	})
}

func (w *Split) reset() {
	ratio := w.InitialRatio
	if ratio == 0 {
		ratio = 0.4
	}

	w.SetSplit(ratio)
}

func (w *Split) restore() {
	if w.weightsDue != 2 {
		return
	}

	left, right := w.panes()
	if right == nil || left.Detaching() || right.Detaching() {
		return
	}

	w.weightsDue--
	w.Flex.SetItem(left, flex.Portion(w.pending[0]))

	// A synchronous host request can replace both weights during the first write.
	if w.weightsDue == 1 {
		w.weightsDue--
		w.Flex.SetItem(right, flex.Portion(w.pending[1]))
	}
}

func (w *Split) paneItem(_ *rasm.Renderer, _, child, _ *rasm.Base, item flex.Item) flex.Item {
	if w.grip != nil && child == &w.grip.Base {
		return flex.Item{Collapsed: true}
	}

	if w.weightsDue == 2 {
		item.Grow = 1
	}

	item.Collapsed = item.Grow <= 0

	return item
}

func (w *Split) paneCount() int {
	count := w.ChildCount()
	if w.hasGrip() {
		count--
	}

	return count
}

func (w *Split) panes() (left, right *rasm.Base) {
	if w.paneCount() < 2 {
		return nil, nil
	}

	return w.ChildBase(0), w.ChildBase(w.ChildCount() - 1)
}

func (w *Split) activePanes() (left, right *rasm.Base) {
	left, right = w.panes()
	if right == nil || left.Parent() != &w.Base || right.Parent() != &w.Base {
		return nil, nil
	}

	return left, right
}

func (w *Split) resize(start float32, dx int) {
	if dx == 0 {
		w.SetSplit(start)

		return
	}

	left, right := w.activePanes()
	if !w.Enabled() || right == nil {
		return
	}

	width := float32(max(1, left.W+right.W))
	minimum := min(0.5, max(1, w.MinPaneUnits*float32(rasm.RendererOf(w).Unit()))/width)
	low, high := min(start, minimum), max(start, 1-minimum)
	w.SetSplit(max(low, min(high, start+float32(dx)/width)))
}
