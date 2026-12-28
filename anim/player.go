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
	lastNow      time.Time
	ticked       bool
	timeScale    float64
	fraction     float64 // subnanosecond carry from scaled ticks
	lagThreshold time.Duration
	lagAdjusted  time.Duration
	hostClock    bool
	drivers      map[any]*Motion
	wake         func()
	run          []*Motion
	next         int
	clock        func() time.Time
	objs         map[any]*Motion
	owner        func(any) any
	live         map[*Motion]struct{} // includes completed handles that can restart
	pass         uint32
	inTick       bool
}

// NewPlayer creates an independent animation clock with default lag smoothing.
func NewPlayer() *Player {
	return NewPlayerWithOwners(nil)
}

// NewPlayerWithOwners uses a stable, idempotent mapping between comparable owner identities.
func NewPlayerWithOwners(resolve func(any) any) *Player {
	return &Player{
		owner:        resolve,
		timeScale:    1,
		lagThreshold: 500 * time.Millisecond,
		lagAdjusted:  33 * time.Millisecond,
		drivers:      make(map[any]*Motion),
		objs:         make(map[any]*Motion),
		live:         make(map[*Motion]struct{}),
	}
}

// For groups playback by comparable owner on this player, even if the owner moves.
func (p *Player) For(owner any) Scope {
	if p == nil {
		return Scope{}
	}

	if p.owner != nil {
		owner = p.owner(owner)
	}

	return Scope{player: p, owner: owner}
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

// Tick advances this player's motions to a timestamp and reports whether another frame is needed.
func (p *Player) Tick(now time.Time) bool {
	if (p.ticked && now.Equal(p.lastNow)) || p.inTick {
		return p.Active() // the same time or a callback of this very tick
	}

	p.advanceClock(now)

	r := p.root
	if r == nil {
		return false // nothing was ever started: nothing to keep
	}

	p.inTick = true
	for p.next < len(p.run) {
		c := p.run[p.next]
		p.next++

		if c.suspendHidden(p.rootTime) {
			continue
		}

		if c.reversed && !c.rendered && p.rootTime < c.anchorParent {
			continue
		}

		c.Retain()
		renderMotion(c, localAt(c, p.rootTime), false)

		// Release completed motions from the root timeline.
		if !c.paused && c.parent == r && c.atEnd(localAt(c, p.rootTime)) {
			releaseDrivers(c)
			detach(c)
		}

		c.Release()
	}

	p.next = 0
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
func (p *Player) ActiveFor(accept func(any) bool) bool {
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
func (p *Player) SetClock(now func() time.Time) {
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

// Adopt transfers all detached clocks before dispatching interrupts, preserving elapsed time.
func (p *Player) Adopt(players ...*Player) {
	var (
		interrupted []*Motion
		changes     []func()
	)

	for _, src := range players {
		if src != nil && src != p {
			changes = adoptOwners(p, src, changes)
			interrupted = adoptPlayer(p, src, interrupted)
		}
	}

	for _, change := range changes {
		change()
	}

	for _, m := range interrupted {
		if !m.killed {
			motionEmit(m, EvMotionInterrupt)
			m.Cancel()
		}

		m.Release()
	}
}

func adoptOwners(p, src *Player, changes []func()) []func() {
	for obj, incoming := range src.objs {
		owner := p.For(obj).owner
		if owner != obj {
			for m := incoming; m != nil; m = m.ownerNext {
				m.obj = owner
				m.Retain()

				changes = append(changes, func() {
					if target, ok := owner.(TargetLifecycle); ok {
						target.RetainAnimation()
					}

					if target, ok := obj.(TargetLifecycle); ok {
						target.ReleaseAnimation()
					}

					m.Release()
				})
			}
		}

		if existing := p.objs[owner]; existing != nil {
			tail := incoming
			for tail.ownerNext != nil {
				tail = tail.ownerNext
			}

			tail.ownerNext = existing
			existing.ownerPrev = tail
		}

		p.objs[owner] = incoming
	}

	return changes
}

func adoptPlayer(p, src *Player, interrupted []*Motion) []*Motion {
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

	for key, next := range src.drivers {
		if old := p.drivers[key]; old != nil {
			old.Retain()

			interrupted = append(interrupted, old)
		}

		p.drivers[key] = next
	}

	src.run = nil
	src.next = 0
	clear(src.live)
	clear(src.objs)
	clear(src.drivers)
	src.root.Release()

	src.root = nil

	return interrupted
}

// Reset stops playback and invalidates retained handles, including completed timelines.
func (p *Player) Reset() {
	if p.root != nil {
		for len(p.run) > 0 { // every one leaves, killed or not
			m := p.run[len(p.run)-1]
			m.Retain()
			m.Cancel()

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
		m.ownerPrev, m.ownerNext = nil, nil
		m.ownerLinked = false
	}

	clear(p.live)
	clear(p.drivers)
	clear(p.objs)

	p.rootTime, p.lastNow = 0, time.Time{}
	p.fraction = 0
	p.ticked = false
	p.inTick = false
}

// CancelKey stops the animation currently driving key, if any.
func (p *Player) CancelKey(key any) {
	p.drivers[key].Cancel()
}

// CancelOwner stops all animations in the comparable owner's scope.
func (p *Player) CancelOwner(owner any) {
	p.cancelOwned(p.For(owner).owner, nil)
}

// HasOwnedMotions includes hidden, paused and retained motions that CancelOwner can stop.
func (p *Player) HasOwnedMotions() bool {
	return p != nil && len(p.objs) != 0
}

// SetReducedMotion requests reduced motion for this player's targets.
func (p *Player) SetReducedMotion(on bool) {
	p.reduced.Store(on)
}

// ReducedMotion reports whether this player requests reduced motion.
func (p *Player) ReducedMotion() bool {
	return p.reduced.Load()
}

func (p *Player) cancelOwned(owner, key any) {
	// Cleanup can start new motions or unlink the next one.
	var pending []*Motion

	for c := p.objs[owner]; c != nil; c = c.ownerNext {
		if key != nil && c.key != key {
			continue
		}

		c.Retain()

		pending = append(pending, c)
	}

	for _, c := range pending {
		c.Cancel()
		c.Release()
	}
}

func (p *Player) scope() Scope {
	return Scope{player: p}
}

func (p *Player) removeRoot(i int) {
	// Keep visited roots before the cursor even when callbacks remove earlier entries.
	if i < p.next {
		p.next--

		p.run[i] = p.run[p.next]
		p.run[i].rootIndex = i
		i = p.next
	}

	last := len(p.run) - 1

	if i != last {
		p.run[i] = p.run[last]
		p.run[i].rootIndex = i
	}

	p.run[last] = nil
	p.run = p.run[:last]
}

func (p *Player) newMotion(v *MotionVars) *Motion {
	m := &Motion{player: p, refs: 1, timeScale: 1.0}

	p.live[m] = struct{}{}

	if v != nil {
		settings := *v
		settings.Normalize()

		m.timeScale = settings.TimeScale
		m.repeat = settings.Repeat
		m.rdelay = settings.RepeatDelay
		m.dur = settings.Duration

		m.yoyo = v.Yoyo
		m.paused = v.Paused
		m.reversed = v.Reversed
		m.on = v.On
		m.events = v.Events
		m.cleanup = v.Cleanup
	}

	return m
}

func (p *Player) animRoot() *Motion {
	if p.root == nil {
		p.root = &Motion{player: p, refs: 1}
	}

	return p.root
}

func (p *Player) advanceClock(now time.Time) {
	var dt time.Duration

	if p.ticked {
		dt = max(0, now.Sub(p.lastNow))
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
