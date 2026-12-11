//go:build !noanim

// Motion playback controls (port of anim/motion.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package anim

// Controls.

// MotionPlay is BK_motion_play.
func MotionPlay(m *Motion) {
	if m == nil || m.killed {
		return
	}
	ensurePlaced(m)
	reanchor(m)
	m.paused = false
	m.reversed = false
	wake(m)
}

// MotionPause is BK_motion_pause.
func MotionPause(m *Motion) {
	if m != nil && !m.paused {
		reanchor(m)
		m.paused = true
	}
}

// MotionResume is BK_motion_resume.
func MotionResume(m *Motion) {
	if m != nil && m.paused && !m.killed {
		ensurePlaced(m)
		m.anchorParent = parentTime(m)
		m.paused = false
		wake(m)
	}
}

// MotionReverse is BK_motion_reverse.
func MotionReverse(m *Motion) {
	if m == nil || m.killed {
		return
	}
	ensurePlaced(m)
	reanchor(m)
	m.reversed = !m.reversed
	m.paused = false
	wake(m)
}

// MotionSeek is BK_motion_seek.
func MotionSeek(m *Motion, time float64) bool {
	if !isFinite64(time) {
		return false
	}
	if m == nil || m.killed {
		return true
	}
	ensurePlaced(m)
	m.anchorParent = parentTime(m)
	m.anchorLocal = clampD(time, 0.0, MotionTotalDuration(m))
	renderMotion(m, m.anchorLocal, true)
	return true
}

// MotionRestart is BK_motion_restart.
func MotionRestart(m *Motion) {
	if m == nil || m.killed {
		return
	}
	m.started = false
	m.reversed = false
	m.paused = false
	MotionSeek(m, 0.0)
	wake(m)
}

// MotionSetProgress is BK_motion_set_progress: progress of one iteration.
func MotionSetProgress(m *Motion, progress float64) bool {
	if !isFinite64(progress) {
		return false
	}
	if m != nil {
		iter := m.iteration
		it := clampD(progress, 0.0, 1.0) * m.dur
		if m.yoyo && iter&1 != 0 {
			it = m.dur - it
		}
		MotionSeek(m, float64(iter)*(m.dur+m.rdelay)+it)
	}
	return true
}

// MotionSetTotalProgress is BK_motion_set_total_progress.
func MotionSetTotalProgress(m *Motion, progress float64) bool {
	if !isFinite64(progress) {
		return false
	}
	if m != nil {
		total := MotionTotalDuration(m)
		span := total
		if total >= never {
			span = m.dur
		}
		MotionSeek(m, clampD(progress, 0.0, 1.0)*span)
	}
	return true
}

// MotionSetTimeScale is BK_motion_set_time_scale.
func MotionSetTimeScale(m *Motion, scale float64) bool {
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

// MotionComplete is BK_motion_complete: to its end now.
func MotionComplete(m *Motion) {
	if m != nil && !m.killed {
		total := MotionTotalDuration(m)
		if total >= never {
			MotionSeek(m, m.dur)
		} else {
			MotionSeek(m, total)
		}
		m.paused = true
	}
}

// MotionKill is BK_motion_kill: stopped where it is, out of its timeline.
func MotionKill(m *Motion) {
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
		MotionKill(c)
		c = next
	}
	if m.timeline {
		timelineMeasure(m) // once: its children left without measuring
	}
	detach(m)
}

// MotionIsActive is BK_motion_is_active.
func MotionIsActive(m *Motion) bool {
	if m == nil || m.parent == nil || m.paused || m.killed {
		return false
	}
	t := localAt(m, parentTime(m))
	return t >= 0.0 && t < MotionTotalDuration(m)
}

// MotionPaused is BK_motion_paused.
func MotionPaused(m *Motion) bool { return m != nil && m.paused }

// MotionReversed is BK_motion_reversed.
func MotionReversed(m *Motion) bool { return m != nil && m.reversed }

// MotionTotalTime is BK_motion_total_time.
func MotionTotalTime(m *Motion) float64 {
	if m == nil {
		return 0.0
	}
	return m.t
}

// MotionTime is BK_motion_time: the motion's own time, without repeats.
func MotionTime(m *Motion) float64 {
	if m == nil {
		return 0.0
	}
	var iter int
	return iterationTime(m, m.t, &iter)
}

// MotionProgress is BK_motion_progress.
func MotionProgress(m *Motion) float64 {
	if m != nil && m.dur > 0.0 {
		return MotionTime(m) / m.dur
	}
	return 1.0
}

// MotionTimeScale is BK_motion_time_scale.
func MotionTimeScale(m *Motion) float64 {
	if m == nil {
		return 1.0
	}
	return m.ts
}

// MotionVelocity is BK_motion_velocity: a property's velocity now (units per second).
func MotionVelocity(m *Motion, prop int) float32 {
	if m == nil || m.timeline {
		return 0.0
	}
	for i := range m.tracks {
		t := &m.tracks[i]
		if t.prop != prop || t.killed || !m.resolved {
			continue
		}
		var iter int
		it := iterationTime(m, m.t, &iter)
		if m.kind != MotionTweenKind && t.n == 1 {
			var pos, vel float32
			physicsEval(t.ph, it, &pos, &vel)
			return vel
		}
		// a keyframed value: its slope at this time
		h := 1.0 / 240.0
		a := max(0.0, it-h)
		b := min(m.dur, it+h)
		if b <= a || m.dur <= 0.0 {
			return 0.0
		}
		var va, vb [4]float32
		trackEval(m, t, a, a/m.dur, &va)
		trackEval(m, t, b, b/m.dur, &vb)
		return float32((float64(vb[0]) - float64(va[0])) / (b - a) * m.ts)
	}
	return 0.0
}
