// SPDX-License-Identifier: GPL-3.0-or-later

// Package column stacks children vertically.
package column

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
)

// Column stacks visible children vertically.
type Column struct {
	flex.Flex
}

// New stacks children with options.
func New(o Opt, children ...rasm.Widget) *Column {
	w := &Column{Padding: o.Padding}
	layout := flex.Opt{Opt: o.Opt, Gap: o.Spacing, Join: o.Align, Items: o.Items, Direction: flex.Column}
	w.Layout.InitFor(w, layout, children)

	return w
}

// Init binds a standalone column in place; zero Spacing means no gap.
func (w *Column) Init() {
	w.InitFor(w)
}

// InitFor binds the vertical layout and any components to the widget embedding this column.
func (w *Column) InitFor(owner rasm.Widget, parts ...rasm.Component) {
	if w.Widget() != nil {
		return
	}

	w.Layout.InitFor(owner, flex.Opt{Direction: flex.Column, Gap: &w.Spacing, Join: w.Align}, nil, parts...)
}

// WidgetInfo returns the column widget's class metadata.
func (*Column) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "column"}
}
