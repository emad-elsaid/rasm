// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// SelectedIndex returns the active page index.
func (v *Selection) SelectedIndex() int {
	return v.Current
}

// SetCurrent selects the active item by index.
func (v *Selection) SetCurrent(i int) {
	n := v.owner
	n.Stale()

	v.Current = i

	n.Relayout()
	n.Invalidate()
}

// Selection tracks the active page of a tab or sidebar.
type Selection struct {
	component
	Current int
}
