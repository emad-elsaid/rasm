//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"bytes"
	"math"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// The clock.

// animTickMu serializes clock advances: frames render concurrently, but
// the timeline must advance once per instant.
var animTickMu sync.Mutex

// animTickOwner is the goroutine inside a tick, so a callback's tick returns instead of deadlocking.
var animTickOwner atomic.Int64

func goid() int64 {
	var buf [32]byte
	b := bytes.TrimPrefix(buf[:runtime.Stack(buf[:], false)], []byte("goroutine "))
	id, _ := strconv.ParseInt(string(b[:bytes.IndexByte(b, ' ')]), 10, 64)

	return id
}

// Tick advances motions to now and reports whether playback remains active.
func Tick(now time.Duration) bool {
	g := goid()
	if animTickOwner.Load() == g {
		return Active() // a callback of this very tick: the lock is ours already
	}
	animTickMu.Lock()
	animTickOwner.Store(g)
	defer animTickMu.Unlock()
	defer animTickOwner.Store(0)
	if (animState.ticked && now == animState.lastNow) || animState.inTick {
		return Active() // the same time or a callback of this very tick
	}
	advanceClock(now)
	r := animState.root
	if r == nil {
		return false // nothing was ever started: nothing to keep
	}
	r.t = animState.rootTime
	r.itTime = animState.rootTime

	animState.inTick = true
	for i := 0; i < len(animState.run); {
		c := animState.run[i]
		c.Retain()
		renderMotion(c, localAt(c, animState.rootTime), false)
		// Release completed motions from the global timeline.
		t := localAt(c, animState.rootTime)
		over := !c.paused
		if c.reversed {
			over = over && t <= 0
		} else {
			over = over && !c.endless() && t >= c.TotalDuration()
		}
		if over && c.parent == r {
			detach(c) // the last one takes its place: look at index i again
		}
		if i < len(animState.run) && animState.run[i] == c {
			i++
		}
		c.Release()
	}
	animState.inTick = false
	if len(animState.run) == 0 && animState.root == r { // all done
		animState.root = nil
		r.Release()

		return false
	}

	return Active()
}

func advanceClock(now time.Duration) {
	var dt time.Duration
	if animState.ticked {
		dt = now - animState.lastNow
		if now <= animState.lastNow {
			dt = 0
		} else if dt < 0 {
			dt = never
		}
	}
	if dt > animState.lagThreshold {
		dt = animState.lagAdjusted // Smooth stalls to avoid a jump in playback.
	}
	animState.lastNow = now
	animState.ticked = true
	if dt > 0 && animState.timeScale != 1 {
		ns := float64(dt)*animState.timeScale + animState.fraction
		if ns >= float64(never) {
			animState.rootTime = never

			return
		}
		whole := math.Round(ns)
		animState.fraction = ns - whole
		dt = time.Duration(whole)
	}
	animState.rootTime = addTime(animState.rootTime, dt)
}

// Active reports whether any motion on the global timeline is unpaused.
func Active() bool {
	if animState.root == nil {
		return false
	}

	for i := range animState.run {
		if !animState.run[i].paused {
			return true
		}
	}

	return false
}

// SetClock installs a function that returns the current time.
func SetClock(now func() time.Duration) {
	animState.clock = now
}

// SetHostClock selects whether the host drives animation ticks.
func SetHostClock(on bool) {
	animState.hostClock = on
}

// HostClock reports whether the host drives animation ticks.
func HostClock() bool {
	return animState.hostClock
}

// SetReducedMotion sets the global preference for reduced motion.
func SetReducedMotion(on bool) {
	animState.reduced = on
}

// ReducedMotion reports whether reduced motion is requested.
func ReducedMotion() bool {
	return animState.reduced
}

// SetTimeScale sets the global playback multiplier, ignoring nonpositive values.
func SetTimeScale(scale float64) {
	if scale > 0.0 {
		animState.timeScale = scale
	}
}

// SetLagSmoothing substitutes adjusted for gaps above threshold; nonpositive thresholds disable it.
func SetLagSmoothing(threshold, adjusted time.Duration) {
	if threshold > 0 {
		animState.lagThreshold = threshold
	} else {
		animState.lagThreshold = never
	}
	animState.lagAdjusted = max(0, adjusted)
}

// SetWake installs the callback that requests a frame when playback starts or resumes.
func SetWake(wake func()) {
	animState.wake = wake
}

func wake(m *Motion) {
	if animState.wake != nil && !m.paused {
		animState.wake()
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
	e := objFind(obj)
	if e == nil {
		return
	}

	for c := e.head; c != nil; {
		next := c.onext
		c.Retain() // stopping its last track lets go of the timeline's hold
		killTween(c, obj, prop)
		c.Release()
		c = next
	}
}

func motionExit() {
	if animState.root != nil {
		for len(animState.run) > 0 { // every one leaves, killed or not
			m := animState.run[len(animState.run)-1]
			m.Retain()
			m.Kill()
			if m.parent == animState.root {
				detach(m)
			}
			m.Release()
		}
		animState.root.Release()
		animState.root = nil
	}
	animState.run = nil
	animState.drivers = make(map[driverKey]*driver)
	// motions still held keep no stale links
	for _, e := range animState.objs {
		for c := e.head; c != nil; {
			next := c.onext
			c.oprev, c.onext = nil, nil
			c.olinked = false
			c = next
		}
	}
	animState.objs = make(map[Target]*objEntry)
	animState.rootTime, animState.lastNow = 0, 0
	animState.fraction = 0
	animState.ticked = false
	animState.inTick = false
}

// Exit stops playback and clears the animation pools.
func Exit() {
	motionExit()
	easeExit()
	valueExit()
}
