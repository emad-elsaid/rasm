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

// Init binds a standalone column in place.
func (w *Column) Init() {
	w.InitFor(w)
}

// InitFor binds the vertical layout and any components to the widget embedding this column.
func (w *Column) InitFor(owner rasm.Widget, parts ...rasm.Component) {
	if w.Widget() != nil {
		return
	}

	w.Direction = flex.Column
	w.Flex.InitFor(owner, parts...)
}

// WidgetInfo returns the column widget's class metadata.
func (*Column) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "column"}
}
