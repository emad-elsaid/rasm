// SPDX-License-Identifier: GPL-3.0-or-later

// Package split divides a row between two children.
package split

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/divider"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Split allocates a row between two weighted panes.
type Split struct {
	flex.Flex
	tooltip.Support
	grip *divider.Divider
}

// New gives the left pane the fraction of width specified by Factor.
func New(left, right rasm.Widget, o Opt) *Split {
	initial := float32(0.4)
	if o.Factor != nil {
		initial = float32(*o.Factor)
	}

	w := &Split{}
	layout := flex.Opt{Opt: o.Opt, Join: o.Align, Gap: o.Spacing, DefaultItem: flex.Portion(1), Resolve: paneItem}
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

	w.Init(w, layout, children)

	if w.grip != nil {
		w.SetItem(w.grip, flex.Item{})
	}

	w.Padding = o.Padding
	w.SetTooltip(o.Tooltip)
	w.SetSplit(initial)

	return w
}

func paneItem(_ *rasm.Renderer, _, _, _ *rasm.Base, item flex.Item) flex.Item {
	item.Collapsed = item.Grow <= 0

	return item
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

// SetTooltip sends resize hints to the grip when present.
func (w *Split) SetTooltip(text string) {
	w.Support.SetTooltip(text)

	if w.grip != nil {
		w.grip.SetTooltip(text)
	}
}

// HasHoverOverlay leaves the resize hint on the handle alone.
func (w *Split) HasHoverOverlay() bool {
	return w.grip == nil && w.Support.HasHoverOverlay()
}

// Arrange places the handle in the gap left by the two pane weights.
func (w *Split) Arrange(rd *rasm.Renderer) {
	w.Flex.Arrange(rd)

	if w.grip == nil || len(w.Kids) != 3 {
		return
	}

	left, right := w.Kids[0], w.Kids[2]
	x := left.X + left.W
	width := right.X - x

	if !left.Visible() || !right.Visible() {
		width = 0
	}

	rasm.Arrange(w.grip, float32(x), float32(w.Y), float32(max(0, width)), float32(w.H), rd)
}

// Factor returns the first pane's share of the combined weights.
func (w *Split) Factor() float32 {
	if len(w.Kids) < 2 {
		return 0
	}

	left, right := w.Item(w.Kids[0]).Grow, w.Item(w.Kids[len(w.Kids)-1]).Grow
	if left+right <= 0 {
		return 0
	}

	return left / (left + right)
}

// SetSplit sets the fraction allocated to the first child.
func (w *Split) SetSplit(f float32) {
	f = min(1, max(0, f))
	if len(w.Kids) > 0 {
		w.SetItem(w.Kids[0], flex.Portion(f))
	}

	if len(w.Kids) > 1 {
		w.SetItem(w.Kids[len(w.Kids)-1], flex.Portion(1-f))
	}
}

func (w *Split) resize(start float32, dx int, units float32) {
	if !w.Enabled() || len(w.Kids) != 3 {
		return
	}

	width := float32(max(1, w.Kids[0].W+w.Kids[2].W))
	minimum := min(0.5, max(1, units*float32(rasm.RendererOf(w).Unit()))/width)
	low, high := min(start, minimum), max(start, 1-minimum)
	w.SetSplit(max(low, min(high, start+float32(dx)/width)))
}
