// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"sync/atomic"
	"time"
)

// Player advances one owner’s timelines on its UI goroutine.
type Player struct {
	reduced      atomic.Bool
	root         *Motion
	rootTime     time.Duration
	lastNow      time.Duration
	ticked       bool
	timeScale    float64
	fraction     float64 // subnanosecond carry from scaled ticks
	lagThreshold time.Duration
	lagAdjusted  time.Duration
	hostClock    bool
	drivers      map[driverKey]*driver
	wake         func()
	run          []*Motion
	clock        func() time.Duration
	objs         map[Target]*objEntry
	live         map[*Motion]struct{} // includes completed handles that can restart
	pass         uint32
	inTick       bool
}

// NewPlayer creates an independent animation clock with default lag smoothing.
func NewPlayer() *Player {
	return &Player{
		timeScale:    1,
		lagThreshold: 500 * time.Millisecond,
		lagAdjusted:  33 * time.Millisecond,
		drivers:      make(map[driverKey]*driver),
		objs:         make(map[Target]*objEntry),
		live:         make(map[*Motion]struct{}),
	}
}

// Timeline schedules child motions and callbacks on this player.
func (p *Player) Timeline(vars *MotionVars) *Motion {
	m := p.newMotion(vars)

	m.timeline = true
	m.dur = 0

	var delay time.Duration

	if vars != nil {
		delay = vars.Delay
	}

	startNow(m, delay)

	return m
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
		if old := p.driverFind(key.obj, key.prop); old != nil {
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

// Tween animates properties of a comparable target on this player.
func (p *Player) Tween(obj Target, tracks []Track, vars *MotionVars) *Motion {
	return p.startTween(targetOwner(obj), tracks, vars)
}

// KillTarget stops this player's tracks even after a target moves to another player.
func (p *Player) KillTarget(obj Target, prop int) {
	p.stopTracks(targetOwner(obj), prop)
}

// SetReducedMotion requests reduced motion for this player's targets.
func (p *Player) SetReducedMotion(on bool) {
	p.reduced.Store(on)
}

// ReducedMotion reports whether this player requests reduced motion.
func (p *Player) ReducedMotion() bool {
	return p.reduced.Load()
}

func (p *Player) startTween(obj Target, tracks []Track, vars *MotionVars) *Motion {
	sane := DefaultMotionVars()

	if vars != nil {
		sane = *vars
	}

	v := &sane
	physicsSane(&sane)

	for i := range tracks {
		if !trackValid(&tracks[i]) {
			if v.Cleanup != nil {
				v.Cleanup()
			}

			return nil
		}
	}

	m := p.newMotion(v)

	m.obj = obj

	if obj != nil {
		objLink(m)
	}

	if target, ok := obj.(TargetLifecycle); ok {
		target.RetainAnimation()
	}

	m.initTracks(v, tracks)

	if v.Kind == MotionTweenKind {
		m.dur = saneTime(v.Duration)
	} else {
		m.dur = 0
	}

	if v.Kind != MotionTweenKind {
		resolve(m) // physics: the duration comes from the distance
	}

	delay := v.Delay
	startNow(m, delay) // A negative delay starts playback partway through.

	if v.Immediate || (m.dur == 0 && delay <= 0) {
		renderMotion(m, localAt(m, m.player.rootTime), true)
	}

	return m
}

func (p *Player) driverFind(obj Target, prop int) *driver {
	return p.drivers[driverKey{obj: obj, prop: prop}]
}

func (p *Player) objEntryFor(obj Target) *objEntry {
	if e := p.objs[obj]; e != nil {
		return e
	}

	e := &objEntry{}

	p.objs[obj] = e

	return e
}

func (p *Player) newMotion(v *MotionVars) *Motion {
	m := &Motion{player: p, refs: 1, ts: 1.0}

	p.live[m] = struct{}{}

	if v != nil {
		if v.TimeScale > 0.0 && isFinite64(v.TimeScale) {
			m.ts = v.TimeScale
		}

		m.repeat = max(-1, v.Repeat)
		m.rdelay = saneTime(v.RepeatDelay)
		m.dur = saneTime(v.Duration)
		m.yoyo = v.Yoyo
		m.paused = v.Paused
		m.reversed = v.Reversed
		m.on = v.On
		m.events = v.Events
		m.cleanup = v.Cleanup
	} else {
		m.dur = 0
	}

	return m
}

func (p *Player) animRoot() *Motion {
	if p.root == nil {
		p.root = &Motion{player: p, refs: 1, ts: 1}
		p.root.timeline = true
		p.root.repeat = -1
		p.root.t = p.rootTime
		p.root.itTime = p.rootTime
		p.root.dur = never
	}

	return p.root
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
