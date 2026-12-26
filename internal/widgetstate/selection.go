// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"github.com/emad-elsaid/rasm"
)

// SelectedIndex returns the active page index.
func (v *Selection) SelectedIndex() int {
	return v.Current
}

// SetCurrent selects the active item by index.
func (v *Selection) SetCurrent(i int) {
	n := v.OwnerBase()
	n.Stale()

	v.Current = i

	n.Relayout()
	n.Invalidate()
}

// Selection tracks the active page of a tab or sidebar.
type Selection struct {
	rasm.Binding
	Current int
}
