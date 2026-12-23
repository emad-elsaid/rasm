// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
)

// HoveredIndex returns the hovered item or -1.
func (v *HoverIndex) HoveredIndex() int {
	return v.Hot
}

// HoverIndex records the hovered sub-item, with -1 meaning none.
type HoverIndex struct{ Hot int }

func (v *HoverIndex) attachTo(_ *Base) {
	v.Hot = cmp.Or(v.Hot, -1)
}
