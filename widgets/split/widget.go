// SPDX-License-Identifier: GPL-3.0-or-later

// Package split divides a row between two children.
package split

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Split allocates a row between two weighted panes.
type Split struct {
	flex.Flex
}

// New gives the left pane the fraction of width specified by Factor.
func New(left, right rasm.Widget, o Opt) *Split {
	f := 0.4
	if o.Factor != nil {
		f = *o.Factor
	}

	w := &Split{}
	layout := flex.Opt{
		Opt: o.Opt, Join: o.Align, Gap: o.Spacing,
		DefaultItem: flex.Portion(1), Resolve: paneItem,
	}
	w.Init(w, layout, []rasm.Widget{left, right})

	w.Padding = o.Padding
	w.SetSplit(float32(f))

	return w
}

func paneItem(_ *rasm.Renderer, _, _, _ *rasm.Base, item flex.Item) flex.Item {
	item.Collapsed = item.Grow <= 0

	return item
}

// WidgetInfo returns the split widget's class metadata.
func (*Split) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "split"}
}

// Factor returns the first pane's share of the combined weights.
func (w *Split) Factor() float32 {
	if len(w.Kids) < 2 {
		return 0
	}

	left, right := w.Item(w.Kids[0]).Grow, w.Item(w.Kids[1]).Grow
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
		w.SetItem(w.Kids[1], flex.Portion(1-f))
	}
}
