// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"time"

	"github.com/emad-elsaid/rasm/a11y"
)

// Metadata describes one widget's appearance and interaction policy.
type Metadata struct {
	Name       string
	Overhang   float32 // widget units drawn outside the rect
	Flags      int     // Cls*
	Caps       Capability
	A11yRole   int // a11y.Role*
	Cursor     int // hover cursor
	DragCursor int // while dragged (CursorNone = continuous grab)
	AnimTime   time.Duration
}

// Has reports whether any requested capability is set.
func (m *Metadata) Has(want Capability) bool {
	return m != nil && m.Caps&want != 0
}

// SetDecorative leaves the accessible name to the owning control.
func (m *Metadata) SetDecorative() {
	m.A11yRole = a11y.RoleGeneric
}
