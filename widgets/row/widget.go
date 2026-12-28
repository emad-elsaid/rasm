// SPDX-License-Identifier: GPL-3.0-or-later

// Package row shares horizontal space by child weight.
package row

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Row arranges visible children horizontally by width and weight.
type Row struct {
	flex.Flex

	fixed func(int) rasm.Widget
	count int
}

// Init binds the row at its final address.
func (w *Row) Init() {
	if w.Widget() != nil {
		return
	}

	w.DefaultItem = flex.Portion(1)
	w.InitFor(w)
}

// InitFixed reads permanent fields at indices [0, count) from their enclosing widget.
func (w *Row) InitFixed(count int, child func(int) rasm.Widget) {
	if child == nil || w.Content != nil {
		panic("row: supply a fixed child accessor instead of Content")
	}

	if w.Widget() != nil {
		if w.fixed == nil || w.count != count {
			panic("row: cannot change an initialized row's membership")
		}

		for i := range count {
			if w.fixed(i) != child(i) {
				panic("row: cannot replace a fixed child")
			}
		}

		return
	}

	w.fixed, w.count = child, count
	w.Init()
}

// ChildCount returns the number of fixed or dynamic children.
func (w *Row) ChildCount() int {
	if w.fixed == nil {
		return w.Base.ChildCount()
	}

	return w.count
}

// Child returns the widget at i or nil outside the row.
func (w *Row) Child(i int) rasm.Widget {
	if w.fixed == nil {
		return w.Base.Child(i)
	}

	if i < 0 || i >= w.count {
		return nil
	}

	return w.fixed(i)
}

// WidgetInfo returns the row widget's class metadata.
func (*Row) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "row"}
}
