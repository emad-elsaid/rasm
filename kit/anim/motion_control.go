//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

// Controls.

// Play starts forward playback from the current position.
func (m *Motion) Play() {
	if m == nil || m.killed {
		return
	}
	ensurePlaced(m)
	reanchor(m)
	m.paused = false
	m.reversed = false
	wake(m)
}

// Pause suspends playback at the current position.
func (m *Motion) Pause() {
	if m != nil && !m.paused {
		reanchor(m)
		m.paused = true
	}
}

// Resume continues paused playback in its previous direction.
func (m *Motion) Resume() {
	if m != nil && m.paused && !m.killed {
		ensurePlaced(m)
		m.anchorParent = parentTime(m)
		m.paused = false
		wake(m)
	}
}

// Reverse switches direction and starts playback.
func (m *Motion) Reverse() {
	if m == nil || m.killed {
		return
	}
	ensurePlaced(m)
	reanchor(m)
	m.reversed = !m.reversed
	m.paused = false
	wake(m)
}

// Seek renders at the given time in seconds, clamped to the motion, and rejects nonfinite times.
func (m *Motion) Seek(time float64) bool {
	if !isFinite64(time) {
		return false
	}
	if m == nil || m.killed {
		return true
	}
	ensurePlaced(m)
	m.anchorParent = parentTime(m)
	m.anchorLocal = clampD(time, 0.0, m.TotalDuration())
	renderMotion(m, m.anchorLocal, true)

	return true
}

// Restart starts forward playback from time zero.
func (m *Motion) Restart() {
	if m == nil || m.killed {
		return
	}
	m.started = false
	m.reversed = false
	m.paused = false
	m.Seek(0.0)
	wake(m)
}

// SetProgress seeks within the current iteration using a fraction clamped to [0, 1].
func (m *Motion) SetProgress(progress float64) bool {
	if !isFinite64(progress) {
		return false
	}
	if m != nil {
		iter := m.iteration
		it := clampD(progress, 0.0, 1.0) * m.dur
		if m.yoyo && iter&1 != 0 {
			it = m.dur - it
		}
		m.Seek(float64(iter)*(m.dur+m.rdelay) + it)
	}

	return true
}

// SetTotalProgress seeks across all repeats, or one iteration for endless playback.
func (m *Motion) SetTotalProgress(progress float64) bool {
	if !isFinite64(progress) {
		return false
	}
	if m != nil {
		total := m.TotalDuration()
		span := total
		if total >= never {
			span = m.dur
		}
		m.Seek(clampD(progress, 0.0, 1.0) * span)
	}

	return true
}

// SetTimeScale applies a positive playback multiplier and rejects nonfinite values.
func (m *Motion) SetTimeScale(scale float64) bool {
	if !isFinite64(scale) {
		return false
	}
	if m != nil && scale > 0.0 {
		reanchor(m)
		m.ts = min(scale, 1e300)
		if m.parent != nil && m.parent.timeline {
			timelineMeasure(m.parent)
		}
	}

	return true
}

// Complete pauses at the end, or after one iteration for endless playback.
func (m *Motion) Complete() {
	if m != nil && !m.killed {
		total := m.TotalDuration()
		if total >= never {
			m.Seek(m.dur)
		} else {
			m.Seek(total)
		}
		m.paused = true
	}
}

// Kill stops the motion and its children in place and detaches them from their timelines.
func (m *Motion) Kill() {
	if m == nil || m.killed {
		return
	}

	m.killed = true
	for i := range m.tracks {
		if !m.tracks[i].killed {
			driverDrop(m, i)
			m.tracks[i].killed = true
		}
	}
	// next first: killing a child detaches it
	for c := m.first; c != nil; {
		next := c.next
		c.Kill()
		c = next
	}
	if m.timeline {
		timelineMeasure(m) // once: its children left without measuring
	}
	detach(m)
}

// Active reports whether the motion is playing within its scheduled interval.
func (m *Motion) Active() bool {
	if m == nil || m.parent == nil || m.paused || m.killed {
		return false
	}
	t := localAt(m, parentTime(m))

	return t >= 0.0 && t < m.TotalDuration()
}

// Paused reports whether playback is suspended.
func (m *Motion) Paused() bool {
	return m != nil && m.paused
}

// Reversed reports whether playback runs backward.
func (m *Motion) Reversed() bool {
	return m != nil && m.reversed
}

// TotalTime returns the playhead position in seconds including repeats.
func (m *Motion) TotalTime() float64 {
	if m == nil {
		return 0.0
	}

	return m.t
}

// Time returns the playhead position within the current iteration in seconds.
func (m *Motion) Time() float64 {
	if m == nil {
		return 0.0
	}
	it, _ := m.iterationTime(m.t)

	return it
}

// Progress returns the fraction of the current iteration, or one for zero duration.
func (m *Motion) Progress() float64 {
	if m != nil && m.dur > 0.0 {
		return m.Time() / m.dur
	}

	return 1.0
}

// TimeScale returns the playback speed multiplier.
func (m *Motion) TimeScale() float64 {
	if m == nil {
		return 1.0
	}

	return m.ts
}

// Velocity returns the property's current rate of change in units per second.
func (m *Motion) Velocity(prop int) float32 {
	if m == nil || m.timeline {
		return 0.0
	}

	for i := range m.tracks {
		t := &m.tracks[i]
		if t.prop != prop || t.killed || !m.resolved {
			continue
		}
		it, _ := m.iterationTime(m.t)
		if m.kind != MotionTweenKind && t.n == 1 {
			_, vel := t.ph.eval(it)

			return vel
		}
		// a keyframed value: its slope at this time
		h := 1.0 / 240.0
		a := max(0.0, it-h)
		b := min(m.dur, it+h)
		if b <= a || m.dur <= 0.0 {
			return 0.0
		}
		va := t.eval(m, a, a/m.dur)
		vb := t.eval(m, b, b/m.dur)

		return float32((float64(vb[0]) - float64(va[0])) / (b - a) * m.ts)
	}

	return 0.0
}
