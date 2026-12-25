// SPDX-License-Identifier: GPL-3.0-or-later

package widgets

import (
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// IconItems stores per-item icons for widgets that present icon-bearing items.
type IconItems struct {
	rasm.Binding
	ItemIcons []icons.Icon
}

// ItemIconAt returns the zero icon for an invalid index.
func (i *IconItems) ItemIconAt(index int) icons.Icon {
	if index < 0 || index >= len(i.ItemIcons) {
		return icons.Icon{}
	}

	return i.ItemIcons[index]
}

// SetIcons copies icons in item order.
func (v *IconItems) SetIcons(value []icons.Icon) {
	n := v.OwnerBase()
	n.Stale()

	v.ItemIcons = slices.Clone(value)

	if c, ok := n.Widget.(IconObserver); ok {
		c.IconsChanged()
	}

	n.Relayout()
	n.Invalidate()
}

// IconObserver refreshes widget state after an icon list changes.
type IconObserver interface {
	IconsChanged()
}

// ItemIconProvider supplies optional row icons.
type ItemIconProvider interface {
	ItemIconAt(index int) icons.Icon
}
