// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"time"
)

// Metadata describes one widget's appearance and interaction policy.
type Metadata struct {
	Name       string
	Overhang   float32 // widget units drawn outside the rect
	Flags      int     // Cls*
	Caps       Capability
	A11yRole   int // Role*
	Cursor     int // hover cursor
	DragCursor int // while dragged (CursorNone = continuous grab)
	AnimTime   time.Duration
	DragGroup  int // drag-toggle group (0 = none)
}

// Has reports whether any requested capability is set.
func (m *Metadata) Has(want Capability) bool {
	return m != nil && m.Caps&want != 0
}
