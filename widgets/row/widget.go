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
	fixed []rasm.Widget
}

// Init binds the row at its final address.
func (w *Row) Init() {
	if w.Widget() != nil {
		return
	}

	w.DefaultItem = flex.Portion(1)
	w.InitFor(w)
}

// InitFixed binds permanent children in the supplied order instead of using Content.
func (w *Row) InitFixed(children ...rasm.Widget) {
	if w.Widget() != nil {
		return
	}

	w.fixed = append([]rasm.Widget{}, children...)
	w.Init()
}

// ChildCount returns the number of fixed or dynamic children.
func (w *Row) ChildCount() int {
	if w.fixed == nil {
		return w.Base.ChildCount()
	}

	return len(w.fixed)
}

// Child returns the widget at i or nil outside the row.
func (w *Row) Child(i int) rasm.Widget {
	if w.fixed == nil {
		return w.Base.Child(i)
	}

	if i < 0 || i >= len(w.fixed) {
		return nil
	}

	return w.fixed[i]
}

// WidgetInfo returns the row widget's class metadata.
func (*Row) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "row"}
}
