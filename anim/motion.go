//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// never is the total duration of a motion repeating forever.
const never = time.Duration(math.MaxInt64)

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

// MotionFn receives a motion and the event it triggered.
type MotionFn func(m *Motion, event int)

// MotionVars configures playback, interpolation and callbacks for a motion.
type MotionVars struct {
	Duration    time.Duration // defaults to 500 ms
	Delay       time.Duration // time before it starts (negative: partway in)
	Repeat      int           // -1 forever; else at most MaxMotionRepeat
	RepeatDelay time.Duration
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
	Each      time.Duration
	Amount    time.Duration
	From      string
	FromIndex int
	GridRows  int
	GridCols  int
	Axis      string
	Ease      Ease
}

type track struct {
	prop, n, nkeys, unit int
	killed               bool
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
	time time.Duration
}

// Motion controls playback of a tween or timeline.
type Motion struct {
	player                                 *Player
	timeline, call, paused, reversed, yoyo bool
	rendered, started, killed, resolved    bool
	olinked, open, rendering               bool
	suspended                              bool
	refs                                   int
	stamp                                  uint32
	edits                                  uint32
	run                                    int
	repeat, kind, events                   int
	iteration                              int64
	anchorParent, anchorLocal              time.Duration
	lastTick                               time.Duration
	ts                                     float64
	dur, rdelay                            time.Duration
	t, itTime                              time.Duration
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

func driverSet(obj Target, prop int, m *Motion, track int) {
	m.player.drivers[driverKey{obj: obj, prop: prop}] = &driver{m: m, track: track}
}

func driverDrop(m *Motion, track int) {
	t := &m.tracks[track]
	k := driverKey{obj: m.obj, prop: t.prop}
	d := m.player.drivers[k]

	if d != nil && d.m == m && d.track == track {
		delete(m.player.drivers, k)
	}
}

func (p *Player) objEntryFor(obj Target) *objEntry {
	if e := p.objs[obj]; e != nil {
		return e
	}

	e := &objEntry{}

	p.objs[obj] = e

	return e
}

func objLink(m *Motion) {
	e := m.player.objEntryFor(m.obj)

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
	} else if e := m.player.objs[m.obj]; e != nil {
		e.head = m.onext
		if m.onext == nil {
			delete(m.player.objs, m.obj)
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

func scaleTime(d time.Duration, scale float64) time.Duration {
	if scale == 1 || d == 0 {
		return d
	}

	n := math.Round(float64(d) * scale)
	if n >= float64(never) {
		return never
	}

	if n <= -float64(never) {
		return -never
	}

	return time.Duration(n)
}

func addTime(a, b time.Duration) time.Duration {
	if b > 0 && a > never-b {
		return never
	}

	if b < 0 && a < math.MinInt64-b {
		return math.MinInt64
	}

	return a + b
}

func saneTime(t time.Duration) time.Duration {
	return max(t, 0)
}

// ClampRepeat caps finite repeats, mapping negatives and infinity to -1 and NaN to zero.
func ClampRepeat(repeat float64) int {
	if math.IsNaN(repeat) {
		return 0
	}

	if repeat < 0.0 || math.IsInf(repeat, 1) {
		return -1
	}

	if repeat >= float64(MaxMotionRepeat) {
		return MaxMotionRepeat
	}

	return int(repeat)
}

// Normalize clamps motion settings and reports whether the original time scale was finite.
func (v *MotionVars) Normalize() bool {
	ok := isFinite64(v.TimeScale)

	v.Duration = saneTime(v.Duration)
	v.RepeatDelay = saneTime(v.RepeatDelay)
	v.Repeat = max(-1, v.Repeat)

	if !ok || v.TimeScale <= 0 {
		v.TimeScale = 1.0
	}

	return ok
}

// MotionDefaults returns a duration and easing based on key count and customization.
func MotionDefaults(nkeys int, custom bool) (duration time.Duration, ease Ease) {
	duration = 300 * time.Millisecond
	if nkeys > 1 {
		duration = 800 * time.Millisecond
	}

	if !custom && nkeys <= 1 {
		return duration, EaseBezier(0.25, 0.1, 0.35, 1.0)
	}

	ease, _ = ParseEase("easeInOut")

	return duration, ease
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

func freeTracks(m *Motion) {
	for i := range m.tracks {
		if !m.tracks[i].killed {
			driverDrop(m, i)
		}
	}
}

func motionFree(m *Motion) {
	delete(m.player.live, m)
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

// TotalDuration returns the full playback span, capped at math.MaxInt64 for overflow or endless playback.
func (m *Motion) TotalDuration() time.Duration {
	if m == nil {
		return 0
	}

	if m.endless() {
		return never
	}

	return m.iterationPosition(int64(m.repeat), m.dur)
}

// Duration returns the length of one iteration.
func (m *Motion) Duration() time.Duration {
	if m == nil {
		return 0
	}

	return m.dur
}

// startInParent is where this motion starts in its parent's time (local 0).
func startInParent(m *Motion) time.Duration {
	dir := 1.0
	if m.reversed {
		dir = -1.0
	}

	return addTime(m.anchorParent, scaleTime(m.anchorLocal, -dir/m.ts))
}

func parentTime(m *Motion) time.Duration {
	if m.parent != nil && m.parent != m.player.root {
		return m.parent.itTime
	}

	return m.player.rootTime
}

func localAt(m *Motion, pt time.Duration) time.Duration {
	if m.paused {
		return m.anchorLocal
	}

	dir := 1.0
	if m.reversed {
		dir = -1.0
	}

	delta := addTime(pt, -max(m.anchorParent, -never))

	return addTime(m.anchorLocal, scaleTime(delta, dir*m.ts))
}

func reanchor(m *Motion) {
	pt := parentTime(m)

	m.anchorLocal = min(max(localAt(m, pt), 0), m.TotalDuration())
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

	var longest time.Duration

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
		m.dur = longest // a physics tween lasts until its slowest value settles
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

func (t *track) eval(m *Motion, it time.Duration, p float64) (out [4]float32) {
	if isLayoutProp(t.prop) && m.player.ReducedMotion() {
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

func renderTween(m *Motion, it time.Duration) {
	p := 1.0
	if m.dur > 0 {
		p = float64(it) / float64(m.dur)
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
func renderChild(tl *Motion, c *Motion, it, prevIt time.Duration, force bool) {
	c.Retain()

	if c.call { // a callback fires when the playhead crosses it, either way
		at := startInParent(c)
		forward := prevIt < at && it >= at
		backward := prevIt > at && it <= at
		initial := !tl.rendered && it >= at && at == 0

		if forward || backward || initial {
			c.fn(c, EvMotionComplete)
		}
	} else if force || c.visible(nil) || tl.atEnd(tl.t) {
		local := localAt(c, it)
		renderMotion(c, local, force && (local >= 0 || c.started))
	}

	c.Release()
}

// renderTimeline walks the children in order; callbacks may edit the timeline.
func renderTimeline(tl *Motion, it, prevIt time.Duration, force bool) {
	if tl.rendering {
		return
	}

	tl.rendering = true
	tl.Retain() // a callback can kill it

	tl.player.pass++

	pass := tl.player.pass

	for c := tl.first; c != nil; {
		next := c.next
		edits := tl.edits

		c.stamp = pass
		renderChild(tl, c, it, prevIt, force)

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
func renderMotion(m *Motion, elapsed time.Duration, force bool) {
	total := m.TotalDuration()

	elapsed = min(max(elapsed, 0), total)

	if !force && ((m.rendered && elapsed == m.t) || m.renderUnobserved(elapsed)) {
		return
	}

	var prev time.Duration

	if m.rendered {
		prev = m.t
	}

	if !m.resolved && (elapsed > 0 || force) && !m.timeline {
		resolve(m)
	}

	it, iter := m.iterationTime(elapsed)
	prevIter := iter
	prevIt := time.Duration(-1)

	if m.rendered {
		prevIt, prevIter = m.iterationTime(prev)
	}

	first := !m.rendered

	m.t = elapsed
	m.itTime = it
	m.iteration = iter

	if !m.started && (elapsed > 0 || elapsed >= total) {
		m.started = true
		motionEmit(m, EvMotionStart)
	}

	if m.timeline {
		renderTimeline(m, it, prevIt, force)
	} else if m.resolved {
		renderTween(m, it)
	}

	m.rendered = true
	motionEmit(m, EvMotionUpdate)

	if iter != prevIter {
		motionEmit(m, EvMotionRepeat)
	}

	if elapsed >= total && (prev < total || first) && !m.endless() {
		motionEmit(m, EvMotionComplete)
	}

	if elapsed <= 0 && prev > 0 {
		motionEmit(m, EvMotionReverseComplete)
	}
}

// Placing motions in timelines.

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

func linkChild(tl, c *Motion) {
	if tl == tl.player.root {
		c.parent = tl
		c.run = len(tl.player.run)
		tl.player.run = append(tl.player.run, c)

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

	if p == m.player.root { // swap and pop
		i := len(m.player.run) - 1
		last := m.player.run[i]

		m.player.run[i] = nil
		m.player.run = m.player.run[:i]

		if m.run < len(m.player.run) {
			m.player.run[m.run] = last
			last.run = m.run
		}

		m.parent = nil
		m.Release() // the root timeline's hold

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
	if tl == tl.player.root {
		return
	}

	var end time.Duration

	open := false

	for c := tl.first; c != nil; c = c.next {
		open = open || c.endless()
		end = max(end, addTime(startInParent(c), c.parentSpan()))
	}

	tl.open = open
	tl.dur = end
}

// place puts m in tl starting (local 0) at at.
func place(tl, m *Motion, at time.Duration) {
	m.Retain() // the parent's hold, taken before letting go of the old one
	detach(m)

	m.suspended = false
	m.lastTick = m.player.rootTime
	m.anchorParent = at
	m.anchorLocal = 0

	if m.reversed { // a reversed motion starts at its end
		m.anchorLocal = m.TotalDuration()
	}

	linkChild(tl, m)

	tl.recent = m
	if tl != m.player.root {
		timelineMeasure(tl)
	} else {
		wake(m)
	}
}

func startNow(m *Motion, delay time.Duration) {
	// nothing ran: frames didn't tick the clock, so it's behind; a motion starts now
	if m.player.clock != nil && !m.player.hostClock && !m.player.inTick && !m.player.Active() {
		m.player.Tick(m.player.clock())
	}

	place(m.player.animRoot(), m, addTime(m.player.rootTime, delay))
}

// LabelTime returns the label's position or -1 if absent.
func (tl *Motion) LabelTime(name string) time.Duration {
	if tl == nil {
		return -1
	}

	for i := range tl.labels {
		if tl.labels[i].name == name {
			return tl.labels[i].time
		}
	}

	return -1
}

func labelAdd(tl *Motion, name string, at time.Duration) time.Duration {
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
func position(tl *Motion, pos string) time.Duration {
	end := tl.dur
	if pos == "" {
		return end
	}

	if n, rest, ok := scanPlainNumber(pos); ok && (rest == "" || rest == "%") {
		if rest == "%" {
			return saneTime(scaleTime(end, n/100)) // a share of the timeline
		}

		return saneTime(scaleTime(time.Second, n)) // an absolute time
	}

	rs, rdur := tl.recentSpan()
	base := end

	var off string

	name := ""
	fresh := false // a label to make at the end

	switch {
	case pos[0] == '<' || pos[0] == '>':
		base = rs
		if pos[0] == '>' {
			base = addTime(rs, rdur)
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
		if base < 0 {
			if !labelNameOK(name) {
				return -1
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

func offsetPosition(base, duration time.Duration, off string, relative bool) (time.Duration, bool) {
	if off == "" {
		return base, true
	}

	amount, percent, ok := readOffset(off, relative)
	if percent {
		return addTime(base, scaleTime(duration, amount/100)), ok
	}

	return addTime(base, scaleTime(time.Second, amount)), ok
}

func splitLabel(pos string) (string, string) {
	op := 0
	for op < len(pos) && ((pos[op] != '+' && pos[op] != '-') || op+1 >= len(pos) || pos[op+1] != '=') {
		op++
	}

	if op == 0 {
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

		place(m.player.animRoot(), m, addTime(m.player.rootTime, scaleTime(m.t, -dir/m.ts)))

		m.anchorLocal = m.t
		m.anchorParent = m.player.rootTime
	}
}

// Add places child on the timeline and returns its start time or -1 for a different player or invalid position.
func (tl *Motion) Add(child *Motion, pos string) time.Duration {
	if tl == nil || child == nil || !tl.timeline {
		return 0
	}

	if tl.player != child.player {
		return -1
	}

	if tl.killed || child.killed { // killed stays killed
		return 0
	}

	// a timeline can't be its own ancestor: it would recurse forever
	for a := tl; a != nil; a = a.parent {
		if a == child {
			return 0
		}
	}

	at := position(tl, pos)
	if at < 0 {
		return -1
	}

	place(tl, child, at)

	// Adding a child restarts a finished or empty timeline.
	if tl.parent == nil && tl != tl.player.root && !tl.paused && !tl.killed {
		ensurePlaced(tl)
	}

	return at
}

// Label names a timeline position and returns its time or -1 for a different player or invalid position.
func (tl *Motion) Label(name, pos string) time.Duration {
	if tl == nil || name == "" || !tl.timeline {
		return 0
	}

	at := position(tl, pos)
	if at < 0 {
		return -1
	}

	return labelAdd(tl, name, at)
}

// Call schedules fn when playback crosses pos in either direction.
func (tl *Motion) Call(fn MotionFn, cleanup func(), pos string) time.Duration {
	if tl == nil || fn == nil {
		if cleanup != nil {
			cleanup()
		}

		return 0
	}

	c := tl.player.newMotion(nil)

	c.call = true
	c.fn = fn
	c.cleanup = cleanup

	at := tl.Add(c, pos)
	c.Release() // the timeline holds it

	return at
}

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

// Seek renders at the given time, clamped to the motion.
func (m *Motion) Seek(at time.Duration) bool {
	if m == nil || m.killed {
		return true
	}

	ensurePlaced(m)

	m.anchorParent = parentTime(m)
	m.anchorLocal = min(max(at, 0), m.TotalDuration())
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
	m.Seek(0)
	wake(m)
}

// SetProgress seeks within the current iteration using a fraction clamped to [0, 1].
func (m *Motion) SetProgress(progress float64) bool {
	if !isFinite64(progress) {
		return false
	}

	if m != nil {
		iter := m.iteration
		it := scaleTime(m.dur, clampD(progress, 0, 1))

		if m.yoyo && iter&1 != 0 {
			it = m.dur - it
		}

		m.Seek(m.iterationPosition(iter, it))
	}

	return true
}

// SetTotalProgress seeks across all repeats, or one iteration for endless playback.
func (m *Motion) SetTotalProgress(progress float64) bool {
	if !isFinite64(progress) {
		return false
	}

	if m != nil {
		m.Seek(scaleTime(m.playbackSpan(), clampD(progress, 0, 1)))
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

		m.ts = scale
		if m.parent != nil && m.parent.timeline {
			timelineMeasure(m.parent)
		}
	}

	return true
}

// Complete pauses at the end, or after one iteration for endless playback.
func (m *Motion) Complete() {
	if m != nil && !m.killed {
		m.Seek(m.playbackSpan())

		m.paused = true
	}
}

// Kill stops the motion and its children in place and detaches them from their timelines.
func (m *Motion) Kill() {
	if m == nil || m.killed {
		return
	}

	m.killed = true
	objUnlink(m)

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

	return t >= 0 && (m.endless() || t < m.TotalDuration())
}

// Paused reports whether playback is suspended.
func (m *Motion) Paused() bool {
	return m != nil && m.paused
}

// Reversed reports whether playback runs backward.
func (m *Motion) Reversed() bool {
	return m != nil && m.reversed
}

// TotalTime returns the playhead position including repeats.
func (m *Motion) TotalTime() time.Duration {
	if m == nil {
		return 0
	}

	return m.t
}

// Time returns the playhead position within the current iteration.
func (m *Motion) Time() time.Duration {
	if m == nil {
		return 0
	}

	it, _ := m.iterationTime(m.t)

	return it
}

// Progress returns the fraction of the current iteration, or one for zero duration.
func (m *Motion) Progress() float64 {
	if m != nil && m.dur > 0 {
		return float64(m.Time()) / float64(m.dur)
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
		h := time.Second / 240
		a := max(0, it-h)
		b := min(m.dur, addTime(it, h))

		if b <= a || m.dur <= 0 {
			return 0.0
		}

		va := t.eval(m, a, float64(a)/float64(m.dur))
		vb := t.eval(m, b, float64(b)/float64(m.dur))

		return float32((float64(vb[0]) - float64(va[0])) / (b - a).Seconds() * m.ts)
	}

	return 0.0
}

func (m *Motion) claimTrack(t *track, ti int) float32 {
	// overwrite: another motion driving this property stops driving it
	var d *driver

	if m.overwrite != OverwriteNone {
		d = m.player.driverFind(m.obj, t.prop)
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
func (m *Motion) iterationTime(elapsed time.Duration) (time.Duration, int64) {
	if m.open { // nothing ends it: the time is the time
		return elapsed, 0
	}

	if elapsed == never && m.repeat > 0 {
		if m.yoyo && m.repeat&1 != 0 {
			return 0, int64(m.repeat)
		}

		return m.dur, int64(m.repeat)
	}

	if m.rdelay > never-m.dur {
		return min(elapsed, m.dur), 0
	}

	cycle := m.dur + m.rdelay

	var iter int64

	if cycle > 0 {
		iter = int64(elapsed / cycle)
		if m.repeat >= 0 {
			iter = min(iter, int64(m.repeat))
		}
	}

	it := elapsed - time.Duration(iter)*cycle

	it = min(it, m.dur)

	if m.yoyo && iter&1 != 0 {
		it = m.dur - it
	}

	return it, iter
}

func (m *Motion) renderUnobserved(elapsed time.Duration) bool {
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

func (m *Motion) atEnd(t time.Duration) bool {
	if m.reversed {
		return t <= 0
	}

	return !m.endless() && t >= m.TotalDuration()
}

func (m *Motion) endless() bool {
	return m.open || (m.repeat < 0 && (m.dur > 0 || m.rdelay > 0))
}

func (m *Motion) iterationPosition(iter int64, it time.Duration) time.Duration {
	if iter <= 0 {
		return it
	}

	cycle := addTime(m.dur, m.rdelay)
	if cycle > (never-it)/time.Duration(iter) {
		return never
	}

	return it + cycle*time.Duration(iter)
}

func (m *Motion) playbackSpan() time.Duration {
	if m.endless() {
		return m.dur
	}

	return m.TotalDuration()
}

func (m *Motion) parentSpan() time.Duration {
	span := m.playbackSpan()
	if m.ts == 1 {
		return span
	}

	ns := math.Ceil(float64(span) / m.ts)
	for ns < float64(never) {
		d := time.Duration(ns)
		if scaleTime(d, m.ts) >= span {
			return d
		}

		ns = math.Ceil(math.Nextafter(ns, math.Inf(1)))
	}

	return never
}

func (tl *Motion) recentSpan() (time.Duration, time.Duration) {
	r := tl.recent
	if r == nil {
		return tl.dur, 0
	}

	return startInParent(r), r.parentSpan()
}

// Making motions.

// DefaultMotionVars returns settings for a half-second tween with automatic overwrite.
func DefaultMotionVars() MotionVars {
	var v MotionVars

	v.Duration = 500 * time.Millisecond
	v.TimeScale = 1.0
	v.Ease, _ = ParseEase("power1.out")
	v.Spring = DefaultSpring()
	v.Inertia = DefaultInertia(0.0)
	v.Overwrite = OverwriteAuto

	return v
}

// trackValid is a track the engine can read: values for every key, finite.
func trackValid(in *Track) bool {
	if in.NKeys < 1 || in.N < 1 || in.N > 4 {
		return false
	}

	if in.NKeys > len(in.Values)/in.N {
		return false
	}

	if in.From && in.NKeys == math.MaxInt/in.N {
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
	in.Min = finiteOr32(in.Min, di.Min)
	in.Max = finiteOr32(in.Max, di.Max)

	in.BounceStiffness = finiteOr32(in.BounceStiffness, di.BounceStiffness)
	in.BounceDamping = finiteOr32(in.BounceDamping, di.BounceDamping)
	in.RestDelta = finiteOr32(in.RestDelta, di.RestDelta)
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

		if v.Kind != MotionTweenKind {
			t.ph = &physics{}
		}
	}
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

// StaggerOffsets returns each target's start delay.
func StaggerOffsets(s *Stagger, count int) []time.Duration {
	if s == nil || count <= 0 {
		return nil
	}

	grid := s.GridRows > 0 && s.GridCols > 0
	cols, rows := count, 1

	if grid {
		cols, rows = s.GridCols, s.GridRows
	}

	ox, oy := s.origin(grid, cols, rows)

	distances := make([]float64, count)
	dmax := 0.0

	for i := range count {
		d := s.distance(i, count, grid, cols, rows, ox, oy)

		distances[i] = d
		dmax = max(dmax, d)
	}

	offsets := make([]time.Duration, count)
	eased := s.Ease.Kind != EaseKindLinear

	for i := range count {
		f := 0.0
		if dmax > 0.0 {
			f = distances[i] / dmax
		}

		if eased {
			f = float64(s.Ease.Eval(float32(f)))
		}

		if s.Amount > 0 {
			offsets[i] = saneTime(scaleTime(s.Amount, f))
		} else {
			offsets[i] = saneTime(scaleTime(s.Each, f*dmax))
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
		h := indexHash(i) ^ 0x5bd1e995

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
		fk := float64(x) * float64(t.nkeys-1)
		switch {
		case !(fk >= 0.0):
			seg = 0
		case fk >= float64(t.nkeys-2):
			seg = t.nkeys - 2
		default:
			seg = int(fk)
		}

		u = float32(fk - float64(seg))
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
