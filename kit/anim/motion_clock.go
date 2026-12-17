//go:build !noanim

// The motion clock and global controls (port of anim/motion.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"bytes"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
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

// Tick is BK_anim_tick: advance every motion to now; true while something animates.
func Tick(now float64) bool {
	g := goid()
	if animTickOwner.Load() == g {
		return Active() // a callback of this very tick: the lock is ours already
	}
	animTickMu.Lock()
	animTickOwner.Store(g)
	defer animTickMu.Unlock()
	defer animTickOwner.Store(0)
	if (animState.ticked && now == animState.lastNow) || !isFinite64(now) || animState.inTick {
		return Active() // the same time, no time, or a callback of this very tick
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
		// GSAP's global timeline lets go of what has finished playing
		t := localAt(c, animState.rootTime)
		over := !c.paused
		if c.reversed {
			over = over && t <= 0.0
		} else {
			over = over && t >= c.TotalDuration()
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

func advanceClock(now float64) {
	dt := 0.0
	if animState.ticked {
		dt = now - animState.lastNow
	}
	if dt > animState.lagThreshold {
		dt = animState.lagAdjusted // GSAP's lag smoothing: a stall isn't a jump
	}
	animState.lastNow = now
	animState.ticked = true
	animState.rootTime += max(0.0, dt) * animState.timeScale
}

// Active is BK_anim_active.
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

// SetClock is BK_anim_set_clock.
func SetClock(now func() float64) {
	animState.clock = now
}

// SetHostClock is BK_anim_set_host_clock.
func SetHostClock(on bool) {
	animState.hostClock = on
}

// HostClock is BK_anim_host_clock.
func HostClock() bool {
	return animState.hostClock
}

// SetReducedMotion is BK_anim_set_reduced_motion.
func SetReducedMotion(on bool) {
	animState.reduced = on
}

// ReducedMotion is BK_anim_reduced_motion.
func ReducedMotion() bool {
	return animState.reduced
}

// SetTimeScale is BK_anim_set_time_scale.
func SetTimeScale(scale float64) {
	if scale > 0.0 {
		animState.timeScale = scale
	}
}

// SetLagSmoothing is BK_anim_set_lag_smoothing.
func SetLagSmoothing(threshold, adjusted float64) {
	if threshold > 0.0 {
		animState.lagThreshold = threshold
	} else {
		animState.lagThreshold = 1e30 // 0: off
	}
	animState.lagAdjusted = max(0.0, adjusted)
}

// SetWake is BK_anim_set_wake.
func SetWake(wake func()) {
	animState.wake = wake
}

func wake(m *Motion) {
	if animState.wake != nil && !m.paused {
		animState.wake()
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

// KillTarget is BK_anim_kill_target: stop and forget every motion of obj.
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
	animState.rootTime, animState.lastNow = 0.0, 0.0
	animState.ticked = false
	animState.inTick = false
}

// Exit is BK_anim_exit: free every motion and the pools.
func Exit() {
	motionExit()
	easeExit()
	valueExit()
}
