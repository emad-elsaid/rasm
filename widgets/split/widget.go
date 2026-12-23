// SPDX-License-Identifier: GPL-3.0-or-later

// Package split divides a row between two children.
package split

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/row"
)

// Split allocates a row between two weighted panes.
type Split struct {
	row.Row
}

// New is a Row where left takes Factor of the width.
func New(left, right rasm.Widget, o Opt) *Split {
	f := 0.4
	if o.Factor != nil {
		f = *o.Factor
	}

	w := rasm.InitStack(&Split{}, o.StackOpt, []rasm.Widget{left, right})
	w.SetSplit(float32(f))

	return w
}

// WidgetInfo returns the split widget's class metadata.
func (*Split) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "split", Caps: rasm.CapRow}
}

// Factor returns the first pane's share of the combined weights.
func (w *Split) Factor() float32 {
	if len(w.Kids) < 2 {
		return 0
	}

	left, right := w.Kids[0].Weight, w.Kids[1].Weight
	if left+right <= 0 {
		return 0
	}

	return left / (left + right)
}

// SetSplit sets the fraction allocated to the first child.
func (w *Split) SetSplit(f float32) {
	f = min(1, max(0, f))
	if len(w.Kids) > 0 {
		w.Kids[0].SetWeight(f)
	}

	if len(w.Kids) > 1 {
		w.Kids[1].SetWeight(1 - f)
	}
}

// Measure excludes collapsed panes and their gap.
func (w *Split) Measure(rd *rasm.Renderer) (float32, float32) {
	if len(w.Kids) != 2 || w.Kids[0].Weight > 0 && w.Kids[1].Weight > 0 {
		return w.Row.Measure(rd)
	}

	other := w.Kids[0]
	if other.Weight <= 0 {
		other = w.Kids[1]
	}

	p := 2 * w.Inset(rd)
	if !other.Visible() {
		return p, p
	}

	width, height := rasm.Natural(other, rd)

	return width + p, height + p
}

// Arrange gives a zero-weight pane zero width instead of its natural row width.
func (w *Split) Arrange(rd *rasm.Renderer) {
	if len(w.Kids) != 2 || w.Kids[0].Weight > 0 && w.Kids[1].Weight > 0 {
		w.Row.Arrange(rd)

		return
	}

	p, r := w.Inset(rd), w.LayoutRect
	width, height := max(0, r.W()-2*p), max(0, r.H()-2*p)
	left := width * w.Factor()

	for i, kid := range w.Kids {
		kid.Corners = w.Corners
		if i == 0 {
			rasm.Arrange(kid, r.Xmin+p, r.Ymin+p, left, height, rd)
		} else {
			rasm.Arrange(kid, r.Xmin+p+left, r.Ymin+p, width-left, height, rd)
		}
	}
}
