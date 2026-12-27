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

// Init binds the row at its final address.
func (w *Row) Init() {
	if w.Widget != nil {
		return
	}

	w.DefaultItem = flex.Portion(1)
	w.Flex.InitFor(w)
}

// WidgetInfo returns the row widget's class metadata.
func (*Row) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "row"}
}
