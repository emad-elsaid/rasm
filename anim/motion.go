// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// MotionFn receives a motion and the event it triggered.
type MotionFn func(m *Motion, event int)

type label struct {
	name string
	time time.Duration
}

// Motion controls playback of a tween or timeline.
type Motion struct {
	player      *Player
	refs        int
	cleanup     func()
	killed      bool
	replay      bool // Finished motions reclaim their keys on the next render.
	ownerLinked bool

	paused, suspended, reversed  bool
	rendered, started, rendering bool
	yoyo, fromEnd                bool
	essential, snapped, sampling bool
	timeline, open, dirty, call  bool

	stamp uint32 // Last traversal pass that visited this child.
	edits uint32 // Child list changes restart traversal.
	seeks uint32 // Reentrant seeks invalidate the outer render.

	repeat                    int
	iteration                 int64
	anchorParent, anchorLocal time.Duration
	lastTick                  time.Duration
	timeScale                 float64
	dur, rdelay               time.Duration
	totalTime, cycleTime      time.Duration

	events int
	on     MotionFn

	obj, key             any
	ownerPrev, ownerNext *Motion

	track   sampler
	physics *physics

	rootIndex           int
	parent, prev, next  *Motion
	first, last, recent *Motion
	labels              []label
	fn                  MotionFn
}

type visibility interface {
	AnimationVisible() bool
}

type sampler interface {
	displacement(start, end float64) float64
	write(motion *Motion, elapsed time.Duration, force bool)
}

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

func releaseDrivers(m *Motion) {
	dropDriver(m)

	m.replay = true

	for c := m.first; c != nil; c = c.next {
		releaseDrivers(c)
	}
}

func dropDriver(m *Motion) {
	if m.key != nil && m.player.drivers[m.key] == m {
		delete(m.player.drivers, m.key)
	}
}

func objLink(m *Motion) {
	head := m.player.objs[m.obj]

	m.ownerPrev = nil
	m.ownerNext = head

	if head != nil {
		head.ownerPrev = m
	}

	m.player.objs[m.obj] = m
	m.ownerLinked = true
}

func objUnlink(m *Motion) {
	if !m.ownerLinked {
		return
	}

	switch {
	case m.ownerPrev != nil:
		m.ownerPrev.ownerNext = m.ownerNext
	case m.ownerNext == nil:
		delete(m.player.objs, m.obj)
	default:
		m.player.objs[m.obj] = m.ownerNext
	}

	if m.ownerNext != nil {
		m.ownerNext.ownerPrev = m.ownerPrev
	}

	m.ownerPrev, m.ownerNext = nil, nil
	m.ownerLinked = false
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

func motionFree(m *Motion) {
	delete(m.player.live, m)
	objUnlink(m)
	dropDriver(m)

	if target, ok := m.obj.(TargetLifecycle); ok {
		target.ReleaseAnimation()
	}

	m.killed = true
	for m.first != nil {
		detach(m.first)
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

	if m.dirty {
		old := m.dur

		m.dur, m.open, m.dirty = 0, false, false

		for c := m.first; c != nil; c = c.next {
			m.include(c)
		}

		m.rebaseTimeline(old)

		if m.reversed && !m.rendered && !m.rendering {
			anchorEnd(m)
		}
	}

	return m.dur
}

// startInParent is where playback begins in the parent's time.
func startInParent(m *Motion) time.Duration {
	offset := m.anchorLocal
	if m.fromEnd && m.endless() {
		offset -= reverseOrigin(m.dur)
	}

	if m.reversed {
		offset = m.playbackSpan() - offset
	}

	return addTime(m.anchorParent, scaleTime(offset, -1/m.timeScale))
}

func parentTime(m *Motion) time.Duration {
	if m.parent != nil && m.parent != m.player.root {
		return m.parent.Time()
	}

	return m.player.rootTime
}

func localAt(m *Motion, pt time.Duration) time.Duration {
	if m.dirty && (m.fromEnd || m.reversed && !m.rendered) {
		m.Duration()
	}

	if m.paused {
		return m.anchorLocal
	}

	delta := addTime(pt, -max(m.anchorParent, -never))
	if m.timeScale == 1 && !m.reversed {
		return addTime(m.anchorLocal, delta)
	}

	dir := 1.0
	if m.reversed {
		dir = -1.0
	}

	local := addTime(m.anchorLocal, scaleTime(delta, dir*m.timeScale))
	if local == 0 && float64(delta)*dir*m.timeScale < -float64(m.anchorLocal) {
		return -1
	}

	return local
}

func reanchor(m *Motion) {
	pt := parentTime(m)

	if m.rendering {
		m.anchorLocal = m.totalTime
	} else {
		m.anchorLocal = scalar.Clamp(localAt(m, pt), 0, m.TotalDuration())
	}

	m.anchorParent = pt
}

func motionEmit(m *Motion, ev int) {
	if !m.killed && m.on != nil && m.events&ev != 0 {
		m.events &^= ev
		m.on(m, ev)

		m.events |= ev
	}
}

func renderTween(m *Motion, it time.Duration, force, restoring bool) {
	if m.track == nil || m.killed {
		return
	}

	reduced := !m.essential && m.player.ReducedMotion()
	active := m.started && it >= 0 || restoring

	if reduced && (active || m.snapped && m.reentering()) {
		it = m.dur
		m.snapped = true
	} else {
		m.snapped = false
	}

	m.track.write(m, it, force)
}

// renderChild is one child of a timeline at the timeline's time it.
func renderChild(tl *Motion, c *Motion, it, prevIt time.Duration, force bool) {
	c.Retain()
	defer c.Release()

	if c.call {
		renderCall(c, it)

		return
	}

	if !force && (c.paused || !c.visible(nil) && !tl.atEnd(tl.totalTime)) {
		return
	}

	renderPlaced(c, it, prevIt, force)
}

func renderPlaced(c *Motion, it, prevIt time.Duration, force bool) {
	local := it
	if it >= 0 {
		local = localAt(c, it)
	}

	before := local < 0
	waiting := false

	if c.reversed && it >= 0 {
		waiting = local < 0 && it < prevIt
		before = it < startInParent(c)
		local = max(local, 0)
	}

	if before && !c.rendered && it >= 0 && prevIt >= startInParent(c) {
		local = localAt(c, startInParent(c))
		before = false
	}

	if before && !c.rendered && !c.rendering {
		if force {
			c.seeks++
		}

		return
	}

	if before && c.replay && (!c.started || prevIt < startInParent(c)) {
		return
	}

	if c.resetReverseEntry(prevIt) && before && it >= 0 {
		c.restorePosition(c.iterationPosition(0, c.playbackSpan()))

		return
	}

	replaying := c.replay && c.started && !force && prevIt >= 0
	if replaying && c.atEnd(local) && c.atEnd(localAt(c, prevIt)) {
		return
	}

	if c.needsRewind(prevIt, local) && !rewind(c, force) {
		return
	}

	if !waiting || c.rendered {
		renderMotion(c, local, force)
	}
}

// Rewind displayed children while keeping the playhead before the zero-time boundary.
func rewind(m *Motion, force bool) bool {
	prev, prevIt := m.totalTime, m.cycleTime
	m.seeks++

	parent, seeks := m.parent, m.seeks
	rendering, paused, reversed := m.rendering, m.paused, m.reversed

	m.rendering = true
	m.totalTime, m.cycleTime, m.iteration = 0, 0, 0
	m.rendered = false

	if m.timeline && prev == 0 {
		for child := m.first; child != nil; child = child.next {
			if !child.paused {
				resetPlayback(child, true)
			}
		}
	}

	if m.timeline {
		renderTimeline(m, -1, prevIt, force)
	} else if m.track != nil {
		renderTween(m, -1, true, false)
	}

	if m.seeks == seeks {
		motionEmit(m, EvMotionUpdate)
	}

	if m.seeks == seeks && m.started {
		m.started = false
		if prev > 0 {
			motionEmit(m, EvMotionReverseComplete)
		}
	}

	m.rendering = rendering
	if !paused && m.paused {
		m.rendered = true
	}

	return m.parent == parent && m.seeks == seeks && !m.killed && m.paused == paused && m.reversed == reversed
}

func renderCall(c *Motion, it time.Duration) {
	at := startInParent(c)
	forward := c.lastTick < at && it >= at
	backward := c.lastTick > at && it <= at

	c.lastTick = it
	if !c.rendering && (forward || backward) {
		c.rendering = true
		c.fn(c, EvMotionComplete)

		c.rendering = false
	}
}

// renderTimeline walks the children in order; callbacks may edit the timeline.
func renderTimeline(tl *Motion, it, prevIt time.Duration, force bool) {
	tl.Retain() // a callback can kill it

	tl.player.pass++

	pass := tl.player.pass
	seeks := tl.seeks

	first := func() *Motion { return tl.first }
	next := func(c *Motion) *Motion { return c.next }

	if it < prevIt {
		first = func() *Motion { return tl.last }
		next = func(c *Motion) *Motion { return c.prev }
	}

	for c := first(); c != nil; {
		sibling := next(c)
		edits := tl.edits

		c.stamp = pass
		renderChild(tl, c, it, prevIt, force)

		if tl.seeks != seeks || tl.killed {
			break
		}

		if tl.edits != edits {
			sibling = first()
			for sibling != nil && sibling.stamp == pass {
				sibling = next(sibling)
			}
		}

		c = sibling
	}

	tl.Release()
}

func hasObservers(m *Motion, backward, both bool) bool {
	const playback = EvMotionStart | EvMotionUpdate | EvMotionComplete

	both = both || m.yoyo && m.repeat != 0

	for c := m.first; c != nil; c = c.next {
		if c.paused {
			continue
		}

		observed := c.events&playback != 0 || c.repeat != 0 && c.events&EvMotionRepeat != 0
		reverse := backward != c.reversed

		observed = observed || (both || reverse) && c.events&EvMotionReverseComplete != 0

		handler := c.on != nil && observed && c.visible(nil)

		if c.call || handler || hasObservers(c, reverse, both) {
			return true
		}
	}

	return false
}

// Move callback cursors without firing them, including the phase of nested repeats.
func resetCalls(tl *Motion, pos time.Duration) {
	for c := tl.first; c != nil; c = c.next {
		if c.paused {
			continue
		}

		if c.call {
			c.lastTick = pos

			continue
		}

		if !c.timeline {
			if pos < 0 {
				c.started = false
			}

			continue
		}

		local := localAt(c, scalar.Clamp(pos, 0, tl.dur))

		c.totalTime = scalar.Clamp(local, 0, c.TotalDuration())
		c.cycleTime, c.iteration = c.iterationTime(c.totalTime)

		if pos < 0 && c.reversed && startInParent(c) > 0 {
			c.started = false
		} else if local > 0 || local == 0 && pos >= 0 {
			c.rendered = false
		}

		cursor := c.cycleTime
		if pos < 0 || pos > tl.dur || local < 0 {
			backward := (pos > tl.dur) != c.reversed

			cursor = -1
			if backward != (c.yoyo && c.iteration&1 != 0) {
				cursor = addTime(c.dur, 1)
			}
		}

		resetCalls(c, cursor)
	}
}

func renderRepeatCalls(tl *Motion, prevIter int64, prevIt, requested time.Duration) (time.Duration, bool) {
	elapsed, it, iter := tl.totalTime, tl.cycleTime, tl.iteration
	step, edge := int64(1), tl.dur

	if iter < prevIter {
		step, edge = -1, 0
	}

	seeks, paused, reversed := tl.seeks, tl.paused, tl.reversed
	parent, local := tl.anchorParent, tl.anchorLocal

	for i := prevIter; i != iter; i += step {
		if !hasObservers(tl, step < 0, false) {
			if !tl.yoyo && step > 0 {
				prevIt = -1
				resetCalls(tl, prevIt)
			}

			break
		}

		end := edge
		if tl.yoyo && i&1 != 0 {
			end = tl.dur - edge
		}

		dur := tl.dur

		tl.totalTime, tl.cycleTime, tl.iteration = tl.iterationPosition(i, edge), end, i
		renderTimeline(tl, end, prevIt, false)

		if tl.seeks != seeks || tl.killed {
			return prevIt, false
		}

		if tl.paused != paused || tl.reversed != reversed || tl.anchorParent != parent || tl.anchorLocal != local {
			return prevIt, false
		}

		if tl.Duration() != dur {
			tl.rendered = true
			renderObserved(tl, requested, tl.TotalDuration(), false)

			return prevIt, false
		}

		prevIt = end
		if !tl.yoyo {
			prevIt = addTime(tl.dur-end, -time.Duration(step))
			resetCalls(tl, prevIt)
		}
	}

	tl.totalTime, tl.cycleTime, tl.iteration = elapsed, it, iter

	return prevIt, true
}

// renderMotion renders m at total time elapsed (clamped); force renders even when elapsed is unchanged.
func renderMotion(m *Motion, elapsed time.Duration, force bool) {
	if elapsed < 0 && !m.rendered && !force && !m.reversed {
		return
	}

	if m.replay {
		if !m.reclaim() {
			return
		}

		force = force || !m.timeline || !m.started
	}

	if m.killed {
		return
	}

	if elapsed < 0 && m.parent != m.player.root {
		rewind(m, force)

		return
	}

	requested := elapsed
	total := m.TotalDuration()

	elapsed = scalar.Clamp(elapsed, 0, total)

	if force {
		if m.rendering && elapsed == m.totalTime {
			return
		}

		m.seeks++
	}

	unchanged := m.rendered && elapsed == m.totalTime && (m.started || m.totalTime == 0)
	if !force && (unchanged || m.renderUnobserved(elapsed)) {
		return
	}

	rendering := m.rendering

	m.rendering = true

	seeks := m.seeks
	renderObserved(m, requested, total, force)

	// A crossed callback can extend a nested timeline within the same tick.
	for m.timeline && requested > total && !m.killed && m.seeks == seeks {
		extended := m.TotalDuration()
		if extended <= total || m.totalTime >= min(requested, extended) || m.paused ||
			localAt(m, parentTime(m)) != requested {
			break
		}

		total = extended
		renderObserved(m, requested, total, false)
	}

	m.rendering = rendering
}

func previousIteration(m *Motion) (time.Duration, int64) {
	if !m.rendered && (m.cycleTime > 0 || m.iteration != 0) {
		return m.cycleTime, m.iteration
	}

	if !m.rendered || !m.started {
		return -1, 0
	}

	return m.cycleTime, m.iteration
}

func reverseEntry(m *Motion) (time.Duration, int64) {
	iter := int64(max(m.repeat, 0))
	pos := addTime(m.dur, 1)

	if m.yoyo && iter&1 != 0 {
		pos = -1
	}

	resetCalls(m, pos)

	return pos, iter
}

func renderObserved(m *Motion, requested, total time.Duration, force bool) {
	elapsed := scalar.Clamp(requested, 0, total)
	seeks, prev := m.seeks, m.totalTime
	it, iter := m.iterationTime(elapsed)
	prevIt, prevIter := previousIteration(m)
	first := prevIt < 0
	wasRunning := prev < total || first || !m.rendered && !m.started

	m.totalTime, m.cycleTime, m.iteration = elapsed, it, iter

	if !m.started && (elapsed > 0 || elapsed >= total) {
		m.started = true
		motionEmit(m, EvMotionStart)

		if m.seeks != seeks || m.killed {
			return
		}
	}

	if first && !m.rendered && m.backward() {
		prevIt, prevIter = reverseEntry(m)
	}

	if m.timeline && iter != prevIter {
		var ok bool

		prevIt, ok = renderRepeatCalls(m, prevIter, prevIt, requested)

		if !ok {
			return
		}
	}

	if m.timeline {
		renderTimeline(m, it, prevIt, force)
	} else {
		renderTween(m, it, force, prev > 0)
	}

	if m.seeks != seeks {
		return
	}

	m.rendered = true
	motionEmit(m, EvMotionUpdate)

	if m.seeks == seeks && iter != prevIter {
		motionEmit(m, EvMotionRepeat)
	}

	if m.seeks != seeks {
		return
	}

	if wasRunning && elapsed >= m.TotalDuration() && !m.endless() {
		motionEmit(m, EvMotionComplete)
	}

	if elapsed <= 0 && prev > 0 && m.started {
		motionEmit(m, EvMotionReverseComplete)
	}
}

// Placing motions in timelines.

func linkChild(tl, c *Motion) {
	if tl == tl.player.root {
		c.parent = tl
		c.rootIndex = len(tl.player.run)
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

	if p == m.player.root {
		m.player.removeRoot(m.rootIndex)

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

	p.invalidateSpan()

	m.Release() // the parent's hold
}

func anchorEnd(m *Motion) {
	m.fromEnd = m.endless()
	if m.fromEnd {
		m.anchorLocal = reverseOrigin(m.dur) + m.dur
	} else {
		m.anchorLocal = m.TotalDuration()
	}
}

// place puts m in tl starting (local 0) at at.
func place(tl, m *Motion, at time.Duration) {
	m.Retain() // the parent's hold, taken before letting go of the old one
	detach(m)

	m.suspended = false
	m.lastTick = m.player.rootTime
	m.fromEnd = false
	m.anchorParent = at
	m.anchorLocal = 0

	if m.reversed {
		anchorEnd(m)
	}

	linkChild(tl, m)

	if tl != m.player.root {
		old := tl.dur

		tl.recent = m
		tl.include(m)

		if !tl.dirty {
			tl.rebaseTimeline(old)
		}

		tl.parent.invalidateSpan()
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
func (m *Motion) LabelTime(name string) time.Duration {
	if m == nil {
		return -1
	}

	for i := range m.labels {
		if m.labels[i].name == name {
			return m.labels[i].time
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
	if pos == "" {
		return tl.Duration()
	}

	if n, rest, ok := scanPlainNumber(pos); ok && (rest == "" || rest == "%") {
		if rest == "%" {
			return saneTime(scaleTime(tl.Duration(), n/100)) // a share of the timeline
		}

		return saneTime(scaleTime(time.Second, n)) // an absolute time
	}

	end := tl.Duration()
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

func splitLabel(pos string) (label, offset string) {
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
	if m.killed || m == m.player.root {
		return
	}

	if m.parent != nil {
		ensurePlaced(m.parent)

		return
	}

	if m.key != nil {
		m.claim()

		if m.killed || m.parent != nil {
			return
		}
	}

	dir := 1.0
	if m.reversed {
		dir = -1.0
	}

	place(m.player.animRoot(), m, addTime(m.player.rootTime, scaleTime(m.totalTime, -dir/m.timeScale)))

	m.anchorLocal = m.totalTime
	m.anchorParent = m.player.rootTime
}

// Add places child on the timeline and returns its start time or -1 for a different player or invalid position.
func (m *Motion) Add(child *Motion, pos string) time.Duration {
	if m == nil || child == nil || !m.timeline {
		return 0
	}

	if m.player != child.player {
		return -1
	}

	if m.killed || child.killed { // killed stays killed
		return 0
	}

	// a timeline can't be its own ancestor: it would recurse forever
	for a := m; a != nil; a = a.parent {
		if a == child {
			return 0
		}
	}

	at := position(m, pos)
	if at < 0 {
		return -1
	}

	if child.replay {
		resetPlayback(child, false)
	}

	place(m, child, at)

	// Adding a child restarts a finished or empty timeline.
	if !m.paused {
		ensurePlaced(m)
	}

	if m.reversed && !m.rendered && !m.rendering {
		anchorEnd(m)
	}

	return at
}

// Label names a timeline position and returns its time or -1 for an invalid position.
func (m *Motion) Label(name, pos string) time.Duration {
	if m == nil || name == "" || !m.timeline {
		return 0
	}

	at := position(m, pos)
	if at < 0 {
		return -1
	}

	return labelAdd(m, name, at)
}

// Call schedules fn when playback crosses pos in either direction.
func (m *Motion) Call(fn MotionFn, cleanup func(), pos string) time.Duration {
	if m == nil || fn == nil {
		if cleanup != nil {
			cleanup()
		}

		return 0
	}

	c := m.player.newMotion(nil)

	c.call = true
	c.fn = fn
	c.cleanup = cleanup

	at := m.Add(c, pos)

	c.lastTick = -1

	if m.rendered {
		c.lastTick = m.cycleTime
	}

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
	m.parent.invalidateSpan()
	wake(m)
}

// Pause suspends playback at the current position.
func (m *Motion) Pause() {
	if m != nil && !m.paused {
		reanchor(m)

		m.paused = true
		m.parent.invalidateSpan()
	}
}

// Resume continues paused playback in its previous direction.
func (m *Motion) Resume() {
	if m != nil && m.paused && !m.killed {
		ensurePlaced(m)

		m.anchorParent = parentTime(m)
		m.paused = false
		m.parent.invalidateSpan()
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
	m.parent.invalidateSpan()
	wake(m)
}

// Seek renders at the given time, clamped to the motion.
func (m *Motion) Seek(at time.Duration) {
	m.seekTime(at, false)
}

// Restart starts forward playback from time zero.
func (m *Motion) Restart() {
	if m == nil || m.killed {
		return
	}

	if !m.rendering || m.totalTime != 0 {
		resetPlayback(m, false)
	} else {
		m.started = false
	}

	m.reversed = false
	m.paused = false
	m.Seek(0)
	wake(m)
}

func resetPlayback(m *Motion, repeat bool) {
	m.started = false
	m.snapped = repeat && m.snapped

	if m.call {
		m.lastTick = -1
	}

	for c := m.first; c != nil; c = c.next {
		resetPlayback(c, repeat)
	}
}

// SetProgress seeks within the current iteration using a fraction clamped to [0, 1].
func (m *Motion) SetProgress(progress float64) bool {
	if !isFinite64(progress) {
		return false
	}

	if m != nil {
		iter := m.iteration
		it := scaleTime(m.Duration(), scalar.Clamp(progress, 0, 1))

		if m.yoyo && iter&1 != 0 {
			it = m.dur - it
		}

		m.seekTime(m.iterationPosition(iter, it), true)
	}

	return true
}

// SetTotalProgress seeks across all repeats, or one iteration for endless playback.
func (m *Motion) SetTotalProgress(progress float64) bool {
	if !isFinite64(progress) {
		return false
	}

	if m != nil {
		it := scaleTime(m.playbackSpan(), scalar.Clamp(progress, 0, 1))
		m.seekTime(m.iterationPosition(0, it), true)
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

		m.timeScale = scale
		m.parent.invalidateSpan()
	}

	return true
}

// Complete pauses at the end, or after one iteration for endless playback.
func (m *Motion) Complete() {
	if m != nil && !m.killed {
		m.seekTime(m.iterationPosition(0, m.playbackSpan()), true)

		m.paused = true
	}
}

// Cancel stops the motion and its children in place and detaches them from their timelines.
func (m *Motion) Cancel() {
	if m == nil || m.killed {
		return
	}

	m.killed = true
	objUnlink(m)

	dropDriver(m)

	for c := m.first; c != nil; {
		if c.killed {
			c = c.next

			continue
		}

		c.Cancel()

		c = m.first
	}

	detach(m)
}

// Active reports whether the motion is playing within its scheduled interval.
func (m *Motion) Active() bool {
	if m == nil || m.parent == nil || m.paused || m.killed {
		return false
	}

	return m.activeAt(localAt(m, parentTime(m)))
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

	return m.totalTime
}

// Time returns the playhead position within the current iteration.
func (m *Motion) Time() time.Duration {
	if m == nil {
		return 0
	}

	if !m.rendering && m.dirty {
		m.Duration()
	}

	return m.cycleTime
}

// Progress returns the fraction of the current iteration, or one for zero duration.
func (m *Motion) Progress() float64 {
	if m.Duration() > 0 {
		return float64(m.Time()) / float64(m.dur)
	}

	return 1.0
}

// TimeScale returns the playback speed multiplier.
func (m *Motion) TimeScale() float64 {
	if m == nil {
		return 1.0
	}

	return m.timeScale
}

// Velocity returns units per second, limited to the float32 range.
func (m *Motion) Velocity() float32 {
	return float32(scalar.Clamp(m.playbackVelocity(1), -math.MaxFloat32, math.MaxFloat32))
}

func (m *Motion) activeAt(t time.Duration) bool {
	end := m.TotalDuration()
	if t < 0 || t > end {
		return false
	}

	if t > 0 && (t < end || m.endless()) {
		return true
	}

	return end > 0 && m.backward() == (t > 0)
}

func (m *Motion) reentering() bool {
	for c := m; c.parent != nil; c = c.parent {
		if c.parent.cycleTime < startInParent(c) {
			return false
		}

		if c.parent.iteration > 0 {
			return true
		}
	}

	return false
}

func (m *Motion) resetReverseEntry(prevIt time.Duration) bool {
	if !m.reversed || m.started || !m.rendered || prevIt >= startInParent(m) {
		return false
	}

	m.rendered = false

	return true
}

// Restore displayed values during a repeat delay without crossing event boundaries.
func (m *Motion) restorePosition(at time.Duration) {
	m.totalTime = scalar.Clamp(at, 0, m.TotalDuration())
	m.cycleTime, m.iteration = m.iterationTime(m.totalTime)
	m.rendered, m.started = false, false

	if m.track != nil {
		renderTween(m, m.cycleTime, true, true)
	}

	edits, seeks := m.edits, m.seeks
	for c := m.first; c != nil; c = c.next {
		if c.call || c.paused || !c.visible(nil) {
			continue
		}

		c.Retain()
		c.restorePosition(localAt(c, m.cycleTime))
		c.Release()

		if m.edits != edits || m.seeks != seeks || m.killed {
			return
		}
	}
}

func (m *Motion) needsRewind(prevIt, local time.Duration) bool {
	if !m.timeline || !m.rendered || !m.started {
		return false
	}

	if m.totalTime != 0 || local < 0 {
		return false
	}

	if m.reversed {
		return prevIt > m.parent.dur
	}

	return prevIt < startInParent(m)
}

func (m *Motion) backward() bool {
	backward := m.reversed
	for p := m.parent; p != nil && p != m.player.root; p = p.parent {
		if p.reversed != (p.yoyo && p.iteration%2 != 0) {
			backward = !backward
		}
	}

	return backward
}

func (m *Motion) playbackVelocity(timeScale float64) float64 {
	if m == nil || m.track == nil || m.dur <= 0 || m.sampling {
		return 0
	}

	if !m.essential && m.player.ReducedMotion() {
		return 0
	}

	it, speed := m.sampleTime(m)
	if speed == 0 {
		return 0
	}

	if timeScale != 1 {
		speed /= timeScale
	}

	if m.physics != nil {
		return m.physics.rate(it, speed)
	}

	h := time.Second / 240
	a, b := max(0, it-h), min(m.dur, addTime(it, h))

	m.sampling = true
	defer func() { m.sampling = false }()

	delta := m.track.displacement(float64(a)/float64(m.dur), float64(b)/float64(m.dur))

	return delta * speed * (float64(time.Second) / float64(b-a))
}

func (m *Motion) sampleTime(child *Motion) (time.Duration, float64) {
	if m.parent == nil || m.paused || m.killed || m.suspended {
		return 0, 0
	}

	speed := 1.0
	pt := m.player.rootTime

	if m.parent != m.player.root {
		pt, speed = m.parent.sampleTime(m)
		if speed == 0 {
			return 0, 0
		}
	}

	t := localAt(m, pt)
	it, iter := t, int64(0)

	if m.rendering {
		t, it, iter = m.totalTime, m.cycleTime, m.iteration
	}

	if t < 0 || t == 0 && (m.reversed != (speed < 0)) {
		return 0, 0
	}

	if m.fromEnd || t >= m.firstSpan(child) {
		if !m.activeAt(t) {
			return 0, 0
		}

		if !m.rendering {
			it, iter = m.iterationTime(t)
		}

		if m.inRepeatDelay(t, iter) {
			return 0, 0
		}
	}

	if m.reversed != (m.yoyo && iter%2 != 0) {
		speed = -speed
	}

	return it, speed * m.timeScale
}

func (m *Motion) inRepeatDelay(t time.Duration, iter int64) bool {
	return m.rdelay > 0 && (m.repeat < 0 || iter != int64(m.repeat)) && t >= m.iterationPosition(iter, m.dur)
}

// A surviving child bounds the first iteration without a sibling scan.
func (m *Motion) firstSpan(child *Motion) time.Duration {
	if !m.dirty {
		return m.dur
	}

	if child.opensParent() {
		return never
	}

	return addTime(startInParent(child), child.parentSpan())
}

func (m *Motion) reclaim() bool {
	m.replay = false

	seeks := m.seeks
	m.claim()

	if m.seeks == seeks {
		return true
	}

	if !m.rendered && !m.killed {
		releaseDrivers(m)
	}

	return false
}

func (m *Motion) claim() {
	if m.killed || m.key == nil {
		return
	}

	old := m.player.drivers[m.key]

	m.player.drivers[m.key] = m

	if old == nil || old == m {
		return
	}

	old.Retain()

	motionEmit(old, EvMotionInterrupt)
	old.Cancel()
	old.Release()
}

func (m *Motion) seekTime(at time.Duration, withinIteration bool) {
	if m == nil || m.killed {
		return
	}

	ensurePlaced(m)

	m.anchorParent = parentTime(m)
	m.anchorLocal = scalar.Clamp(at, 0, m.TotalDuration())

	if m.fromEnd && !withinIteration && m.anchorLocal < reverseOrigin(m.dur) {
		m.fromEnd = false
	}

	m.parent.invalidateSpan()
	renderMotion(m, m.anchorLocal, true)
}

// Leave room for backward playback without inventing iterations before the start.
func reverseOrigin(dur time.Duration) time.Duration {
	return min(never/2, never-dur)
}

// iterationTime is the iteration and the time in it for a total time.
func (m *Motion) iterationTime(elapsed time.Duration) (time.Duration, int64) {
	if m.fromEnd {
		elapsed -= reverseOrigin(m.dur)
		if elapsed == m.dur {
			return elapsed, 0
		}
	}

	if elapsed == m.dur && m.repeat < 0 && m.backward() {
		for p := m.parent; p != nil; p = p.parent {
			if p.fromEnd {
				return elapsed, 0
			}
		}
	}

	if elapsed >= 0 && (m.open || elapsed < m.dur) {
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
	if it < 0 {
		it += cycle
		iter--
	}

	it = min(it, m.dur)

	if m.yoyo && iter&1 != 0 {
		it = m.dur - it
	}

	return it, iter
}

func (m *Motion) renderUnobserved(elapsed time.Duration) bool {
	running := m.rendered && m.started
	if !running || m.timeline || m.on != nil {
		return false
	}

	it, iter := m.iterationTime(elapsed)

	m.totalTime = elapsed
	m.cycleTime = it
	m.iteration = iter
	renderTween(m, it, false, false)

	return true
}

func (m *Motion) atEnd(t time.Duration) bool {
	if m.reversed {
		return t <= 0
	}

	return !m.endless() && t >= m.TotalDuration()
}

func (m *Motion) endless() bool {
	if m.dirty {
		m.Duration()
	}

	return m.open || (m.repeat < 0 && (m.dur > 0 || m.rdelay > 0))
}

func (m *Motion) iterationPosition(iter int64, it time.Duration) time.Duration {
	if m.fromEnd {
		it = addTime(reverseOrigin(m.dur), it)
		if iter < 0 {
			return it + addTime(m.dur, m.rdelay)*time.Duration(iter)
		}
	}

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
	if m.timeScale == 1 {
		return span
	}

	ns := math.Ceil(float64(span) / m.timeScale)
	for ns < float64(never) {
		d := time.Duration(ns)
		if scaleTime(d, m.timeScale) >= span {
			return d
		}

		ns = math.Ceil(math.Nextafter(ns, math.Inf(1)))
	}

	return never
}

func (m *Motion) opensParent() bool {
	return (!m.reversed || m.fromEnd) && m.endless()
}

func (m *Motion) include(c *Motion) {
	m.open = m.open || c.opensParent()
	m.dur = max(m.dur, addTime(startInParent(c), c.parentSpan()))
}

// A duration edit changes the previous phase, not the distance traveled.
func (m *Motion) rebaseTimeline(old time.Duration) {
	if m.fromEnd && !m.endless() {
		origin := reverseOrigin(old)

		m.anchorLocal = min(m.dur, max(0, m.anchorLocal-origin))
		m.totalTime = min(m.dur, max(0, m.totalTime-origin))
		m.fromEnd = false
	} else if old == m.dur || !m.rendered || m.rendering {
		return
	}

	prev := m.cycleTime

	m.cycleTime, m.iteration = m.iterationTime(m.totalTime)
	if m.cycleTime == prev {
		return
	}

	resetCalls(m, m.cycleTime)
}

// Defer rescanning siblings until a timeline's duration is needed.
func (m *Motion) invalidateSpan() {
	for ; m != nil && m.timeline && !m.dirty; m = m.parent {
		m.dirty = true
	}
}

func (m *Motion) recentSpan() (start, span time.Duration) {
	r := m.recent
	if r == nil {
		return m.dur, 0
	}

	return startInParent(r), r.parentSpan()
}

// physicsSane is a spring or inertia from outside: NaN and infinity are the defaults.
func physicsSane(v *MotionVars) {
	ds := DefaultSpring()
	s := &v.Spring

	s.Stiffness = finiteOr32(s.Stiffness, ds.Stiffness)
	s.Damping = finiteOr32(s.Damping, ds.Damping)
	s.Mass = finiteOr32(s.Mass, ds.Mass)
	s.RestDelta = finiteOr32(s.RestDelta, 0.0)
	s.RestSpeed = finiteOr32(s.RestSpeed, 0.0)

	di := DefaultInertia(0.0)
	in := &v.Inertia

	in.Power = finiteOr32(in.Power, di.Power)
	in.Min = finiteOr32(in.Min, di.Min)
	in.Max = finiteOr32(in.Max, di.Max)

	in.BounceStiffness = finiteOr32(in.BounceStiffness, di.BounceStiffness)
	in.BounceDamping = finiteOr32(in.BounceDamping, di.BounceDamping)
	in.RestDelta = finiteOr32(in.RestDelta, di.RestDelta)
}

func (m *Motion) visible(accept func(any) bool) bool {
	if m.first == nil {
		if target, ok := m.obj.(visibility); ok && !target.AnimationVisible() {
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
