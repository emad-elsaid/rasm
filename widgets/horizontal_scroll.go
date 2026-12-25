// SPDX-License-Identifier: GPL-3.0-or-later

package widgets

import (
	"github.com/emad-elsaid/rasm"
)

// HorizontalScroll stores a horizontal offset in pixels.
type HorizontalScroll struct {
	rasm.Binding
	ScrollX int
}

// SetScrollX sets the horizontal scroll offset in pixels.
func (v *HorizontalScroll) SetScrollX(px int) {
	n := v.OwnerBase()
	n.Stale()

	v.ScrollX = px

	n.Relayout()
	n.Invalidate()
}
