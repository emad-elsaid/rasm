// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate

import (
	"cmp"

	"github.com/emad-elsaid/rasm"
)

// HoveredIndex returns the hovered item or -1.
func (v *HoverIndex) HoveredIndex() int {
	return v.Hot
}

// HoverIndex records the hovered sub-item, with -1 meaning none.
type HoverIndex struct{ Hot int }

// AttachTo initializes the component when its owner is constructed.
func (v *HoverIndex) AttachTo(_ *rasm.Base) {
	v.Hot = cmp.Or(v.Hot, -1)
}
