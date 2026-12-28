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
}

// New lays out children with options.
func New(o Opt, children ...rasm.Widget) *Row {
	w := &Row{}
	w.InitFor(
		w,
		flex.Opt{Opt: o.Opt, Gap: o.Spacing, Join: o.Align, Items: o.Items, DefaultItem: flex.Portion(1)},
		children,
	)

	w.Padding = o.Padding

	return w
}

// WidgetInfo returns the row widget's class metadata.
func (*Row) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "row"}
}
