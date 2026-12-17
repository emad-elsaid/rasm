//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// never is the total duration of a motion repeating forever.
const never = 1e300

// Motion kinds.
const (
	MotionTweenKind = iota
	MotionSpringKind
	MotionInertiaKind
)

// Overwrite modes.
const (
	OverwriteNone = iota
	OverwriteAuto
	OverwriteAll
)

// Motion events.
const (
	EvMotionStart = 1 << iota
	EvMotionUpdate
	EvMotionComplete
	EvMotionRepeat
	EvMotionReverseComplete
	EvMotionInterrupt
)

// MaxMotionRepeat caps the number of finite repeats.
const MaxMotionRepeat = 1000000

// MaxMotionTime bounds durations and absolute delays in seconds.
const MaxMotionTime = 1e9

// MotionFn receives a motion and the event it triggered.
type MotionFn func(m *Motion, event int)

// MotionVars configures playback, interpolation and callbacks for a motion.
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
	Cleanup     func()
}

// Track holds the keyframes and interpolation settings for one property.
type Track struct {
	Prop    int // Prop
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

// Stagger controls how start delays are distributed across targets.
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

// Motion controls playback of a tween or timeline.
type Motion struct {
	timeline, call, paused, reversed, yoyo bool
	rendered, started, killed, resolved    bool
	olinked, open, rendering               bool
	refs                                   int
	stamp                                  uint32
	edits                                  uint32
	run                                    int
	repeat, kind, iteration, events        int
	anchorParent, anchorLocal              float64
	ts, dur, rdelay                        float64
	invDur, invCycle                       float64
	t, itTime                              float64
	parent                                 *Motion
	tracks                                 []track
	obj                                    Target
	on                                     MotionFn
	ease                                   Ease
	oprev, onext                           *Motion
	overwrite                              int
	prev, next                             *Motion
	cleanup                                func()
	spring                                 Spring
	inertia                                Inertia
	first, last, recent                    *Motion
	labels                                 []label
	fn                                     MotionFn
}

type driverKey struct {
	obj  Target
	prop int
}

type driver struct {
	m     *Motion
	track int
}

type objEntry struct {
	head *Motion
}

type animationState struct {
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
	wake         func()
	run          []*Motion
	clock        func() float64
	objs         map[Target]*objEntry
	pass         uint32
	inTick       bool
}

var animState = animationState{
	timeScale:    1,
	lagThreshold: 0.5,
	lagAdjusted:  0.033,
	drivers:      make(map[driverKey]*driver),
	objs:         make(map[Target]*objEntry),
}

// The drivers hash.

func driverFind(obj Target, prop int) *driver {
	return animState.drivers[driverKey{obj: obj, prop: prop}]
}

func driverSet(obj Target, prop int, m *Motion, track int) {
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

func objFind(obj Target) *objEntry {
	return animState.objs[obj]
}

func objEntryFor(obj Target) *objEntry {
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
	} else if e := objFind(m.obj); e != nil {
		e.head = m.onext
		if m.onext == nil {
			delete(animState.objs, m.obj)
		}
	}
	if m.onext != nil {
		m.onext.oprev = m.oprev
	}
	m.oprev, m.onext = nil, nil
	m.olinked = false
}

// Lifetime.

// Available reports whether the animation engine is enabled in this build.
func Available() bool {
	return true
}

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
		return min(t, MaxMotionTime)
	}

	return 0.0
}

func saneDelay(d float64) float64 {
	if math.IsNaN(d) {
		return 0.0
	}

	return clampD(d, -MaxMotionTime, MaxMotionTime)
}

// ClampRepeat caps finite repeats, mapping negatives and infinity to -1 and NaN to zero.
func ClampRepeat(repeat float64) int {
	if math.IsNaN(repeat) {
		return 0
	}
	if repeat < 0.0 || math.IsInf(repeat, 1) {
		return -1
	}

	return int(min(repeat, float64(MaxMotionRepeat)))
}

// Normalize clamps motion settings and reports whether the original times were finite.
func (v *MotionVars) Normalize() bool {
	ok := isFinite64(v.Duration) && isFinite64(v.Delay) && isFinite64(v.RepeatDelay) && isFinite64(v.TimeScale)
	v.Duration = saneTime(v.Duration)
	v.Delay = saneDelay(v.Delay)
	v.RepeatDelay = saneTime(v.RepeatDelay)
	v.Repeat = ClampRepeat(float64(v.Repeat))
	if !(v.TimeScale > 0.0 && v.TimeScale < 1e300) {
		v.TimeScale = 1.0
	}

	return ok
}

// MotionDefaults returns a duration in seconds and easing based on key count and customization.
func MotionDefaults(nkeys int, custom bool) (duration float64, ease Ease) {
	duration = 0.3
	if nkeys > 1 {
		duration = 0.8
	}
	if !custom && nkeys <= 1 {
		return duration, EaseBezier(0.25, 0.1, 0.35, 1.0)
	}
	ease, _ = ParseEase("easeInOut")

	return duration, ease
}

func newMotion(v *MotionVars) *Motion {
	m := &Motion{refs: 1, ts: 1.0}
	if v != nil {
		if v.TimeScale > 0.0 && v.TimeScale < 1e300 {
			m.ts = v.TimeScale
		}
		m.repeat = ClampRepeat(float64(v.Repeat))
		m.rdelay = saneTime(v.RepeatDelay)
		setDur(m, saneTime(v.Duration))
		m.yoyo = v.Yoyo
		m.paused = v.Paused
		m.reversed = v.Reversed
		m.on = v.On
		m.events = v.Events
		m.cleanup = v.Cleanup
	} else {
		setDur(m, 0.0)
	}

	return m
}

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
	if target, ok := m.obj.(TargetLifecycle); ok {
		target.ReleaseAnimation()
	}

	for c := m.first; c != nil; {
		next := c.next
		c.parent = nil
		c.prev, c.next = nil, nil
		c.Release() // the timeline's hold
		c = next
	}
	if m.cleanup != nil {
		m.cleanup()
	}
}

// Retain keeps a motion handle alive until a matching Release.
func (m *Motion) Retain() {
	if m != nil {
		m.refs++
	}
}

// Release drops a handle; the timeline keeps playing until completion or cancellation.
func (m *Motion) Release() {
	if m != nil {
		m.refs--
		if m.refs == 0 {
			motionFree(m)
		}
	}
}

// Durations and time.

// TotalDuration returns the duration in seconds including repeats and repeat delays.
func (m *Motion) TotalDuration() float64 {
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

// Duration returns the length of one iteration in seconds.
func (m *Motion) Duration() float64 {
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
	m.anchorLocal = clampD(localAt(m, pt), 0.0, m.TotalDuration())
	m.anchorParent = pt
}

// Tracks: values at a time.

func isLayoutProp(prop int) bool {
	return prop != PropOpacity && prop != PropColor && prop != PropBackgroundColor && prop != PropValue
}

func trackShape(in *Track) (ink, n, nk, at int, to bool) {
	ink = max(in.NKeys, 1)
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

	return ink, n, nk, at, to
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
		handed := m.claimTrack(t, ti)
		t.resolveValues(m.obj)
		if m.kind != MotionTweenKind {
			*t.ph = m.trackPhysics(t, handed)
			longest = max(longest, t.ph.duration)
		}
	}
	if m.kind != MotionTweenKind {
		setDur(m, longest) // a physics tween lasts until its slowest value settles
		if m.parent != nil && m.parent.timeline {
			timelineMeasure(m.parent)
		}
	}
}

func (t *track) resolveValues(obj Target) {
	cur, curUnit := t.initialValue(obj)

	for k := range t.nkeys {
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

			for c := range t.n {
				v[c] = base[c] + float32(t.rel[k])*v[c]
			}
		}
	}
}

func (t *track) eval(m *Motion, it, p float64) (out [4]float32) {
	if t.instant {
		p = 1.0
		it = m.dur
	}
	if m.kind != MotionTweenKind {
		pos, _ := t.ph.eval(it)
		if m.kind == MotionInertiaKind || t.n == 1 {
			return [4]float32{pos}
		}
		a := t.values

		b := t.values[(t.nkeys-1)*t.n:]
		for c := range t.n {
			out[c] = a[c] + (b[c]-a[c])*pos
		}

		return out
	}
	if t.nkeys == 1 {
		copy(out[:t.n], t.values[:t.n])

		return out
	}
	if t.nkeys == 2 && t.times == nil && t.eases == nil { // from -> to: one ease, one lerp
		u := m.ease.Eval(float32(p))
		a := t.values

		b := t.values[t.n:]
		for c := range t.n {
			out[c] = a[c] + (b[c]-a[c])*u
		}

		return out
	}
	seg, u := t.segment(m, float32(p))
	a := t.values[seg*t.n:]

	b := t.values[(seg+1)*t.n:]
	for c := range t.n {
		out[c] = a[c] + (b[c]-a[c])*u
	}

	return out
}

func (t *track) segment(m *Motion, pf float32) (int, float32) {
	// the segment holding p (keyframe times are ascending)

	x := pf
	if t.eases == nil {
		x = m.ease.Eval(pf)
	}
	seg, u := t.segmentPosition(x)
	if t.eases != nil {
		u = t.eases[seg].Eval(clampF(u, 0.0, 1.0))
	}

	return seg, u
}

// Rendering.

func motionEmit(m *Motion, ev int) {
	if m.on != nil && m.events&ev != 0 {
		m.on(m, ev)
	}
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
		v := t.eval(m, it, p)
		if t.hasLast && v == t.last {
			continue // unchanged: no write, no redraw
		}
		t.last = v
		t.hasLast = true
		if m.obj != nil {
			m.obj.SetAnimationValue(t.prop, v[:t.n], t.unit)
		}
	}
}

// renderChild is one child of a timeline at the timeline's time it.
func renderChild(tl *Motion, c *Motion, it, prevIt float64) {
	c.Retain()
	if c.call { // a callback fires when the playhead crosses it, either way
		at := startInParent(c)
		forward := prevIt < at && it >= at
		backward := prevIt > at && it <= at
		initial := !tl.rendered && it >= at && at == 0
		if forward || backward || initial {
			c.fn(c, EvMotionComplete)
		}
	} else {
		renderMotion(c, localAt(c, it), false)
	}
	c.Release()
}

// renderTimeline walks the children in order; callbacks may edit the timeline.
func renderTimeline(tl *Motion, it, prevIt float64) {
	if tl.rendering {
		return
	}
	tl.rendering = true
	tl.Retain() // a callback can kill it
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
	tl.Release()
}

// renderMotion renders m at total time elapsed (clamped); force renders even when elapsed is unchanged.
func renderMotion(m *Motion, elapsed float64, force bool) {
	total := m.TotalDuration()
	elapsed = clampD(elapsed, 0.0, total)
	if !force && m.rendered && elapsed == m.t {
		return
	}
	if !force && m.renderUnobserved(elapsed) {
		return
	}

	prev := 0.0
	if m.rendered {
		prev = m.t
	}
	if !m.resolved && (elapsed > 0.0 || force) && !m.timeline {
		resolve(m)
	}
	it, iter := m.iterationTime(elapsed)
	prevIter := iter
	prevIt := -1.0
	if m.rendered {
		prevIt, prevIter = m.iterationTime(prev)
	}
	first := !m.rendered
	m.t = elapsed
	m.itTime = it
	if !m.started && (elapsed > 0.0 || elapsed >= total) {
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
	if elapsed >= total && (prev < total || first) {
		motionEmit(m, EvMotionComplete)
	}
	if elapsed <= 0.0 && prev > 0.0 {
		motionEmit(m, EvMotionReverseComplete)
	}
}

// Placing motions in timelines.

func animRoot() *Motion {
	if animState.root == nil {
		animState.root = newMotion(nil)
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
		i := len(animState.run) - 1
		last := animState.run[i]
		animState.run[i] = nil
		animState.run = animState.run[:i]
		if m.run < len(animState.run) {
			animState.run[m.run] = last
			last.run = m.run
		}
		m.parent = nil
		m.Release() // the global timeline's hold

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
	m.Release() // the parent's hold
}

// timelineMeasure is a timeline's duration: where its last child ends.
func timelineMeasure(tl *Motion) {
	if tl == animState.root {
		return
	}
	end := 0.0
	open := false

	for c := tl.first; c != nil; c = c.next {
		total := c.TotalDuration()
		// a child that repeats forever counts as one iteration, and the timeline plays on
		open = open || total >= never
		span := total
		if total >= never {
			span = c.dur
		}
		end = max(end, startInParent(c)+span/c.ts)
	}
	tl.open = open
	setDur(tl, end)
}

// place puts m in tl starting (local 0) at at.
func place(tl, m *Motion, at float64) {
	m.Retain() // the parent's hold, taken before letting go of the old one
	detach(m)
	m.anchorParent = at
	m.anchorLocal = 0.0
	if m.reversed { // a reversed motion starts at its end
		m.anchorLocal = m.TotalDuration()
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
	if animState.clock != nil && !animState.hostClock && !animState.inTick && !Active() {
		Tick(animState.clock())
	}
	place(animRoot(), m, animState.rootTime+delay)
}

// LabelTime returns the label's position in seconds or -1 if absent.
func (tl *Motion) LabelTime(name string) float64 {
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
	p = scanExponent(s, p)
	if p >= 64 {
		return 0, s, false
	}
	v, _ := strconv.ParseFloat(s[:p], 64)

	return v, s[p:], isFinite64(v)
}

// readOffset is the offset that ends a position, all of s.
func readOffset(s string, bare bool) (amount float64, percent, ok bool) {
	sign := 1.0
	if len(s) >= 2 && (s[0] == '+' || s[0] == '-') && s[1] == '=' {
		if s[0] == '-' {
			sign = -1.0
		}
		s = s[2:]
	} else if !bare {
		return 0, false, false
	}
	n, rest, ok := scanPlainNumber(s)
	if !ok {
		return 0, false, false
	}
	percent = strings.HasPrefix(rest, "%")
	if percent {
		rest = rest[1:]
	}

	return sign * n, percent, rest == ""
}

func labelNameOK(s string) bool {
	if s == "" {
		return false
	}
	c := s[0]
	letter := c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
	if !letter && c != '_' {
		return false
	}

	for i := range len(s) {
		c = s[i]
		word := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '.' ||
			c == '-'
		if !word {
			return false
		}
	}

	return true
}

// position parses a timeline position and rejects trailing input.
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
	rs, rdur := tl.recentSpan()
	base := end
	off := ""
	name := ""
	fresh := false // a label to make at the end

	switch {
	case pos[0] == '<' || pos[0] == '>':
		base = rs
		if pos[0] == '>' {
			base = rs + rdur
		}
		off = pos[1:]
	case len(pos) >= 2 && (pos[0] == '+' || pos[0] == '-') && pos[1] == '=':
		off = pos
	default: // a label, maybe with "+=1" / "-=1" after it
		name, off = splitLabel(pos)
		if name == "" {
			return -1
		}
		base = tl.LabelTime(name)
		if base < 0.0 {
			if !labelNameOK(name) {
				return -1.0
			}
			base = end // New labels default to the end.
			fresh = true
		}
	}
	at, ok := offsetPosition(base, rdur, off, pos[0] == '<' || pos[0] == '>')
	if !ok {
		return -1
	}
	if fresh {
		labelAdd(tl, name, end)
	}

	return saneTime(at)
}

func offsetPosition(base, duration float64, off string, relative bool) (float64, bool) {
	if off == "" {
		return base, true
	}
	amount, percent, ok := readOffset(off, relative)
	if percent {
		amount = amount / 100 * duration
	}

	return base + amount, ok
}

func splitLabel(pos string) (string, string) {
	op := 0
	for op < len(pos) && ((pos[op] != '+' && pos[op] != '-') || op+1 >= len(pos) || pos[op+1] != '=') {
		op++
	}
	if op == 0 || op >= 64 {
		return "", ""
	}

	return pos[:op], pos[op:]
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

// Add places child on the timeline and returns its start time in seconds or -1 for an invalid position.
func (tl *Motion) Add(child *Motion, pos string) float64 {
	if tl == nil || child == nil || !tl.timeline {
		return 0
	}
	if tl.killed || child.killed { // killed stays killed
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
	// Adding a child restarts a finished or empty timeline.
	if tl.parent == nil && tl != animState.root && !tl.paused && !tl.killed {
		ensurePlaced(tl)
	}

	return at
}

// Label names a timeline position and returns its time in seconds or -1 for an invalid position.
func (tl *Motion) Label(name, pos string) float64 {
	if tl == nil || name == "" || !tl.timeline {
		return 0.0
	}
	at := position(tl, pos)
	if at < 0.0 {
		return -1.0
	}

	return labelAdd(tl, name, at)
}

// Call schedules fn when playback crosses pos in either direction.
func (tl *Motion) Call(fn MotionFn, cleanup func(), pos string) float64 {
	if tl == nil || fn == nil {
		if cleanup != nil {
			cleanup()
		}

		return 0.0
	}
	c := newMotion(nil)
	c.call = true
	c.fn = fn
	c.cleanup = cleanup
	at := tl.Add(c, pos)
	c.Release() // the timeline holds it

	return at
}

func (m *Motion) claimTrack(t *track, ti int) float32 {
	// overwrite: another motion driving this property stops driving it
	var d *driver
	if m.overwrite != OverwriteNone {
		d = driverFind(m.obj, t.prop)
	}
	var handed float32
	if d != nil && d.m != nil && d.m != m {
		handed = d.m.Velocity(t.prop)
		d.m.tracks[d.track].killed = true
		if d.m.on != nil && d.m.events&EvMotionInterrupt != 0 {
			d.m.on(d.m, EvMotionInterrupt)
		}
	}
	if m.overwrite != OverwriteNone {
		driverSet(m.obj, t.prop, m, ti)
	}

	return handed
}

func (m *Motion) trackPhysics(t *track, handed float32) physics {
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

	return newPhysics(m.kind, &s, &in, from, to)
}

// iterationTime is the iteration and the time in it for a total time.
func (m *Motion) iterationTime(elapsed float64) (float64, int) {
	if m.open { // nothing ends it: the time is the time
		return elapsed, 0
	}
	cycle := m.dur + m.rdelay
	iter := 0
	if cycle > 0.0 {
		n := elapsed * m.invCycle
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
	it := elapsed - float64(iter)*cycle
	it = min(it, m.dur)
	if m.yoyo && iter&1 != 0 {
		it = m.dur - it
	}

	return it, iter
}

func (m *Motion) renderUnobserved(elapsed float64) bool {
	running := m.rendered && m.resolved && m.started
	if !running || m.timeline || m.on != nil {
		return false
	}
	it, iter := m.iterationTime(elapsed)
	m.t = elapsed
	m.itTime = it
	m.iteration = iter
	renderTween(m, it)

	return true
}

func (tl *Motion) recentSpan() (float64, float64) {
	r := tl.recent
	if r == nil {
		return tl.dur, 0
	}
	start := startInParent(r)
	span := r.TotalDuration()
	if span >= never {
		span = r.dur
	}

	return start, span / r.ts
}

// Making motions.

// DefaultMotionVars returns settings for a half-second tween with automatic overwrite.
func DefaultMotionVars() MotionVars {
	var v MotionVars
	v.Duration = 0.5
	v.TimeScale = 1.0
	v.Ease, _ = ParseEase("power1.out")
	v.Spring = DefaultSpring()
	v.Inertia = DefaultInertia(0.0)
	v.Overwrite = OverwriteAuto

	return v
}

// trackValid is a track the engine can read: values for every key, finite.
func trackValid(in *Track) bool {
	if in.Values == nil || in.NKeys < 1 || in.NKeys > 65536 {
		return false
	}
	if in.N < 1 || in.N > 4 {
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

	for i := range in.NKeys * in.N {
		if !isFinite32(in.Values[i]) {
			return false
		}
	}

	return true
}

// physicsSane is a spring or inertia from outside: NaN and infinity are the defaults.
func physicsSane(v *MotionVars) {
	ds := DefaultSpring()
	s := &v.Spring
	s.Stiffness = finiteOr32(s.Stiffness, ds.Stiffness)
	s.Damping = finiteOr32(s.Damping, ds.Damping)
	s.Mass = finiteOr32(s.Mass, ds.Mass)
	s.Velocity = finiteOr32(s.Velocity, 0.0)
	s.RestDelta = finiteOr32(s.RestDelta, 0.0)
	s.RestSpeed = finiteOr32(s.RestSpeed, 0.0)

	di := DefaultInertia(0.0)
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

// Tween animates properties of a comparable target, typically a pointer.
func Tween(obj Target, tracks []Track, vars *MotionVars) *Motion {
	obj = targetOwner(obj)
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

	m := newMotion(v)
	m.obj = obj
	if obj != nil {
		objLink(m)
	}
	if target, ok := obj.(TargetLifecycle); ok {
		target.RetainAnimation()
	}
	m.initTracks(v, tracks)
	if v.Kind == MotionTweenKind {
		setDur(m, saneTime(v.Duration))
	} else {
		setDur(m, 0.0)
	}
	if v.Kind != MotionTweenKind {
		resolve(m) // physics: the duration comes from the distance
	}
	delay := saneDelay(v.Delay)
	startNow(m, delay) // A negative delay starts playback partway through.
	if v.Immediate || (m.dur == 0.0 && delay <= 0.0) {
		renderMotion(m, localAt(m, animState.rootTime), true)
	}

	return m
}

func (m *Motion) initTracks(v *MotionVars, tracks []Track) {
	m.ease = v.Ease
	m.kind = v.Kind
	m.spring = v.Spring
	m.inertia = v.Inertia
	m.overwrite = v.Overwrite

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
			t.current[nk-1] = 1 // End at the current value.
		}
		if in.Rel != nil {
			t.rel = make([]int8, nk)
			copy(t.rel[at:at+ink], in.Rel[:ink])
		}
		if in.Times != nil && in.NKeys == nk {
			t.times = slices.Clone(in.Times[:nk])
		}
		if in.Eases != nil && in.NKeys == nk && nk > 1 {
			t.eases = slices.Clone(in.Eases[:nk-1])
		}
		t.instant = animState.reduced && isLayoutProp(t.prop)
		if v.Kind != MotionTweenKind {
			t.ph = &physics{}
		}
	}
}

// Timeline creates a motion that schedules child motions and callbacks.
func Timeline(vars *MotionVars) *Motion {
	m := newMotion(vars)
	m.timeline = true
	setDur(m, 0.0)
	delay := 0.0
	if vars != nil {
		delay = saneTime(vars.Delay)
	}
	startNow(m, delay)

	return m
}

// StaggerOffsets returns each target's start delay in seconds.
func StaggerOffsets(s *Stagger, count int) []float64 {
	if s == nil || count <= 0 {
		return nil
	}
	grid := s.GridRows > 0 && s.GridCols > 0
	cols, rows := count, 1
	if grid {
		cols, rows = s.GridCols, s.GridRows
	}
	ox, oy := s.origin(grid, cols, rows)

	offsets := make([]float64, count)
	dmax := 0.0

	for i := range count {
		d := s.distance(i, count, grid, cols, rows, ox, oy)
		offsets[i] = d
		dmax = max(dmax, d)
	}
	eased := s.Ease.Kind != EaseKindLinear

	for i := range count {
		f := 0.0
		if dmax > 0.0 {
			f = offsets[i] / dmax
		}
		if eased {
			f = float64(s.Ease.Eval(float32(f)))
		}
		if s.Amount > 0.0 {
			offsets[i] = saneTime(f * s.Amount)
		} else {
			offsets[i] = saneTime(f * dmax * s.Each)
		}
	}

	return offsets
}

func (s *Stagger) origin(grid bool, cols, rows int) (float64, float64) {
	from := s.From
	if from == "" {
		from = "start"
	}
	// the origin, in grid units (x along a row, y down the rows)
	ox, oy := 0.0, 0.0

	switch from {
	case "center":
		ox = float64(cols-1) * 0.5
		oy = float64(rows-1) * 0.5
	case "end":
		ox = float64(cols - 1)
		oy = float64(rows - 1)

	case "edges", "random":
		return 0, 0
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

	return ox, oy
}

func (s *Stagger) distance(i, count int, grid bool, cols, rows int, ox, oy float64) float64 {
	ax := strings.HasPrefix(s.Axis, "x")
	ay := strings.HasPrefix(s.Axis, "y")
	x, y := float64(i), 0.0
	if grid {
		x = float64(i % cols)
		y = float64(i / cols)
	}
	var d float64

	switch s.From {
	case "random":
		h := uint32(i)*2654435761 ^ 0x5bd1e995
		h ^= h >> 15
		d = float64(h&0xffff) / 65535.0 * float64(count-1)
	case "edges":
		ex := math.Min(x, float64(cols)-1-x)

		ey := 0.0
		if grid {
			ey = math.Min(y, float64(rows)-1-y)
		}

		switch {
		case ax:
			d = ex
		case ay:
			d = ey
		case grid:
			d = math.Min(ex, ey)
		default:
			d = ex
		}
	default:
		dx, dy := x-ox, y-oy

		switch {
		case ax:
			d = math.Abs(dx)
		case ay:
			d = math.Abs(dy)
		default:
			d = math.Sqrt(dx*dx + dy*dy)
		}
	}

	return d
}

func (t *track) initialValue(obj Target) ([4]float32, int) {
	cur := [4]float32{0, 0, 0, 1}

	curUnit := t.unit
	for k := range t.nkeys {
		if (t.current == nil || t.current[k] == 0) && (t.rel == nil || t.rel[k] == 0) {
			continue
		}
		if obj != nil {
			if value, unit, ok := obj.AnimationValue(t.prop); ok {
				cur, curUnit = value, unit
			} else if unit == UnitColor {
				curUnit = unit
			}
		}
		break
	}

	return cur, curUnit
}

func (t *track) segmentPosition(x float32) (int, float32) {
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
		switch {
		case !(fk >= 0.0):
			seg = 0
		case fk >= float32(t.nkeys-2):
			seg = t.nkeys - 2
		default:
			seg = int(fk)
		}
		u = fk - float32(seg)
	}

	return seg, u
}

func scanExponent(s string, p int) int {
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

	return p
}
