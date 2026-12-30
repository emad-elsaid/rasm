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
	Flags      WidgetFlags
	A11yRole   int // a11y.Role*
	Cursor     int // hover cursor
	DragCursor int // while dragged (CursorNone = continuous grab)
	AnimTime   time.Duration
}

// WidgetFlags select input, accessibility and drawing policies.
type WidgetFlags uint32

// Widget policies are independent of the methods a widget implements.
const (
	FlagInteractive    WidgetFlags = 1 << iota // accept hits within the widget
	FlagExtraButtons                           // route middle and right presses to this widget
	FlagTouchPress                             // press immediately instead of waiting for a tap
	FlagTouchRightEdge                         // press immediately in the rightmost unit
	FlagBoundedTree                            // DrawTree stays inside the subtree and declared overhang
	FlagTextInput                              // focus starts a single-line edit
	FlagMultilineInput                         // focus enters a multiline editor
	FlagTabStop                                // participate in keyboard focus traversal
	FlagPopupOwner                             // advertise an expandable popup to accessibility clients
	FlagPreciseWheel                           // receive fractional wheel notches on both axes
	FlagPointerGrab                            // receive all motion and extra buttons during capture
)

// Has reports whether any requested flag is set.
func (m *Metadata) Has(want WidgetFlags) bool {
	return m != nil && m.Flags&want != 0
}

// SetDecorative leaves the accessible name to the owning control.
func (m *Metadata) SetDecorative() {
	m.A11yRole = a11y.RoleGeneric
}
