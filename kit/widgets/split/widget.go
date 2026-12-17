// SPDX-License-Identifier: GPL-3.0-or-later

// Package split divides a row between two children.
package split

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
)

// Split is a row with the split layout capability.
type Split struct {
	row.Row
	Split float32
}

// New is a Row where left takes Factor of the width.
func New(left, right kit.Widget, o Opt) *Split {
	f := 0.4
	if o.Factor != nil {
		f = *o.Factor
	}
	w := kit.InitStack(&Split{}, o.StackOpt, []kit.Widget{left, right})
	w.setWeights(float32(f), kit.BaseOf(left), kit.BaseOf(right))

	return w
}

// WidgetInfo returns the split widget's class metadata.
func (*Split) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "split", Caps: kit.CapSplit}
}

// SetSplit sets the fraction allocated to the first child.
func (w *Split) SetSplit(f float32) {
	w.setWeights(f, kit.BaseOf(w.Child(0)), kit.BaseOf(w.Child(1)))
}

func (w *Split) setWeights(f float32, left, right *kit.Base) {
	kit.Stale(w)
	w.Split = f
	if left != nil {
		left.SetWeight(f)
	}
	if right != nil {
		right.SetWeight(1 - f)
	}
	kit.Relayout(w)
}
