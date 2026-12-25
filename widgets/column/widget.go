// SPDX-License-Identifier: GPL-3.0-or-later

// Package column stacks children vertically.
package column

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Column stacks visible children vertically.
type Column struct {
	flex.Flex
	tooltip.Support
}

// New stacks children with options.
func New(o Opt, children ...rasm.Widget) *Column {
	w := &Column{}
	w.SetTooltip(o.Tooltip)
	w.Init(w, flex.Opt{Opt: o.Opt, Gap: o.Spacing, Join: o.Align, Items: o.Items, Direction: flex.Column}, children)

	w.Padding = o.Padding

	return w
}

// WidgetInfo returns the column widget's class metadata.
func (*Column) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "column"}
}
