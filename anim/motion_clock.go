//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"time"
)

// Tick advances only this player's motions and reports whether another frame is needed.
func (p *Player) Tick(now time.Duration) bool {
	if (p.ticked && now == p.lastNow) || p.inTick {
		return p.Active() // the same time or a callback of this very tick
	}

	p.advanceClock(now)

	r := p.root
	if r == nil {
		return false // nothing was ever started: nothing to keep
	}

	r.t = p.rootTime
	r.itTime = p.rootTime

	p.inTick = true
	for i := 0; i < len(p.run); {
		c := p.run[i]
		if c.suspendHidden(p.rootTime) {
			i++

			continue
		}

		c.Retain()
		renderMotion(c, localAt(c, p.rootTime), false)

		// Release completed motions from the root timeline.
		if !c.paused && c.parent == r && c.atEnd(localAt(c, p.rootTime)) {
			detach(c) // the last one takes its place: look at index i again
		}

		if i < len(p.run) && p.run[i] == c {
			i++
		}

		c.Release()
	}

	p.inTick = false
	if len(p.run) == 0 && p.root == r { // all done
		p.root = nil

		r.Release()

		return false
	}

	return p.Active()
}

// Active reports whether this player needs another frame.
func (p *Player) Active() bool {
	return p.ActiveFor(nil)
}

// ActiveFor reports whether a visible target matches accept; nil accepts all targets.
func (p *Player) ActiveFor(accept func(Target) bool) bool {
	for _, m := range p.run {
		if !m.visible(nil) {
			// Layout may hide the last target after Tick, just before the host sleeps.
			m.suspended = true

			continue
		}

		if !m.paused && (accept == nil || m.visible(accept)) {
			return true
		}
	}

	return false
}

func (m *Motion) visible(accept func(Target) bool) bool {
	if m.first == nil {
		if target, ok := m.obj.(interface{ AnimationVisible() bool }); ok && !target.AnimationVisible() {
			return false
		}

		return accept == nil || accept(m.obj)
	}

	for child := m.first; child != nil; child = child.next {
		if child.visible(accept) {
			return true
		}
	}

	return false
}

// Shift the anchor through the first tick after waking to exclude time spent asleep.
func (m *Motion) suspendHidden(now time.Duration) bool {
	hidden := !m.visible(nil)
	if hidden || m.suspended {
		m.anchorParent = addTime(m.anchorParent, now-m.lastTick)
	}

	m.lastTick = now
	m.suspended = hidden

	return hidden
}

// SetClock installs a function that returns the current time.
func (p *Player) SetClock(now func() time.Duration) {
	p.clock = now
}

// SetHostClock selects whether the host drives animation ticks.
func (p *Player) SetHostClock(on bool) {
	p.hostClock = on
}

// HostClock reports whether the host drives animation ticks.
func (p *Player) HostClock() bool {
	return p.hostClock
}

// SetTimeScale sets the player playback multiplier, ignoring nonpositive values.
func (p *Player) SetTimeScale(scale float64) {
	if scale > 0.0 {
		p.timeScale = scale
	}
}

// SetLagSmoothing substitutes adjusted for gaps above threshold; nonpositive thresholds disable it.
func (p *Player) SetLagSmoothing(threshold, adjusted time.Duration) {
	if threshold > 0 {
		p.lagThreshold = threshold
	} else {
		p.lagThreshold = never
	}

	p.lagAdjusted = max(0, adjusted)
}

// SetWake installs the callback that requests a frame when playback starts or resumes.
func (p *Player) SetWake(wake func()) {
	p.wake = wake
}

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

// Adopt moves a detached player's timelines to this clock, preserving elapsed time.
func (p *Player) Adopt(src *Player) {
	if src == nil || p == src {
		return
	}

	for _, m := range src.run {
		m.anchorParent = addTime(p.rootTime, m.anchorParent-src.rootTime)
		m.lastTick = p.rootTime
		linkChild(p.animRoot(), m)
	}

	for m := range src.live {
		m.player = p
		m.stamp = 0
		p.live[m] = struct{}{}
	}

	for obj, incoming := range src.objs {
		if existing := p.objs[obj]; existing != nil {
			tail := incoming.head
			for tail.onext != nil {
				tail = tail.onext
			}

			tail.onext = existing.head
			existing.head.oprev = tail
		}

		p.objs[obj] = incoming
	}

	var interrupted []*Motion

	for key, next := range src.drivers {
		if old := p.drivers[key]; old != nil {
			old.m.tracks[old.track].killed = true
			old.m.Retain()

			interrupted = append(interrupted, old.m)
		}

		p.drivers[key] = next
	}

	src.run = nil
	clear(src.live)
	clear(src.objs)
	clear(src.drivers)
	src.root.Release()

	src.root = nil

	for _, m := range interrupted {
		if !m.killed {
			motionEmit(m, EvMotionInterrupt)
		}

		m.Release()
	}
}

// Reset stops playback and invalidates retained handles, including completed timelines.
func (p *Player) Reset() {
	if p.root != nil {
		for len(p.run) > 0 { // every one leaves, killed or not
			m := p.run[len(p.run)-1]
			m.Retain()
			m.Kill()

			if m.parent == p.root {
				detach(m)
			}

			m.Release()
		}

		p.root.Release()

		p.root = nil
	}

	p.run = nil
	for m := range p.live {
		m.killed = true
		m.oprev, m.onext = nil, nil
		m.olinked = false
	}

	clear(p.live)
	clear(p.drivers)
	clear(p.objs)

	p.rootTime, p.lastNow = 0, 0
	p.fraction = 0
	p.ticked = false
	p.inTick = false
}

func (p *Player) stopTracks(obj Target, prop int) {
	e := p.objs[obj]

	if e == nil {
		return
	}

	// Cleanup callbacks may unlink other motions on this target.
	var pending []*Motion

	for c := e.head; c != nil; c = c.onext {
		c.Retain()

		pending = append(pending, c)
	}

	for _, c := range pending {
		killTween(c, obj, prop)
		c.Release()
	}
}

func (p *Player) advanceClock(now time.Duration) {
	var dt time.Duration

	if p.ticked {
		dt = now - p.lastNow
		if now <= p.lastNow {
			dt = 0
		} else if dt < 0 {
			dt = never
		}
	}

	if dt > p.lagThreshold {
		dt = p.lagAdjusted // Smooth stalls to avoid a jump in playback.
	}

	p.lastNow = now
	p.ticked = true

	if dt > 0 && p.timeScale != 1 {
		ns := float64(dt)*p.timeScale + p.fraction
		if ns >= float64(never) {
			p.rootTime = never

			return
		}

		whole := math.Round(ns)

		p.fraction = ns - whole
		dt = time.Duration(whole)
	}

	p.rootTime = addTime(p.rootTime, dt)
}
