//go:build !noanim

// Motions: tweens and timelines on one clock, with GSAP's controls (port of anim/motion.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"sync"

	"math"
	"strconv"
	"strings"
)

// never is the total duration of a motion repeating forever.
const never = 1e300

// Motion kinds (BK_MOTION_*_KIND).
const (
	MotionTweenKind = iota
	MotionSpringKind
	MotionInertiaKind
)

// Overwrite modes (BK_OVERWRITE_*).
const (
	OverwriteNone = iota
	OverwriteAuto
	OverwriteAll
)

// Motion events (BK_EV_MOTION_*).
const (
	EvMotionStart = 1 << iota
	EvMotionUpdate
	EvMotionComplete
	EvMotionRepeat
	EvMotionReverseComplete
	EvMotionInterrupt
)

// MaxMotionRepeat is BK_MOTION_MAX_REPEAT.
const MaxMotionRepeat = 1000000

// MaxMotionTime is BK_MOTION_MAX_TIME.
const MaxMotionTime = 1e9

// MotionFn is BKMotionFn.
type MotionFn func(m *Motion, event int, data any)

// MotionVars is BKMotionVars.
type MotionVars struct {
	Duration    float64 // seconds (0.5)
	Delay       float64 // seconds before it starts (negative: partway in)
	Repeat      int     // -1 forever; else at most MaxMotionRepeat
	RepeatDelay float64
	Yoyo        bool
	TimeScale   float64 // 1
	Paused      bool    // made paused
	Reversed    bool
	Ease        Ease
	Kind        int // MotionTweenKind / MotionSpringKind / MotionInertiaKind
	Spring      Spring
	Inertia     Inertia
	Overwrite   int // OverwriteNone/Auto/All
	Immediate   bool
	On          MotionFn
	Events      int
	Data        any
	FreeData    func(any)
}

// Track is BKTrack: one property's keyframes in a tween.
type Track struct {
	Prop    int // AnimProp
	N       int // numbers per value: 1, or 4 for colors
	NKeys   int // values: 1 (to), 2 (from, to) or more (keyframes)
	Values  []float32
	Current []uint8 // per key: 1 = the value it has when the tween starts (nil: none)
	Rel     []int8  // per key: +1 / -1 relative to the start value (nil: none)
	Times   []float32
	Eases   []Ease // per segment (nkeys - 1) (nil: the tween's ease)
	Unit    int    // Unit* of the values
	From    bool   // values[0..] are where it starts; it goes to the current value
}

// Stagger is BKStagger: GSAP's stagger.
type Stagger struct {
	Each      float64
	Amount    float64
	From      string
	FromIndex int
	GridRows  int
	GridCols  int
	Axis      string
	Ease      Ease
}

// AnimClass is BKAnimClass: an object that reads and writes properties by id.
type AnimClass struct {
	Get     func(obj any, prop int, value *[4]float32, unit *int) int
	Set     func(obj any, prop int, value []float32, n, unit int)
	Retain  func(obj any)
	Release func(obj any)
}

type track struct {
	prop, n, nkeys, unit int
	instant, killed      bool
	hasLast              bool
	last                 [4]float32
	values               []float32
	eases                []Ease
	times                []float32
	current              []uint8
	rel                  []int8
	ph                   *physics
}

type label struct {
	name string
	time float64
}

// Motion is BKMotion: a tween or a timeline.
type Motion struct {
	timeline, call, paused, reversed, yoyo   bool
	rendered, started, killed, resolved      bool
	olinked, open, rendering                 bool
	refs                                     int
	stamp                                    uint32
	edits                                    uint32
	run                                      int
	repeat, kind, ntracks, iteration, events int
	anchorParent, anchorLocal                float64
	ts, dur, rdelay                          float64
	invDur, invCycle                         float64
	t, itTime                                float64
	parent                                   *Motion
	tracks                                   []track
	cls                                      *AnimClass
	obj                                      any
	on                                       MotionFn
	data                                     any
	ease                                     Ease
	oprev, onext                             *Motion
	overwrite                                int
	prev, next                               *Motion
	freeData                                 func(any)
	spring                                   Spring
	inertia                                  Inertia
	first, last, recent                      *Motion
	labels                                   []label
	fn                                       MotionFn
	fnData                                   any
}

type driverKey struct {
	obj  any
	prop int
}

type driver struct {
	m     *Motion
	track int
}

type objEntry struct {
	head *Motion
}

var animState struct {
	root         *Motion
	rootTime     float64
	lastNow      float64
	ticked       bool
	timeScale    float64
	lagThreshold float64
	lagAdjusted  float64
	reduced      bool
	hostClock    bool
	drivers      map[driverKey]*driver
	wake         func(any)
	wakeData     any
	run          []*Motion
	clock        func() float64
	objs         map[any]*objEntry
	pass         uint32
	inTick       bool
}

func init() {
	animState.timeScale = 1.0
	animState.lagThreshold = 0.5
	animState.lagAdjusted = 0.033
	animState.drivers = make(map[driverKey]*driver)
	animState.objs = make(map[any]*objEntry)
}

// The drivers hash.

func driverFind(obj any, prop int) *driver {
	return animState.drivers[driverKey{obj: obj, prop: prop}]
}

func driverSet(obj any, prop int, m *Motion, track int) {
	animState.drivers[driverKey{obj: obj, prop: prop}] = &driver{m: m, track: track}
}

func driverDrop(m *Motion, track int) {
	t := &m.tracks[track]
	k := driverKey{obj: m.obj, prop: t.prop}
	d := animState.drivers[k]
	if d != nil && d.m == m && d.track == track {
		delete(animState.drivers, k)
	}
}

func objFind(obj any) *objEntry {
	return animState.objs[obj]
}

func objEntryFor(obj any) *objEntry {
	if e := animState.objs[obj]; e != nil {
		return e
	}
	e := &objEntry{}
	animState.objs[obj] = e
	return e
}

func objLink(m *Motion) {
	e := objEntryFor(m.obj)
	m.oprev = nil
	m.onext = e.head
	if e.head != nil {
		e.head.oprev = m
	}
	e.head = m
	m.olinked = true
}

func objUnlink(m *Motion) {
	if !m.olinked {
		return
	}
	if m.oprev != nil {
		m.oprev.onext = m.onext
	} else {
		e := objFind(m.obj)
		if e != nil {
			e.head = m.onext
			if m.onext == nil {
				delete(animState.objs, m.obj)
			}
		}
	}
	if m.onext != nil {
		m.onext.oprev = m.oprev
	}
	m.oprev, m.onext = nil, nil
	m.olinked = false
}

// Lifetime.

// AnimAvailable is BK_anim_available.
func AnimAvailable() bool { return true }

// setDur is every change of a motion's duration (the inverses follow it).
func setDur(m *Motion, dur float64) {
	m.dur = dur
	if dur > 0.0 {
		m.invDur = 1.0 / dur
	} else {
		m.invDur = 0.0
	}
	if dur+m.rdelay > 0.0 {
		m.invCycle = 1.0 / (dur + m.rdelay)
	} else {
		m.invCycle = 0.0
	}
}

// saneTime is what comes in from outside: a time is 0 .. MaxMotionTime.
func saneTime(t float64) float64 {
	if t > 0.0 {
		return mind(t, MaxMotionTime)
	}
	return 0.0
}

func saneDelay(d float64) float64 {
	if math.IsNaN(d) {
		return 0.0
	}
	return clampd(d, -MaxMotionTime, MaxMotionTime)
}

// MotionClampRepeat is BK_motion_clamp_repeat.
func MotionClampRepeat(repeat float64) int {
	if math.IsNaN(repeat) {
		return 0
	}
	if repeat < 0.0 || math.IsInf(repeat, 1) {
		return -1
	}
	return int(mind(repeat, float64(MaxMotionRepeat)))
}

// MotionVarsCheck is BK_motion_vars_check.
func MotionVarsCheck(v *MotionVars) bool {
	ok := isFinite64(v.Duration) && isFinite64(v.Delay) && isFinite64(v.RepeatDelay) && isFinite64(v.TimeScale)
	v.Duration = saneTime(v.Duration)
	v.Delay = saneDelay(v.Delay)
	v.RepeatDelay = saneTime(v.RepeatDelay)
	v.Repeat = MotionClampRepeat(float64(v.Repeat))
	if v.TimeScale > 0.0 && v.TimeScale < 1e300 {
		// keep it
	} else {
		v.TimeScale = 1.0
	}
	return ok
}

// MotionVarsMotionDefaults is BK_motion_vars_motion_defaults: Motion's defaults for nkeys.
func MotionVarsMotionDefaults(nkeys int, custom bool, rDuration *float64, rEase *Ease) {
	if nkeys > 1 {
		*rDuration = 0.8
	} else {
		*rDuration = 0.3
	}
	if !custom && nkeys <= 1 {
		*rEase = EaseBezier(0.25, 0.1, 0.35, 1.0)
	} else {
		EaseParse("easeInOut", rEase)
	}
}

func motionAlloc(v *MotionVars) *Motion {
	m := &Motion{refs: 1, ts: 1.0}
	if v != nil {
		if v.TimeScale > 0.0 && v.TimeScale < 1e300 {
			m.ts = v.TimeScale
		}
		m.repeat = MotionClampRepeat(float64(v.Repeat))
		m.rdelay = saneTime(v.RepeatDelay)
		setDur(m, saneTime(v.Duration))
		m.yoyo = v.Yoyo
		m.paused = v.Paused
		m.reversed = v.Reversed
		m.on = v.On
		m.events = v.Events
		m.data = v.Data
		m.freeData = v.FreeData
	} else {
		setDur(m, 0.0)
	}
	return m
}

func motionNew(v *MotionVars) *Motion { return motionAlloc(v) }

func freeTracks(m *Motion) {
	for i := range m.tracks {
		if !m.tracks[i].killed {
			driverDrop(m, i)
		}
	}
}

func motionFree(m *Motion) {
	objUnlink(m)
	freeTracks(m)
	if m.cls != nil && m.cls.Release != nil {
		m.cls.Release(m.obj)
	}
	for c := m.first; c != nil; {
		next := c.next
		c.parent = nil
		c.prev, c.next = nil, nil
		MotionRelease(c) // the timeline's hold
		c = next
	}
	if m.freeData != nil {
		if m.call {
			m.freeData(m.fnData)
		} else {
			m.freeData(m.data)
		}
	}
}

// MotionRetain is BK_motion_retain.
func MotionRetain(m *Motion) {
	if m != nil {
		m.refs++
	}
}

// MotionRelease is BK_motion_release.
func MotionRelease(m *Motion) {
	if m != nil {
		m.refs--
		if m.refs == 0 {
			motionFree(m)
		}
	}
}

// Durations and time.

// MotionTotalDuration is BK_motion_total_duration.
func MotionTotalDuration(m *Motion) float64 {
	if m == nil {
		return 0.0
	}
	if m.open {
		return never
	}
	if m.repeat < 0 { // forever, unless an iteration takes no time
		if m.dur+m.rdelay > 0.0 {
			return never
		}
		return 0.0
	}
	return m.dur*(float64(m.repeat)+1.0) + m.rdelay*float64(m.repeat)
}

// MotionDuration is BK_motion_duration.
func MotionDuration(m *Motion) float64 {
	if m == nil {
		return 0.0
	}
	return m.dur
}

// startInParent is where this motion starts in its parent's time (local 0).
func startInParent(m *Motion) float64 {
	dir := 1.0
	if m.reversed {
		dir = -1.0
	}
	return m.anchorParent - dir*m.anchorLocal/m.ts
}

func parentTime(m *Motion) float64 {
	if m.parent != nil && m.parent != animState.root {
		return m.parent.itTime
	}
	return animState.rootTime
}

func localAt(m *Motion, pt float64) float64 {
	if m.paused {
		return m.anchorLocal
	}
	dir := 1.0
	if m.reversed {
		dir = -1.0
	}
	return m.anchorLocal + dir*(pt-m.anchorParent)*m.ts
}

func reanchor(m *Motion) {
	pt := parentTime(m)
	m.anchorLocal = clampd(localAt(m, pt), 0.0, MotionTotalDuration(m))
	m.anchorParent = pt
}

// Tracks: values at a time.

func isLayoutProp(prop int) bool {
	return prop != PropOpacity && prop != PropColor && prop != PropBackgroundColor && prop != PropValue
}

func trackShape(in *Track) (ink, n, nk, at int, to bool) {
	ink = in.NKeys
	if ink < 1 {
		ink = 1
	}
	n = in.N
	if n < 1 {
		n = 1
	} else if n > 4 {
		n = 4
	}
	to = !in.From && in.NKeys <= 1
	nk = ink
	if in.From {
		nk = ink + 1
	} else if to {
		nk = 2
	}
	if to {
		at = 1
	}
	return
}

// resolve is the track's start values: current keys read the target, relative keys add to it.
func resolve(m *Motion) {
	if m.resolved {
		return
	}
	m.resolved = true
	longest := 0.0
	for ti := range m.tracks {
		t := &m.tracks[ti]
		if t.killed {
			continue
		}
		// overwrite: another motion driving this property stops driving it
		var d *driver
		if m.overwrite != OverwriteNone {
			d = driverFind(m.obj, t.prop)
		}
		var handed float32
		if d != nil && d.m != nil && d.m != m {
			handed = MotionVelocity(d.m, t.prop)
			d.m.tracks[d.track].killed = true
			if d.m.on != nil && d.m.events&EvMotionInterrupt != 0 {
				d.m.on(d.m, EvMotionInterrupt, d.m.data)
			}
		}
		if m.overwrite != OverwriteNone {
			driverSet(m.obj, t.prop, m, ti)
		}
		cur := [4]float32{0, 0, 0, 1}
		curUnit := t.unit
		have := false
		for k := 0; k < t.nkeys; k++ {
			if (t.current != nil && t.current[k] != 0) || (t.rel != nil && t.rel[k] != 0) {
				if !have && m.cls != nil && m.cls.Get != nil {
					have = m.cls.Get(m.obj, t.prop, &cur, &curUnit) > 0
				}
				break
			}
		}
		for k := 0; k < t.nkeys; k++ {
			v := t.values[k*t.n:]
			if t.current != nil && t.current[k] != 0 {
				copy(v[:t.n], cur[:t.n])
				if t.unit == UnitNone {
					t.unit = curUnit
				}
			}
			if t.rel != nil && t.rel[k] != 0 {
				base := cur[:]
				if k > 0 {
					base = t.values[:t.n]
				}
				for c := 0; c < t.n; c++ {
					v[c] = base[c] + float32(t.rel[k])*v[c]
				}
			}
		}
		if m.kind != MotionTweenKind {
			s := m.spring
			in := m.inertia
			if s.Velocity == 0.0 {
				s.Velocity = handed
			}
			if in.Velocity == 0.0 {
				in.Velocity = handed
			}
			from := float32(0.0)
			to := float32(1.0)
			if t.n == 1 {
				from = t.values[0]
				to = t.values[(t.nkeys-1)*t.n]
			}
			if t.n != 1 {
				s.Velocity = 0.0
			}
			physicsInit(t.ph, m.kind, &s, &in, from, to)
			longest = maxd(longest, t.ph.duration)
		}
	}
	if m.kind != MotionTweenKind {
		setDur(m, longest) // a physics tween lasts until its slowest value settles
		if m.parent != nil && m.parent.timeline {
			timelineMeasure(m.parent)
		}
	}
}

// trackEval is the value of track t at it seconds into an iteration of dur (p).
func trackEval(m *Motion, t *track, it, p float64, out *[4]float32) {
	if t.instant {
		p = 1.0
		it = m.dur
	}
	if m.kind != MotionTweenKind {
		var pos, vel float32
		physicsEval(t.ph, it, &pos, &vel)
		if m.kind == MotionInertiaKind || t.n == 1 {
			out[0] = pos
			return
		}
		a := t.values
		b := t.values[(t.nkeys-1)*t.n:]
		for c := 0; c < t.n; c++ {
			out[c] = a[c] + (b[c]-a[c])*pos
		}
		return
	}
	if t.nkeys == 1 {
		copy(out[:t.n], t.values[:t.n])
		return
	}
	if t.nkeys == 2 && t.times == nil && t.eases == nil { // from -> to: one ease, one lerp
		u := EaseEval(&m.ease, float32(p))
		a := t.values
		b := t.values[t.n:]
		for c := 0; c < t.n; c++ {
			out[c] = a[c] + (b[c]-a[c])*u
		}
		return
	}
	// the segment holding p (keyframe times are ascending)
	pf := float32(p)
	x := pf
	if t.eases == nil {
		x = EaseEval(&m.ease, pf)
	}
	seg := 0
	if t.times != nil {
		for seg < t.nkeys-2 && x >= t.times[seg+1] {
			seg++
		}
	}
	var u float32
	if t.times != nil {
		t0, t1 := t.times[seg], t.times[seg+1]
		if t1 > t0 {
			u = (x - t0) / (t1 - t0)
		} else {
			u = 1.0
		}
	} else {
		// evenly spaced: the segment and where in it, without a division
		fk := x * float32(t.nkeys-1)
		if !(fk >= 0.0) {
			seg = 0
		} else if fk >= float32(t.nkeys-2) {
			seg = t.nkeys - 2
		} else {
			seg = int(fk)
		}
		u = fk - float32(seg)
	}
	if t.eases != nil {
		u = EaseEval(&t.eases[seg], clampf(u, 0.0, 1.0))
	}
	a := t.values[seg*t.n:]
	b := t.values[(seg+1)*t.n:]
	for c := 0; c < t.n; c++ {
		out[c] = a[c] + (b[c]-a[c])*u
	}
}

// Rendering.

func motionEmit(m *Motion, ev int) {
	if m.on != nil && m.events&ev != 0 {
		m.on(m, ev, m.data)
	}
}

// iterationTime is the iteration and the time in it for a total time.
func iterationTime(m *Motion, T float64, rIter *int) float64 {
	if m.open { // nothing ends it: the time is the time
		*rIter = 0
		return T
	}
	cycle := m.dur + m.rdelay
	iter := 0
	if cycle > 0.0 {
		n := T * m.invCycle
		last := float64(math.MaxInt32)
		if m.repeat >= 0 {
			last = float64(m.repeat)
		}
		if n < last {
			iter = int(n)
		} else if n >= last {
			iter = int(last)
		}
	}
	it := T - float64(iter)*cycle
	it = mind(it, m.dur)
	if m.yoyo && iter&1 != 0 {
		it = m.dur - it
	}
	*rIter = iter
	return it
}

func renderTween(m *Motion, it float64) {
	p := 1.0
	if m.dur > 0.0 {
		p = it * m.invDur
	}
	for i := range m.tracks {
		t := &m.tracks[i]
		if t.killed {
			continue
		}
		var v [4]float32
		trackEval(m, t, it, p, &v)
		same := t.hasLast
		for c := 0; c < t.n && same; c++ {
			same = v[c] == t.last[c]
		}
		if same {
			continue // unchanged: no write, no redraw
		}
		copy(t.last[:t.n], v[:t.n])
		t.hasLast = true
		if m.cls != nil && m.cls.Set != nil {
			m.cls.Set(m.obj, t.prop, v[:t.n], t.n, t.unit)
		}
	}
}

// renderChild is one child of a timeline at the timeline's time it.
func renderChild(tl *Motion, c *Motion, it, prevIt float64) {
	MotionRetain(c)
	if c.call { // a callback fires when the playhead crosses it, either way
		at := startInParent(c)
		if (prevIt < at && it >= at) || (prevIt > at && it <= at) || (!tl.rendered && it >= at && at == 0.0) {
			c.fn(c, EvMotionComplete, c.fnData)
		}
	} else {
		renderMotion(c, localAt(c, it), false)
	}
	MotionRelease(c)
}

// renderTimeline walks the children in order; callbacks may edit the timeline.
func renderTimeline(tl *Motion, it, prevIt float64) {
	if tl.rendering {
		return
	}
	tl.rendering = true
	MotionRetain(tl) // a callback can kill it
	animState.pass++
	pass := animState.pass
	for c := tl.first; c != nil; {
		next := c.next
		edits := tl.edits
		c.stamp = pass
		renderChild(tl, c, it, prevIt)
		if tl.edits != edits {
			next = tl.first
			for next != nil && next.stamp == pass {
				next = next.next
			}
		}
		c = next
	}
	tl.rendering = false
	MotionRelease(tl)
}

// renderMotion renders m at total time T (clamped); force renders even when T is unchanged.
func renderMotion(m *Motion, T float64, force bool) {
	total := MotionTotalDuration(m)
	T = clampd(T, 0.0, total)
	if !force && m.rendered && T == m.t {
		return
	}
	// a running tween nobody listens to: the time, the values, done
	if !force && m.rendered && m.resolved && m.started && !m.timeline && m.on == nil {
		var iter int
		it := iterationTime(m, T, &iter)
		m.t = T
		m.itTime = it
		m.iteration = iter
		renderTween(m, it)
		return
	}
	prev := 0.0
	if m.rendered {
		prev = m.t
	}
	if !m.resolved && (T > 0.0 || force) && !m.timeline {
		resolve(m)
	}
	var iter int
	it := iterationTime(m, T, &iter)
	prevIter := iter
	prevIt := -1.0
	if m.rendered {
		prevIt = iterationTime(m, prev, &prevIter)
	}
	first := !m.rendered
	m.t = T
	m.itTime = it
	if !m.started && (T > 0.0 || T >= total) {
		m.started = true
		motionEmit(m, EvMotionStart)
	}
	if m.timeline {
		renderTimeline(m, it, prevIt)
	} else if m.resolved {
		renderTween(m, it)
	}
	m.rendered = true
	motionEmit(m, EvMotionUpdate)
	if iter != prevIter {
		m.iteration = iter
		motionEmit(m, EvMotionRepeat)
	}
	if T >= total && (prev < total || first) {
		motionEmit(m, EvMotionComplete)
	}
	if T <= 0.0 && prev > 0.0 {
		motionEmit(m, EvMotionReverseComplete)
	}
}

// Placing motions in timelines.

func animRoot() *Motion {
	if animState.root == nil {
		animState.root = motionNew(nil)
		animState.root.timeline = true
		animState.root.repeat = -1
		animState.root.t = animState.rootTime
		animState.root.itTime = animState.rootTime
		setDur(animState.root, never)
	}
	return animState.root
}

func linkChild(tl, c *Motion) {
	if tl == animState.root {
		c.parent = tl
		c.run = len(animState.run)
		animState.run = append(animState.run, c)
		return
	}
	// a timeline's children in order of start (its calls and labels follow it)
	s := startInParent(c)
	after := tl.last
	for after != nil && startInParent(after) > s {
		after = after.prev
	}
	tl.edits++
	c.parent = tl
	c.prev = after
	if after != nil {
		c.next = after.next
	} else {
		c.next = tl.first
	}
	if c.next != nil {
		c.next.prev = c
	} else {
		tl.last = c
	}
	if after != nil {
		after.next = c
	} else {
		tl.first = c
	}
}

func detach(m *Motion) {
	p := m.parent
	if p == nil {
		return
	}
	if p == animState.root { // swap and pop
		last := animState.run[len(animState.run)-1]
		animState.run = animState.run[:len(animState.run)-1]
		if m.run < len(animState.run) {
			animState.run[m.run] = last
			last.run = m.run
		}
		m.parent = nil
		MotionRelease(m) // the global timeline's hold
		return
	}
	if m.prev != nil {
		m.prev.next = m.next
	} else {
		p.first = m.next
	}
	if m.next != nil {
		m.next.prev = m.prev
	} else {
		p.last = m.prev
	}
	if p.recent == m {
		p.recent = nil
	}
	p.edits++
	m.parent, m.prev, m.next = nil, nil, nil
	if !p.killed { // a timeline being killed measures once, after its children
		timelineMeasure(p)
	}
	MotionRelease(m) // the parent's hold
}

// timelineMeasure is a timeline's duration: where its last child ends.
func timelineMeasure(tl *Motion) {
	if tl == animState.root {
		return
	}
	end := 0.0
	open := false
	for c := tl.first; c != nil; c = c.next {
		total := MotionTotalDuration(c)
		// a child that repeats forever counts as one iteration, and the timeline plays on
		open = open || total >= never
		span := total
		if total >= never {
			span = c.dur
		}
		end = maxd(end, startInParent(c)+span/c.ts)
	}
	tl.open = open
	setDur(tl, end)
}

// place puts m in tl starting (local 0) at at.
func place(tl, m *Motion, at float64) {
	MotionRetain(m) // the parent's hold, taken before letting go of the old one
	detach(m)
	m.anchorParent = at
	m.anchorLocal = 0.0
	if m.reversed { // a reversed motion starts at its end
		m.anchorLocal = MotionTotalDuration(m)
	}
	linkChild(tl, m)
	tl.recent = m
	if tl != animState.root {
		timelineMeasure(tl)
	} else {
		wake(m)
	}
}

func startNow(m *Motion, delay float64) {
	// nothing ran: frames didn't tick the clock, so it's behind; a motion starts now
	if animState.clock != nil && !animState.hostClock && !animState.inTick && !AnimActive() {
		AnimTick(animState.clock())
	}
	place(animRoot(), m, animState.rootTime+delay)
}

// TimelineLabelTime is BK_timeline_label_time; < 0: none.
func TimelineLabelTime(tl *Motion, name string) float64 {
	if tl == nil {
		return -1.0
	}
	for i := range tl.labels {
		if tl.labels[i].name == name {
			return tl.labels[i].time
		}
	}
	return -1.0
}

func labelAdd(tl *Motion, name string, at float64) float64 {
	for i := range tl.labels {
		if tl.labels[i].name == name {
			tl.labels[i].time = at
			return at
		}
	}
	tl.labels = append(tl.labels, label{name: name, time: at})
	return at
}

// scanPlainNumber is a plain decimal at s (sign, digits, point, exponent).
func scanPlainNumber(s string) (float64, string, bool) {
	p := 0
	if p < len(s) && (s[p] == '+' || s[p] == '-') {
		p++
	}
	digits := 0
	for p < len(s) && s[p] >= '0' && s[p] <= '9' {
		p++
		digits++
	}
	if p < len(s) && s[p] == '.' {
		p++
		for p < len(s) && s[p] >= '0' && s[p] <= '9' {
			p++
			digits++
		}
	}
	if digits == 0 {
		return 0, s, false
	}
	if p < len(s) && (s[p] == 'e' || s[p] == 'E') {
		q := p + 1
		if q < len(s) && (s[q] == '+' || s[q] == '-') {
			q++
		}
		if q < len(s) && s[q] >= '0' && s[q] <= '9' {
			for q < len(s) && s[q] >= '0' && s[q] <= '9' {
				q++
			}
			p = q
		}
	}
	if p >= 64 {
		return 0, s, false
	}
	v, _ := strconv.ParseFloat(s[:p], 64)
	return v, s[p:], isFinite64(v)
}

// readOffset is the offset that ends a position, all of s.
func readOffset(s string, bare bool, rAmount *float64, rPercent *bool) bool {
	sign := 1.0
	if len(s) >= 2 && (s[0] == '+' || s[0] == '-') && s[1] == '=' {
		if s[0] == '-' {
			sign = -1.0
		}
		s = s[2:]
	} else if !bare {
		return false
	}
	n, rest, ok := scanPlainNumber(s)
	if !ok {
		return false
	}
	percent := strings.HasPrefix(rest, "%")
	if percent {
		rest = rest[1:]
	}
	*rPercent = percent
	*rAmount = sign * n
	return rest == ""
}

func labelNameOK(s string) bool {
	if s == "" {
		return false
	}
	c := s[0]
	if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_') {
		return false
	}
	for i := 0; i < len(s); i++ {
		c = s[i]
		word := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '.' || c == '-'
		if !word {
			return false
		}
	}
	return true
}

// position is GSAP's position parameter, all of it and nothing else.
func position(tl *Motion, pos string) float64 {
	end := tl.dur
	if pos == "" {
		return end
	}
	if n, rest, ok := scanPlainNumber(pos); ok && (rest == "" || rest == "%") {
		if rest == "%" {
			return saneTime(n / 100.0 * end) // a share of the timeline
		}
		return saneTime(n) // an absolute time
	}
	r := tl.recent
	rs := end
	rtotal := 0.0
	if r != nil {
		rs = startInParent(r)
		rtotal = MotionTotalDuration(r)
	}
	rdur := 0.0
	if r != nil {
		span := rtotal
		if rtotal >= never {
			span = r.dur
		}
		rdur = span / r.ts
	}
	base := end
	off := pos
	name := ""
	fresh := false // a label to make at the end
	if pos[0] == '<' || pos[0] == '>' {
		base = rs
		if pos[0] == '>' && r != nil {
			base = rs + rdur
		}
		off = pos[1:]
	} else if len(pos) >= 2 && (pos[0] == '+' || pos[0] == '-') && pos[1] == '=' {
		off = pos
	} else { // a label, maybe with "+=1" / "-=1" after it
		op := 0
		for op < len(pos) && !((pos[op] == '+' || pos[op] == '-') && op+1 < len(pos) && pos[op+1] == '=') {
			op++
		}
		if op == 0 || op >= 64 {
			return -1.0
		}
		name = pos[:op]
		base = TimelineLabelTime(tl, name)
		if base < 0.0 {
			if !labelNameOK(name) {
				return -1.0
			}
			base = end // GSAP makes it at the end
			fresh = true
		}
		off = pos[op:]
	}
	at := base
	if off != "" {
		var amount float64
		var percent bool
		if !readOffset(off, pos[0] == '<' || pos[0] == '>', &amount, &percent) {
			return -1.0
		}
		if percent {
			at = base + amount/100.0*rdur
		} else {
			at = base + amount
		}
	}
	if fresh {
		labelAdd(tl, name, end)
	}
	return saneTime(at)
}

func ensurePlaced(m *Motion) {
	if m.parent == nil && !m.killed {
		dir := 1.0
		if m.reversed {
			dir = -1.0
		}
		place(animRoot(), m, animState.rootTime-dir*m.t/m.ts)
		m.anchorLocal = m.t
		m.anchorParent = animState.rootTime
	}
}

// TimelineAdd is BK_timeline_add: place child at position.
func TimelineAdd(tl, child *Motion, pos string) float64 {
	if tl == nil || child == nil || !tl.timeline || tl.killed || child.killed { // killed stays killed
		return 0.0
	}
	// a timeline can't be its own ancestor: it would recurse forever
	for a := tl; a != nil; a = a.parent {
		if a == child {
			return 0.0
		}
	}
	at := position(tl, pos)
	if at < 0.0 {
		return -1.0
	}
	place(tl, child, at)
	// GSAP: a timeline that had finished (or was empty) plays on with what is added
	if tl.parent == nil && tl != animState.root && !tl.paused && !tl.killed {
		ensurePlaced(tl)
	}
	return at
}

// TimelineLabel is BK_timeline_label: a label at position; -1 for a bad position.
func TimelineLabel(tl *Motion, name, pos string) float64 {
	if tl == nil || name == "" || !tl.timeline {
		return 0.0
	}
	at := position(tl, pos)
	if at < 0.0 {
		return -1.0
	}
	return labelAdd(tl, name, at)
}

// TimelineCall is BK_timeline_call: a callback at position.
func TimelineCall(tl *Motion, fn MotionFn, data any, freeData func(any), pos string) float64 {
	if tl == nil || fn == nil {
		if freeData != nil && data != nil {
			freeData(data)
		}
		return 0.0
	}
	c := motionNew(nil)
	c.call = true
	c.fn = fn
	c.fnData = data
	c.freeData = freeData
	at := TimelineAdd(tl, c, pos)
	MotionRelease(c) // the timeline holds it
	return at
}

// Making motions.

// MotionVarsDefault is BK_motion_vars_default.
func MotionVarsDefault() MotionVars {
	var v MotionVars
	v.Duration = 0.5
	v.TimeScale = 1.0
	EaseParse("power1.out", &v.Ease)
	v.Spring = SpringDefault()
	v.Inertia = InertiaDefault(0.0)
	v.Overwrite = OverwriteAuto
	return v
}

// trackValid is a track the engine can read: values for every key, finite.
func trackValid(in *Track) bool {
	if in.Values == nil || in.NKeys < 1 || in.NKeys > 65536 || in.N < 1 || in.N > 4 {
		return false
	}
	if len(in.Values) < in.NKeys*in.N {
		return false
	}
	if in.Current != nil && len(in.Current) < in.NKeys {
		return false
	}
	if in.Rel != nil && len(in.Rel) < in.NKeys {
		return false
	}
	_, _, nk, _, _ := trackShape(in)
	if in.Times != nil && in.NKeys == nk && len(in.Times) < nk {
		return false
	}
	if in.Eases != nil && in.NKeys == nk && nk > 1 && len(in.Eases) < nk-1 {
		return false
	}
	for i := 0; i < in.NKeys*in.N; i++ {
		if !isFinite32(in.Values[i]) {
			return false
		}
	}
	return true
}

// physicsSane is a spring or inertia from outside: NaN and infinity are the defaults.
func physicsSane(v *MotionVars) {
	ds := SpringDefault()
	s := &v.Spring
	s.Stiffness = finiteOr32(s.Stiffness, ds.Stiffness)
	s.Damping = finiteOr32(s.Damping, ds.Damping)
	s.Mass = finiteOr32(s.Mass, ds.Mass)
	s.Velocity = finiteOr32(s.Velocity, 0.0)
	s.RestDelta = finiteOr32(s.RestDelta, 0.0)
	s.RestSpeed = finiteOr32(s.RestSpeed, 0.0)
	di := InertiaDefault(0.0)
	in := &v.Inertia
	in.Velocity = finiteOr32(in.Velocity, 0.0)
	in.Power = finiteOr32(in.Power, di.Power)
	in.TimeConstant = finiteOr32(in.TimeConstant, di.TimeConstant)
	in.Min = finiteOr32(in.Min, di.Min)
	in.Max = finiteOr32(in.Max, di.Max)
	in.BounceStiffness = finiteOr32(in.BounceStiffness, di.BounceStiffness)
	in.BounceDamping = finiteOr32(in.BounceDamping, di.BounceDamping)
	in.RestDelta = finiteOr32(in.RestDelta, di.RestDelta)
}

// Tween is BK_tween: a tween of obj's properties; obj must be comparable (a pointer).
func Tween(cls *AnimClass, obj any, tracks []Track, vars *MotionVars) *Motion {
	sane := MotionVarsDefault()
	if vars != nil {
		sane = *vars
	}
	v := &sane
	physicsSane(&sane)
	valid := true
	for i := range tracks {
		if !trackValid(&tracks[i]) {
			valid = false
			break
		}
	}
	if !valid { // the boundary: nothing past here reads a track that isn't there
		if v.FreeData != nil && v.Data != nil {
			v.FreeData(v.Data)
		}
		return nil
	}
	m := motionAlloc(v)
	m.cls = cls
	m.obj = obj
	if obj != nil {
		objLink(m)
	}
	if cls != nil && cls.Retain != nil {
		cls.Retain(obj)
	}
	m.ease = v.Ease
	m.kind = v.Kind
	m.spring = v.Spring
	m.inertia = v.Inertia
	m.overwrite = v.Overwrite
	m.ntracks = len(tracks)
	isPhysics := v.Kind != MotionTweenKind
	if len(tracks) > 0 {
		m.tracks = make([]track, len(tracks))
	}
	for i := range tracks {
		in := &tracks[i]
		ink, n, nk, at, to := trackShape(in)
		t := &m.tracks[i]
		t.prop = in.Prop
		t.n = n
		t.nkeys = nk
		t.unit = in.Unit
		t.values = make([]float32, nk*n)
		copy(t.values[at*n:(at+ink)*n], in.Values[:ink*n])
		t.current = make([]uint8, nk)
		if in.Current != nil {
			copy(t.current[at:at+ink], in.Current[:ink])
		}
		if to {
			t.current[0] = 1
		}
		if in.From {
			t.current[nk-1] = 1 // gsap.from: then where it is now
		}
		if in.Rel != nil {
			t.rel = make([]int8, nk)
			copy(t.rel[at:at+ink], in.Rel[:ink])
		}
		if in.Times != nil && in.NKeys == nk {
			t.times = append([]float32(nil), in.Times[:nk]...)
		}
		if in.Eases != nil && in.NKeys == nk && nk > 1 {
			t.eases = append([]Ease(nil), in.Eases[:nk-1]...)
		}
		t.instant = animState.reduced && isLayoutProp(t.prop)
		if isPhysics {
			t.ph = &physics{}
		}
	}
	if v.Kind == MotionTweenKind {
		setDur(m, saneTime(v.Duration))
	} else {
		setDur(m, 0.0)
	}
	if v.Kind != MotionTweenKind {
		resolve(m) // physics: the duration comes from the distance
	}
	delay := saneDelay(v.Delay)
	startNow(m, delay) // a negative delay starts it partway (Motion)
	if v.Immediate || (m.dur == 0.0 && delay <= 0.0) {
		renderMotion(m, localAt(m, animState.rootTime), true)
	}
	return m
}

// Timeline is BK_timeline: motions placed at times.
func Timeline(vars *MotionVars) *Motion {
	m := motionNew(vars)
	m.timeline = true
	setDur(m, 0.0)
	delay := 0.0
	if vars != nil {
		delay = saneTime(vars.Delay)
	}
	startNow(m, delay)
	return m
}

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
	m.anchorLocal = clampd(time, 0.0, MotionTotalDuration(m))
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
		it := clampd(progress, 0.0, 1.0) * m.dur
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
		MotionSeek(m, clampd(progress, 0.0, 1.0)*span)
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
		m.ts = mind(scale, 1e300)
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
		a := maxd(0.0, it-h)
		b := mind(m.dur, it+h)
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

// The clock.

// animTickMu serializes clock advances: frames render concurrently, but
// the timeline must advance once per instant.
var animTickMu sync.Mutex

// AnimTick is BK_anim_tick: advance every motion to now; true while something animates.
func AnimTick(now float64) bool {
	animTickMu.Lock()
	defer animTickMu.Unlock()
	if (animState.ticked && now == animState.lastNow) || !isFinite64(now) || animState.inTick {
		return AnimActive() // the same time, no time, or a callback of this very tick
	}
	dt := 0.0
	if animState.ticked {
		dt = now - animState.lastNow
	}
	if dt > animState.lagThreshold {
		dt = animState.lagAdjusted // GSAP's lag smoothing: a stall isn't a jump
	}
	animState.lastNow = now
	animState.ticked = true
	animState.rootTime += maxd(0.0, dt) * animState.timeScale
	r := animState.root
	if r == nil {
		return false // nothing was ever started: nothing to keep
	}
	r.t = animState.rootTime
	r.itTime = animState.rootTime
	animState.inTick = true
	for i := 0; i < len(animState.run); {
		c := animState.run[i]
		MotionRetain(c)
		renderMotion(c, localAt(c, animState.rootTime), false)
		// GSAP's global timeline lets go of what has finished playing
		t := localAt(c, animState.rootTime)
		over := !c.paused
		if c.reversed {
			over = over && t <= 0.0
		} else {
			over = over && t >= MotionTotalDuration(c)
		}
		if over && c.parent == r {
			detach(c) // the last one takes its place: look at index i again
		}
		if i < len(animState.run) && animState.run[i] == c {
			i++
		}
		MotionRelease(c)
	}
	animState.inTick = false
	if len(animState.run) == 0 && animState.root == r { // all done
		animState.root = nil
		MotionRelease(r)
		return false
	}
	return AnimActive()
}

// AnimActive is BK_anim_active.
func AnimActive() bool {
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

// AnimSetClock is BK_anim_set_clock.
func AnimSetClock(now func() float64) { animState.clock = now }

// AnimSetHostClock is BK_anim_set_host_clock.
func AnimSetHostClock(on bool) { animState.hostClock = on }

// AnimHostClock is BK_anim_host_clock.
func AnimHostClock() bool { return animState.hostClock }

// AnimSetReducedMotion is BK_anim_set_reduced_motion.
func AnimSetReducedMotion(on bool) { animState.reduced = on }

// AnimReducedMotion is BK_anim_reduced_motion.
func AnimReducedMotion() bool { return animState.reduced }

// AnimSetTimeScale is BK_anim_set_time_scale.
func AnimSetTimeScale(scale float64) {
	if scale > 0.0 {
		animState.timeScale = scale
	}
}

// AnimSetLagSmoothing is BK_anim_set_lag_smoothing.
func AnimSetLagSmoothing(threshold, adjusted float64) {
	if threshold > 0.0 {
		animState.lagThreshold = threshold
	} else {
		animState.lagThreshold = 1e30 // 0: off
	}
	animState.lagAdjusted = maxd(0.0, adjusted)
}

// AnimSetWake is BK_anim_set_wake.
func AnimSetWake(wake func(any), data any) {
	animState.wake = wake
	animState.wakeData = data
}

func wake(m *Motion) {
	if animState.wake != nil && !m.paused {
		animState.wake(animState.wakeData)
	}
}

// killTween stops tween c's tracks of obj (prop < 0: all); a tween left with none stops.
func killTween(c *Motion, obj any, prop int) {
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
		MotionKill(c)
	}
}

// AnimKillTarget is BK_anim_kill_target: stop and forget every motion of obj.
func AnimKillTarget(obj any, prop int) {
	if obj == nil {
		return
	}
	e := objFind(obj)
	if e == nil {
		return
	}
	for c := e.head; c != nil; {
		next := c.onext
		MotionRetain(c) // stopping its last track lets go of the timeline's hold
		killTween(c, obj, prop)
		MotionRelease(c)
		c = next
	}
}

func motionExit() {
	if animState.root != nil {
		for len(animState.run) > 0 { // every one leaves, killed or not
			m := animState.run[len(animState.run)-1]
			MotionRetain(m)
			MotionKill(m)
			if m.parent == animState.root {
				detach(m)
			}
			MotionRelease(m)
		}
		MotionRelease(animState.root)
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
	animState.objs = make(map[any]*objEntry)
	animState.rootTime, animState.lastNow = 0.0, 0.0
	animState.ticked = false
	animState.inTick = false
}

// AnimExit is BK_anim_exit: free every motion and the pools.
func AnimExit() {
	motionExit()
	easeExit()
	valueExit()
}

// Stagger (GSAP's distribute).

// StaggerOffsets is BK_stagger: the start offsets of count targets (seconds).
func StaggerOffsets(s *Stagger, count int) []float64 {
	if s == nil || count <= 0 {
		return nil
	}
	grid := s.GridRows > 0 && s.GridCols > 0
	cols, rows := count, 1
	if grid {
		cols, rows = s.GridCols, s.GridRows
	}
	from := s.From
	if from == "" {
		from = "start"
	}
	// the origin, in grid units (x along a row, y down the rows)
	ox, oy := 0.0, 0.0
	edges, random := false, false
	switch from {
	case "center":
		ox = float64(cols-1) * 0.5
		oy = float64(rows-1) * 0.5
	case "end":
		ox = float64(cols - 1)
		oy = float64(rows - 1)
		if !grid {
			ox = float64(count - 1)
		}
	case "edges":
		edges = true
	case "random":
		random = true
	default:
		if from == "index" || s.FromIndex > 0 {
			if grid {
				ox = float64(s.FromIndex % cols)
				oy = float64(s.FromIndex / cols)
			} else {
				ox = float64(s.FromIndex)
			}
		}
	}
	ax := strings.HasPrefix(s.Axis, "x")
	ay := strings.HasPrefix(s.Axis, "y")
	offsets := make([]float64, count)
	dmax := 0.0
	for i := 0; i < count; i++ {
		x, y := float64(i), 0.0
		if grid {
			x = float64(i % cols)
			y = float64(i / cols)
		}
		var d float64
		switch {
		case random:
			h := uint32(i)*2654435761 ^ 0x5bd1e995
			h ^= h >> 15
			d = float64(h&0xffff) / 65535.0 * float64(count-1)
		case edges:
			ex := math.Min(x, float64(cols)-1-x)
			if !grid {
				ex = math.Min(x, float64(count)-1-x)
			}
			ey := 0.0
			if grid {
				ey = math.Min(y, float64(rows)-1-y)
			}
			if ax {
				d = ex
			} else if ay {
				d = ey
			} else if grid {
				d = math.Min(ex, ey)
			} else {
				d = ex
			}
		default:
			dx, dy := x-ox, y-oy
			if ax {
				d = math.Abs(dx)
			} else if ay {
				d = math.Abs(dy)
			} else {
				d = math.Sqrt(dx*dx + dy*dy)
			}
		}
		offsets[i] = d
		dmax = maxd(dmax, d)
	}
	eased := s.Ease.Kind != EaseKindLinear
	for i := 0; i < count; i++ {
		f := 0.0
		if dmax > 0.0 {
			f = offsets[i] / dmax
		}
		if eased {
			f = float64(EaseEval(&s.Ease, float32(f)))
		}
		if s.Amount > 0.0 {
			offsets[i] = saneTime(f * s.Amount)
		} else {
			offsets[i] = saneTime(f * dmax * s.Each)
		}
	}
	return offsets
}
