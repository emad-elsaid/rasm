// SPDX-License-Identifier: GPL-3.0-or-later

// Package split divides a row between two children.
package split

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/row"
)

// Split is a row with the split layout capability.
type Split struct {
	row.Row
	Split float32
}

// New is a Row where left takes Factor of the width.
func New(left, right rasm.Widget, o Opt) *Split {
	f := 0.4
	if o.Factor != nil {
		f = *o.Factor
	}

	w := rasm.InitStack(&Split{}, o.StackOpt, []rasm.Widget{left, right})
	w.setWeights(float32(f), rasm.BaseOf(left), rasm.BaseOf(right))

	return w
}

// WidgetInfo returns the split widget's class metadata.
func (*Split) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "split", Caps: rasm.CapSplit}
}

// SetSplit sets the fraction allocated to the first child.
func (w *Split) SetSplit(f float32) {
	w.setWeights(f, rasm.BaseOf(w.Child(0)), rasm.BaseOf(w.Child(1)))
}

func (w *Split) setWeights(f float32, left, right *rasm.Base) {
	rasm.Stale(w)

	w.Split = f
	if left != nil {
		left.SetWeight(f)
	}

	if right != nil {
		right.SetWeight(1 - f)
	}

	rasm.Relayout(w)
}
