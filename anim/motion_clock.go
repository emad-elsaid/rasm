//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"maps"
	"math"
	"sync/atomic"
	"time"
)

// shared: reduced motion is a process-wide accessibility preference.
var reduced atomic.Bool

// Tick advances motions to now and reports whether playback remains active.
func Tick(now time.Duration) bool {
	return standalone.Tick(now)
}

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

// Active reports whether the standalone timeline needs another frame.
func Active() bool {
	return standalone.Active()
}

// Active reports whether this player needs another frame.
func (p *Player) Active() bool {
	return p.activeFor(nil)
}

// ActiveFor reports whether any visible playback targets match accept; nil accepts all targets.
func ActiveFor(accept func(Target) bool) bool {
	return standalone.activeFor(accept)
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
func SetClock(now func() time.Duration) {
	standalone.SetClock(now)
}

// SetClock installs a function that returns the current time.
func (p *Player) SetClock(now func() time.Duration) {
	p.clock = now
}

// SetHostClock selects whether the host drives animation ticks.
func SetHostClock(on bool) {
	standalone.SetHostClock(on)
}

// SetHostClock selects whether the host drives animation ticks.
func (p *Player) SetHostClock(on bool) {
	p.hostClock = on
}

// HostClock reports whether the host drives animation ticks.
func HostClock() bool {
	return standalone.HostClock()
}

// HostClock reports whether the host drives animation ticks.
func (p *Player) HostClock() bool {
	return p.hostClock
}

// SetReducedMotion sets the global preference for reduced motion.
func SetReducedMotion(on bool) {
	reduced.Store(on)
}

// ReducedMotion reports whether reduced motion is requested.
func ReducedMotion() bool {
	return reduced.Load()
}

// SetTimeScale sets the standalone playback multiplier, ignoring nonpositive values.
func SetTimeScale(scale float64) {
	standalone.SetTimeScale(scale)
}

// SetTimeScale sets the player playback multiplier, ignoring nonpositive values.
func (p *Player) SetTimeScale(scale float64) {
	if scale > 0.0 {
		p.timeScale = scale
	}
}

// SetLagSmoothing substitutes adjusted for gaps above threshold; nonpositive thresholds disable it.
func SetLagSmoothing(threshold, adjusted time.Duration) {
	standalone.SetLagSmoothing(threshold, adjusted)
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
func SetWake(wake func()) {
	standalone.SetWake(wake)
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

func targetOwner(obj Target) Target {
	if proxy, ok := obj.(interface{ AnimationTarget() Target }); ok {
		return proxy.AnimationTarget()
	}

	return obj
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

// KillTarget stops tracks for prop on obj, or all its tracks if prop is negative.
func KillTarget(obj Target, prop int) {
	obj = targetOwner(obj)
	if obj == nil {
		return
	}

	targetPlayer(obj).KillTarget(obj, prop)
}

// KillTarget stops this player's tracks even after the target has moved to another owner.
func (p *Player) KillTarget(obj Target, prop int) {
	obj = targetOwner(obj)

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

	maps.Copy(p.objs, src.objs)
	maps.Copy(p.drivers, src.drivers)

	src.run = nil
	clear(src.live)
	clear(src.objs)
	clear(src.drivers)
	src.root.Release()

	src.root = nil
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

// Exit stops playback and clears the animation pools.
func Exit() {
	standalone.Reset()
	easeExit()
	valueExit()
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

func (p *Player) activeFor(accept func(Target) bool) bool {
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
