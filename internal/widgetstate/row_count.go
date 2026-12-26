// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"cmp"

	"github.com/emad-elsaid/rasm"
)

// RowCount sizes a viewport in rows.
type RowCount struct {
	rasm.Binding
	Rows int
}

// SetRows sets the requested row count.
func (v *RowCount) SetRows(r int) {
	n := v.OwnerBase()
	n.Stale()

	v.Rows = r

	n.Relayout()
}

// AttachTo initializes the component when its owner is constructed.
func (v *RowCount) AttachTo(n *rasm.Base) {
	v.Binding.AttachTo(n)

	v.Rows = cmp.Or(v.Rows, 5)
}
