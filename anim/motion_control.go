// SPDX-License-Identifier: GPL-3.0-or-later

package anim

func wake(m *Motion) {
	if m.player.wake != nil && !m.paused {
		m.player.wake()
	}
}
