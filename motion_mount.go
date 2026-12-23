// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"github.com/emad-elsaid/rasm/anim"
)

// Widget targets use high IDs to stay clear of anim's sequentially interned properties.
const (
	PropFactor = 1<<30 + iota
	PropWeight
)

// mountMotion starts the node's Initial/Animate tween on the toolkit clock.
func mountMotion(n *Base, m *Motion) {
	if n == nil || m == nil {
		return
	}

	if len(m.Initial) == 0 && len(m.Animate) == 0 {
		return
	}

	vars := anim.DefaultMotionVars()

	var tracks []anim.Track

	// Initial-only tracks hold their value from the first tick.
	for prop, v := range m.Initial {
		if _, animating := m.Animate[prop]; !animating {
			if tr, _, ok := motionTrack(prop, v, v); ok && AnimNodeHas(n, prop, tr.N) {
				tracks = append(tracks, tr)
			}
		}
	}

	nkeys := 1

	for prop, to := range m.Animate {
		tr, keys, ok := motionTrack(prop, m.Initial[prop], to)
		if !ok || !AnimNodeHas(n, prop, tr.N) {
			continue
		}

		tracks = append(tracks, tr)
		nkeys = max(nkeys, keys)
	}

	if len(tracks) == 0 {
		return
	}

	anim.ApplyTransition(&vars, tracks, m.Transition, nkeys)
	anim.Tween(n, tracks, &vars).Release()
}

func motionTrack(prop int, from, to any) (anim.Track, int, bool) {
	if c, ok := from.(Color); ok {
		from = [4]float32(c)
	}

	if c, ok := to.(Color); ok {
		to = [4]float32(c)
	}

	return anim.ParseTrack(prop, from, to)
}
