// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"slices"

	"github.com/emad-elsaid/rasm/icons"
)

// IconItems stores per-item icons for widgets that present icon-bearing items.
type IconItems struct {
	component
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
	n := v.owner
	n.Stale()

	v.ItemIcons = slices.Clone(value)

	if c, ok := n.Widget.(IconObserver); ok {
		c.IconsChanged()
	}

	n.Relayout()
	n.Invalidate()
}
