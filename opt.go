// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Opt is the property set every component shares.
type Opt struct {
	Desc     string  // tooltip (Rasm's description)
	Weight   float64 // row share; 0 keeps the toolkit default of 1
	Fixed    bool    // natural width in a row (weight 0)
	Fill     bool    // grow into the spare height of a column
	Disabled bool    // start disabled
	Hidden   bool    // start hidden

	// Events forwards raw press/release/motion/key/wheel/gesture events.
	Events bool
	// ViewEvents reports scroll position changes (Tk's yscrollcommand).
	ViewEvents bool

	// Motion settings take effect at construction and remain available through MotionOf.
	Initial    map[int]any
	Animate    map[int]any
	Transition map[string]any // Use time.Duration for delays and durations.
}

// Apply mounts the shared options and motion props on n.
func (o Opt) Apply(w Widget) {
	n := BaseOf(w)
	if o.Desc != "" {
		n.SetDescription(o.Desc)
	}

	if o.Fixed {
		n.SetWeight(float32(0))
	} else if o.Weight != 0 {
		n.SetWeight(float32(o.Weight))
	}

	if o.Fill {
		n.SetFill(true)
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

	if o.Initial != nil || o.Animate != nil || o.Transition != nil {
		m := &Motion{Initial: o.Initial, Animate: o.Animate, Transition: o.Transition}
		setMotion(n, m)
		mountMotion(n, m)
	}
}
