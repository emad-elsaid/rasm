// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Opt is the property set every component shares.
type Opt struct {
	Desc     string // tooltip (Rasm's description)
	Disabled bool   // start disabled
	Hidden   bool   // start hidden

	// Events forwards raw press/release/motion/key/wheel/gesture events.
	Events bool
	// ViewEvents reports scroll position changes (Tk's yscrollcommand).
	ViewEvents bool
}

// Apply applies the shared options on n.
func (o Opt) Apply(w Widget) {
	n := BaseOf(w)
	if o.Desc != "" {
		n.SetDescription(o.Desc)
	}

	if o.Disabled {
		n.SetEnabled(false)
	}

	if o.Hidden {
		n.SetVisible(false)
	}

	if o.Events {
		n.SetEvents(true)
	}

	if o.ViewEvents {
		n.SetViewEvents(true)
	}
}
