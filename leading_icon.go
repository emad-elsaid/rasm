// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"github.com/emad-elsaid/rasm/icons"
)

// LeadingIcon draws an icon alongside text.
type LeadingIcon struct {
	component
	Icon icons.Icon
}

// SetIcon selects the normal icon for the widget.
func (v *LeadingIcon) SetIcon(id icons.Icon) {
	n := v.owner
	n.Stale()

	v.Icon = id

	n.Relayout()
	n.Invalidate()
}
