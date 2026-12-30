// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

type notify struct {
	node *Base
	kind int
}

// ViewUnits returns the offset, visible count and total in widget units on axis 0 (vertical) or 1 (horizontal).
func ViewUnits(w Widget, axis int) (first, visible, total int) {
	if c, ok := BaseOf(w).widget.(ViewProvider); ok {
		first, visible, total = c.View(axis)
	}

	total = max(1, total)

	return first, scalar.Clamp(visible, 1, total), total
}

// ViewFractions returns the visible range as fractions clamped to [0, 1].
func ViewFractions(w Widget, axis int) (first, last float32) {
	f, vis, total := ViewUnits(w, axis)

	first = scalar.Clamp(float32(f)/float32(total), 0, 1)
	last = scalar.Clamp(float32(f+vis)/float32(total), 0, 1)

	return first, last
}

// ViewMoveTo rounds a fraction of the total to the nearest unit and clamps the view to its bounds.
func ViewMoveTo(w Widget, axis int, fraction float64) {
	n := BaseOf(w)
	n.Stale()

	_, _, total := ViewUnits(n, axis)
	viewSetFirst(n, axis, int(math.Floor(fraction*float64(total)+0.5)))
}

// ViewScroll moves the view by a signed number of widget units.
func ViewScroll(w Widget, axis, units int) {
	n := BaseOf(w)
	n.Stale()

	first, _, _ := ViewUnits(n, axis)
	viewSetFirst(n, axis, first+units)
}

func viewSetFirst(n *Base, axis, first int) {
	cur, vis, total := ViewUnits(n, axis)

	first = scalar.Clamp(first, 0, total-vis)

	if c, ok := n.widget.(ViewSetter); ok && first != cur {
		c.SetView(axis, first)
		n.Invalidate()
	}
}

func appendNotifications(out []notify, n *Base, pending *bool, ready bool) []notify {
	if n.configured && ready {
		n.configured = false
		out = append(out, notify{n, EvConfigure})
	}

	if n.ViewEvents || n.configured {
		*pending = true
	}

	if !n.ViewEvents {
		n.viewSeen = nil
	} else if ready {
		f0, l0 := ViewFractions(n, 0)
		f1, l1 := ViewFractions(n, 1)
		seen := [4]float32{f0, l0, f1, l1}

		if n.viewSeen == nil {
			n.viewSeen = new([4]float32)
		}

		if seen != *n.viewSeen {
			*n.viewSeen = seen
			out = append(out, notify{n, EvView})
		}
	}

	for _, k := range n.ChildBases() {
		out = appendNotifications(out, k, pending, ready)
	}

	return out
}
