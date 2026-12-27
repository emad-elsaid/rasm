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
	grip    *divider.Divider
	pending *float32
}

// New gives the left pane the fraction of width specified by Factor.
func New(left, right rasm.Widget, o Opt) *Split {
	initial := float32(0.4)
	if o.Factor != nil {
		initial = float32(*o.Factor)
	}

	w := &Split{}
	layout := flex.Opt{Opt: o.Opt, Join: o.Align, Gap: o.Spacing, DefaultItem: flex.Portion(1), Resolve: w.paneItem}
	children := []rasm.Widget{left, right}

	if o.Resizable {
		layout.GapUnits = 0.5

		var start float32

		w.grip = divider.New(divider.Opt{
			Disabled: o.Disabled,
			OnPress:  func() { start = w.Factor() },
			OnDrag:   func(dx int) { w.resize(start, dx, o.MinPaneUnits) },
			OnReset:  func() { w.SetSplit(initial) },
		})
		children = []rasm.Widget{left, w.grip, right}
	}

	w.InitFor(w, layout, children)

	w.Padding = o.Padding
	w.SetSplit(initial)

	return w
}

// WidgetInfo identifies the layout container.
func (*Split) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "split"}
}

// SetEnabled controls resizing without changing either pane's controls.
func (w *Split) SetEnabled(on bool) {
	w.Base.SetEnabled(on)

	if w.grip != nil {
		w.grip.SetEnabled(on)
	}
}

// Divider returns the resize handle, or nil for a fixed split.
func (w *Split) Divider() *divider.Divider {
	return w.grip
}

// Detach preserves the ratio while a pane is being replaced.
func (w *Split) Detach(child *rasm.Base) {
	if w.grip != nil && child == &w.grip.Base {
		w.grip = nil
	} else if w.pending == nil {
		w.pending = new(w.Factor())
	}

	w.Flex.Detach(child)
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
	w.restore()
	w.Flex.Arrange(rd)

	if w.grip == nil || w.grip.Parent() != &w.Base {
		return
	}

	left, right := w.panes()
	if right == nil || !left.Visible() || !right.Visible() {
		rasm.Arrange(w.grip, 0, 0, 0, 0, rd)

		return
	}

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

func (w *Split) resize(start float32, dx int, units float32) {
	left, right := w.panes()
	if !w.Enabled() || right == nil {
		return
	}

	width := float32(max(1, left.W+right.W))
	minimum := min(0.5, max(1, units*float32(rasm.RendererOf(w).Unit()))/width)
	low, high := min(start, minimum), max(start, 1-minimum)
	w.SetSplit(max(low, min(high, start+float32(dx)/width)))
}
