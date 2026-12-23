// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
)

// RowCount sizes a viewport in rows.
type RowCount struct {
	component
	Rows int
}

// SetRows sets the requested row count.
func (v *RowCount) SetRows(r int) {
	n := v.owner
	n.Stale()

	v.Rows = r

	n.Relayout()
}

func (v *RowCount) attachTo(n *Base) {
	v.owner = n
	v.Rows = cmp.Or(v.Rows, 5)
}
