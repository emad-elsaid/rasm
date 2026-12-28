// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"math/bits"
	"slices"
	"sort"
	"time"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Number includes named numeric types such as time.Duration.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Spline interpolates the middle samples at t; integer samples use a segment-relative origin.
type Spline func(before, from, to, after, t float64) float64

type timedKey[T Number] struct {
	previous *timedKey[T]
	time     float64
	value    T
	count    int
}

type path[T Number] struct {
	keys     []T
	times    []float64
	curve    Curve
	segments []Curve
	spline   Spline
}

type numericTrack[T Number] struct {
	path[T]

	set     func(T)
	last    T
	written bool
	lo, hi  T
}

// Animation is a reusable preset whose builder methods return independent definitions.
type Animation[T Number] struct {
	path[T]

	get             func() T
	set             func(T)
	key             any
	from, to        T
	hasFrom, hasTo  bool
	invalidKeys     bool
	invalidSegments bool
	timed           *timedKey[T]
	vars            MotionVars
	essential       bool
}

// CatmullRom matches tangents in segment coordinates; unequal durations can change velocity at a key.
func CatmullRom(a, b, c, d, t float64) float64 {
	scale := 1.0
	if max(math.Abs(a), math.Abs(b), math.Abs(c), math.Abs(d)) > math.MaxFloat64/32 {
		scale = 32
		a, b, c, d = a/scale, b/scale, c/scale, d/scale
	}

	return scale * (b + t*0.5*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a))))
}

// New starts an unbound preset. Bind it with Setter before playing.
func New[T Number]() Animation[T] {
	return Animation[T]{vars: DefaultMotionVars()}
}

// Setter animates set from zero unless From or keyframes specify a start.
func Setter[T Number](set func(T)) Animation[T] {
	return New[T]().Setter(set)
}

// Bind reads get at Play for a single destination without an explicit From.
func Bind[T Number](get func() T, set func(T)) Animation[T] {
	return New[T]().Bind(get, set)
}

// Value reads and writes ptr and uses its address as the replacement key.
func Value[T Number](ptr *T) Animation[T] {
	return Bind(func() T { return *ptr }, func(v T) { *ptr = v }).Key(ptr)
}

// Setter binds a preset to a new destination.
func (a Animation[T]) Setter(set func(T)) Animation[T] {
	return a.Bind(nil, set)
}

// Bind sets the destination and an optional getter for the starting value.
func (a Animation[T]) Bind(get func() T, set func(T)) Animation[T] {
	a.set = set
	a.get = get

	return a
}

// Key replaces the previous animation with this comparable key on the same player.
func (a Animation[T]) Key(key any) Animation[T] {
	a.key = key
	a.vars.Overwrite = OverwriteAuto

	return a
}

// From sets the start of a two-value animation.
func (a Animation[T]) From(v T) Animation[T] {
	a.from, a.hasFrom = v, true

	return a
}

// To sets the destination, replacing any keyframes.
func (a Animation[T]) To(v T) Animation[T] {
	a.keys, a.times, a.timed = nil, nil, nil
	a.to, a.hasTo = v, true
	a.invalidKeys = !isFinite64(float64(v))

	return a
}

// Keyframes sets equally spaced values including both endpoints.
func (a Animation[T]) Keyframes(values ...T) Animation[T] {
	if len(values) == 1 {
		return a.To(values[0])
	}

	a.hasTo = false
	a.keys = slices.Clone(values)
	a.times = nil
	a.timed = nil
	a.invalidKeys = false

	for _, v := range a.keys {
		if !isFinite64(float64(v)) {
			a.invalidKeys = true

			break
		}
	}

	return a
}

// At appends a keyframe. Times must increase from zero through one.
func (a Animation[T]) At(t float64, v T) Animation[T] {
	count := 1
	if a.timed != nil {
		count += a.timed.count
	}

	if t != 1 || a.hasTo || len(a.keys) != 0 {
		a.timed = &timedKey[T]{previous: a.timed, time: t, value: v, count: count}

		return a
	}

	a.keys = make([]T, count)
	a.times = make([]float64, count)
	a.keys[count-1], a.times[count-1] = v, t
	a.invalidKeys = !isFinite64(float64(v))

	for k := a.timed; k != nil; k = k.previous {
		if !isFinite64(float64(k.value)) || !(k.time < a.times[k.count]) {
			a.invalidKeys = true
		}

		a.keys[k.count-1], a.times[k.count-1] = k.value, k.time
	}

	a.timed = nil
	a.invalidKeys = a.invalidKeys || a.times[0] != 0

	return a
}

// Duration sets the length of one iteration. Physics determines its own duration.
func (a Animation[T]) Duration(d time.Duration) Animation[T] {
	a.vars.Duration = d

	return a
}

// Delay offsets the start. Negative delays start partway through playback.
func (a Animation[T]) Delay(d time.Duration) Animation[T] {
	a.vars.Delay = d

	return a
}

// Repeat adds n iterations. A negative count repeats forever.
func (a Animation[T]) Repeat(n int) Animation[T] {
	a.vars.Repeat = n

	return a
}

// Yoyo alternates forward and reverse iterations.
func (a Animation[T]) Yoyo() Animation[T] {
	a.vars.Yoyo = true

	return a
}

// Ease applies a curve to the whole animation.
func (a Animation[T]) Ease(curve Curve) Animation[T] {
	a.curve = curve

	return a
}

// Segments assigns one easing curve per keyframe interval.
func (a Animation[T]) Segments(curves ...Curve) Animation[T] {
	a.segments = slices.Clone(curves)
	a.invalidSegments = slices.Contains(a.segments, nil)

	return a
}

// Spline replaces linear interpolation between keyframe values.
func (a Animation[T]) Spline(s Spline) Animation[T] {
	a.spline = s

	return a
}

// Spring moves between two values until the spring settles.
func (a Animation[T]) Spring(stiffness, damping float32) Animation[T] {
	a.vars.Kind = MotionSpringKind
	a.vars.Spring.Stiffness = stiffness
	a.vars.Spring.Damping = damping

	return a
}

// Essential keeps playback moving when the player requests reduced motion.
func (a Animation[T]) Essential() Animation[T] {
	a.essential = true

	return a
}

// Options replaces timing, easing, physics, callbacks, and overwrite mode.
func (a Animation[T]) Options(v MotionVars) Animation[T] {
	a.vars = v
	a.curve = nil

	return a
}

// Play starts a motion to release after use, or runs Cleanup and returns nil on invalid input.
func (a Animation[T]) Play(clock Clock) *Motion {
	var s Scope

	if clock != nil && a.prepare() {
		s = clock.scope()
	}

	if s.player == nil || !validID(s.owner) {
		if a.vars.Cleanup != nil {
			a.vars.Cleanup()
		}

		return nil
	}

	m := s.player.newMotion(&a.vars)

	m.obj = s.owner
	m.essential = a.essential

	lo, hi := numberBounds[T]()

	m.track = &numericTrack[T]{path: a.path, set: a.set, lo: lo, hi: hi}

	if a.vars.Overwrite != OverwriteNone {
		m.key = a.key
	}

	if m.obj != nil {
		objLink(m)
	}

	if target, ok := m.obj.(TargetLifecycle); ok {
		target.RetainAnimation()
	}

	if a.vars.Kind != MotionTweenKind && !a.physics(m) {
		m.Release()

		return nil
	}

	m.claim()

	if !m.killed {
		startNow(m, a.vars.Delay)

		if a.vars.Immediate || (m.dur == 0 && a.vars.Delay <= 0) {
			renderMotion(m, localAt(m, m.player.rootTime), true)
		}
	}

	return m
}

// Map keys containing NaN cannot be looked up or removed.
func validID(id any) bool {
	switch id {
	case id:
		return true
	default:
		return false
	}
}

func (a *Animation[T]) prepare() bool {
	if a.vars.Overwrite != OverwriteNone && !validID(a.key) {
		return false
	}

	if a.timed != nil || a.set == nil || !a.hasTo && len(a.keys) == 0 {
		return false
	}

	if a.invalidKeys || a.invalidSegments {
		return false
	}

	if a.hasTo {
		if !a.hasFrom && a.get != nil {
			a.from = a.get()
		}

		if !isFinite64(float64(a.from)) {
			return false
		}

		a.keys = []T{a.from, a.to}
	}

	if a.vars.Kind != MotionTweenKind && len(a.keys) != 2 {
		return false
	}

	if a.vars.Kind == MotionSpringKind && !isFinite64(distance(a.keys[0], a.keys[1])) {
		return false
	}

	if a.curve == nil {
		a.curve = a.vars.Ease.animationCurve()
	}

	return len(a.segments) == 0 || len(a.segments) == len(a.keys)-1
}

func (a *Animation[T]) physics(m *Motion) bool {
	v := &a.vars

	velocity := float64(v.Spring.Velocity)
	if v.Kind == MotionInertiaKind {
		velocity = float64(v.Inertia.Velocity)
	}

	physicsSane(v)

	if !isFinite64(velocity) {
		velocity = 0
	} else if old := m.player.drivers[m.key]; old != nil && velocity == 0 {
		old.Retain()

		velocity = old.playbackVelocity(m.timeScale)
		old.Release()

		if m.player.drivers[m.key] != old || !isFinite64(velocity) {
			return false
		}
	}

	span := distance(a.keys[0], a.keys[1])
	model := newPhysics(v, float64(a.keys[0]), span, velocity)

	if !isFinite64(model.to) {
		return false
	}

	m.physics, m.dur = &model, model.duration

	return true
}

func (a *path[T]) interval(t float64) (int, float64) {
	if len(a.segments) == 0 {
		return a.segment(curveProgress(a.curve, t))
	}

	i, u := a.segment(t)

	return i, curveProgress(a.segments[i], u)
}

func (a *path[T]) displacement(start, end float64) float64 {
	if len(a.keys) == 2 && a.spline == nil && len(a.segments) == 0 && a.curve == EaseOut {
		span := distance(a.keys[0], a.keys[1])
		if isFinite64(span) {
			return (float64(easeOut(float32(end))) - float64(easeOut(float32(start)))) * span
		}
	}

	i, u := a.interval(start)
	j, v := a.interval(end)

	if i == j && a.spline == nil {
		span := distance(a.keys[i], a.keys[i+1])
		if isFinite64(span) {
			return (v - u) * span
		}
	}

	x, dx := a.offset(i, u)
	y, dy := a.offset(j, v)

	return distance(x, y) + dy - dx
}

func (a *path[T]) offset(i int, u float64) (T, float64) {
	origin := a.keys[i]
	if a.spline == nil {
		next := a.keys[i+1]
		delta := u * distance(origin, next)

		if !isFinite64(delta) {
			return 0, floatLerp(float64(origin), float64(next), u)
		}

		return origin, delta
	}

	if T(1)/T(2) != 0 {
		origin = 0
	}

	before := distance(origin, a.keys[max(i-1, 0)])
	x := distance(origin, a.keys[i])
	y := distance(origin, a.keys[i+1])
	after := distance(origin, a.keys[min(i+2, len(a.keys)-1)])

	return origin, a.spline(before, x, y, after, u)
}

func (a *path[T]) segment(t float64) (int, float64) {
	n := len(a.keys) - 1
	if n == 1 {
		return 0, t
	}

	if a.times == nil {
		x := t * float64(n)
		i := scalar.Clamp(int(x), 0, n-1)

		return i, x - float64(i)
	}

	i := sort.Search(n, func(i int) bool { return a.times[i+1] > t })

	i = min(i, n-1)

	return i, (t - a.times[i]) / (a.times[i+1] - a.times[i])
}

func (a *numericTrack[T]) tweenValue(it, dur time.Duration) T {
	t := 1.0
	if dur > 0 {
		t = float64(it) / float64(dur)
	}

	if T(1)/T(2) == 0 && a.spline == nil && (len(a.segments) > 0 || linearCurve(a.curve)) {
		return a.integerValue(it, dur, t)
	}

	i, u := a.interval(t)
	x, y := a.keys[i], a.keys[i+1]

	if u == 0 {
		return x
	}

	if u == 1 {
		return y
	}

	if a.spline != nil {
		return a.shift(a.offset(i, u))
	}

	if x == y {
		return x
	}

	if T(1)/T(2) != 0 {
		return T(floatLerp(float64(x), float64(y), u))
	}

	if u < 0 || u > 1 {
		return a.shift(x, distance(x, y)*u)
	}

	return integerLerp(x, y, u)
}

// Preserve the clock's exact fraction instead of rounding progress before multiplication.
func (a *numericTrack[T]) integerValue(it, dur time.Duration, t float64) T {
	if dur <= 0 || it < 0 || it >= dur {
		i, u := a.segment(t)

		return a.integerSegment(i, u, 0, 0)
	}

	if len(a.keys) == 2 {
		return a.integerSegment(0, t, uint64(it), uint64(dur))
	}

	if a.times == nil {
		hi, lo := bits.Mul64(uint64(it), uint64(len(a.keys))-1)
		index, rem := bits.Div64(hi, lo, uint64(dur))

		return a.integerSegment(int(min(index, math.MaxInt)), float64(rem)/float64(dur), rem, uint64(dur))
	}

	i, u := a.segment(t)
	local, span := segmentClock(it, dur, a.times[i], a.times[i+1])

	if local < 0 && i > 0 {
		local, span = segmentClock(it, dur, a.times[i-1], a.times[i])
		if span > 0 {
			i--
		}
	}

	if span <= 0 || local < 0 || local > span {
		return a.integerSegment(i, u, 0, 0)
	}

	return a.integerSegment(i, float64(local)/float64(span), uint64(local), uint64(span))
}

func (a *numericTrack[T]) integerSegment(i int, u float64, it, dur uint64) T {
	x, y := a.keys[i], a.keys[i+1]
	if len(a.segments) > 0 && !linearCurve(a.segments[i]) {
		u = curveProgress(a.segments[i], u)
		if u < 0 || u > 1 {
			return a.shift(x, distance(x, y)*u)
		}

		return integerLerp(x, y, u)
	}

	if dur == 0 {
		return integerLerp(x, y, u)
	}

	hi, lo := bits.Mul64(uint64(max(x, y))-uint64(min(x, y)), it)
	whole, rem := bits.Div64(hi, lo, dur)

	return roundedInteger(x, y, whole, 2*rem, dur)
}

// Recover simple fractions such as 1/3 without treating nearby key times as equal.
func keyFraction(t float64) (numerator, denominator int64) {
	a, b, c, d := int64(0), int64(1), int64(1), int64(0)

	for x := t; x < 1<<26; x = 1 / (x - math.Floor(x)) {
		n := int64(math.Floor(x))

		a, b, c, d = c, d, a+n*c, b+n*d

		if d > 1<<26 {
			break
		}

		if float64(c)/float64(d) == t {
			return c, d
		}
	}

	return 0, 0
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}

	return a
}

// Increase clock precision only when a key falls between ticks.
func segmentClock(it, dur time.Duration, from, to float64) (elapsed, duration time.Duration) {
	for tick, length := it, dur; length > 0 && length < 1<<53; tick, length = tick*10, length*10 {
		start, end := scaleTime(length, from), scaleTime(length, to)
		if float64(start)/float64(length) == from && float64(end)/float64(length) == to {
			return tick - start, end - start
		}
	}

	a, b := keyFraction(from)
	c, d := keyFraction(to)

	if b == 0 || d == 0 {
		return 0, 0
	}

	den := b / gcd(b, d) * d
	scale := den / gcd(den, int64(dur))

	if int64(dur) > math.MaxInt64/scale {
		return 0, 0
	}

	start, end := int64(dur)*scale/b*a, int64(dur)*scale/d*c

	return time.Duration(int64(it)*scale - start), time.Duration(end - start)
}

func (a *numericTrack[T]) write(m *Motion, it time.Duration, force bool) {
	var value T

	switch {
	case it < 0:
		value = a.keys[0]
	case it == m.dur && m.physics != nil && m.physics.kind == MotionSpringKind:
		value = a.keys[len(a.keys)-1]
	case m.physics == nil:
		seeks := m.seeks

		value = a.tweenValue(it, m.dur)

		if m.seeks != seeks {
			return
		}
	case it == 0 && m.dur > 0:
		value = a.keys[0]
	default:
		pos := m.physics.position(it)

		if m.physics.bouncing(it) {
			value = a.convert(pos)
		} else {
			value = a.shift(a.keys[0], pos)
		}
	}

	if m.killed || !force && a.written && a.last == value {
		return
	}

	a.last, a.written = value, true
	a.set(value)
}

func (a *numericTrack[T]) convert(v float64) T {
	if T(1)/T(2) != 0 {
		return T(v)
	}

	v = math.Round(v)
	if v >= float64(a.hi) {
		return a.hi
	}

	if v <= float64(a.lo) {
		return a.lo
	}

	return T(v)
}

func (a *numericTrack[T]) shift(x T, delta float64) T {
	if T(1)/T(2) != 0 {
		return a.convert(float64(x) + delta)
	}

	whole, frac := math.Modf(delta)
	if frac == 0.5 && float64(x) < -whole || frac == -0.5 && float64(x) > -whole {
		delta = whole
	}

	if delta >= 0 {
		if delta >= 1<<64 {
			return a.hi
		}

		return T(uint64(x) + min(uint64(a.hi)-uint64(x), uint64(math.Round(delta))))
	}

	if delta <= -(1 << 64) {
		return a.lo
	}

	return T(uint64(x) - min(uint64(x)-uint64(a.lo), uint64(math.Round(-delta))))
}

func numberBounds[T Number]() (lower, upper T) {
	var lo, hi T

	if T(1)/T(2) == 0 {
		for next := T(1); next > hi; next = next*2 + 1 {
			hi = next
		}

		if hi+1 < 0 {
			lo = hi + 1
		}
	}

	return lo, hi
}

func floatLerp(x, y, u float64) float64 {
	if (u < 0 || u > 1) && math.Signbit(x) == math.Signbit(y) {
		value := math.FMA(u, y-x, x)
		if !isFinite64(value) && isFinite64(u*y) {
			return math.FMA(1-u, x, u*y)
		}

		if !isFinite64(value) && isFinite64((1-u)*x) {
			return math.FMA(u, y, (1-u)*x)
		}

		return value
	}

	return (1-u)*x + u*y
}

// integerLerp rounds the exact product of a 64-bit span and a binary fraction.
func integerLerp[T Number](x, y T, u float64) T {
	span := uint64(max(x, y)) - uint64(min(x, y))
	f, exp := math.Frexp(u)
	hi, lo := bits.Mul64(span, uint64(f*(1<<53)))
	shift := 53 - exp

	if shift > 117 {
		return x
	}

	sticky := false

	if shift > 64 {
		shift -= 64

		sticky = lo != 0
		hi, lo = 0, hi
	}

	whole := hi<<(64-shift) | lo>>shift
	frac := lo << (64 - shift)

	const half = uint64(1) << 63

	if sticky {
		frac |= 1
	}

	return roundedInteger(x, y, whole, frac, half)
}

func roundedInteger[T Number](x, y T, whole, frac, half uint64) T {
	if x > y {
		v := T(uint64(x) - whole)
		if frac > half || frac == half && v <= 0 {
			v--
		}

		return v
	}

	v := T(uint64(x) + whole)
	if frac > half || frac == half && v >= 0 {
		v++
	}

	return v
}

func distance[T Number](x, y T) float64 {
	if T(1)/T(2) != 0 {
		return float64(y) - float64(x)
	}

	if y < x {
		return -float64(uint64(x) - uint64(y))
	}

	return float64(uint64(y) - uint64(x))
}
