//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

func wake(m *Motion) {
	if m.player.wake != nil && !m.paused {
		m.player.wake()
	}
}

// killTween stops tween c's tracks of obj (prop < 0: all); a tween left with none stops.
func killTween(c *Motion, obj Target, prop int) {
	if c.obj != obj {
		return
	}

	remaining := false

	for i := range c.tracks {
		t := &c.tracks[i]
		if !t.killed && (prop < 0 || t.prop == prop) {
			driverDrop(c, i)

			t.killed = true
		}

		remaining = remaining || !t.killed
	}

	if !remaining {
		c.Kill()
	}
}
