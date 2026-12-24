// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"slices"
	"sort"
	"time"
)

// Number includes named numeric types such as time.Duration.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Spline interpolates between the middle two samples at fraction t.
type Spline func(before, from, to, after, t float64) float64

// CatmullRom passes through each keyframe with a continuous tangent.
func CatmullRom(a, b, c, d, t float64) float64 {
	return b + t*0.5*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a)))
}

// Animation describes a numeric animation. Each builder method returns a
// new definition, so a preset can drive several independent setters.
type Animation[T Number] struct {
	get       func() T
	set       func(T)
	key       any
	from      T
	hasFrom   bool
	keys      []T
	times     []float64
	curve     Curve
	segments  []Curve
	spline    Spline
	vars      MotionVars
	essential bool
}

// New starts an unbound preset. Bind it with Setter before playing.
func New[T Number]() Animation[T] {
	return Animation[T]{vars: DefaultMotionVars()}
}

// Setter animates set from zero unless From or keyframes specify a start.
func Setter[T Number](set func(T)) Animation[T] {
	return New[T]().Setter(set)
}

// Bind reads the starting value from get at Play unless From overrides it.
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
	return a.Keyframes(v)
}

// Keyframes sets equally spaced values including both endpoints.
func (a Animation[T]) Keyframes(values ...T) Animation[T] {
	a.keys = slices.Clone(values)
	a.times = nil

	return a
}

// At appends a keyframe. Times must increase from zero through one.
func (a Animation[T]) At(t float64, v T) Animation[T] {
	a.times = append(slices.Clip(a.times), t)
	a.keys = append(slices.Clip(a.keys), v)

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

// Options replaces timing, physics, and callbacks with the supplied settings.
func (a Animation[T]) Options(v MotionVars) Animation[T] {
	a.vars = v
	a.curve = nil

	return a
}

// Play starts a fresh motion or returns nil for an incomplete or invalid definition.
// Release the returned handle when finished with it. Playback retains its own reference.
func (a Animation[T]) Play(clock Clock) *Motion {
	if !a.prepare() {
		if a.vars.Cleanup != nil {
			a.vars.Cleanup()
		}

		return nil
	}

	s := clock.scope()
	m := s.player.newMotion(&a.vars)

	m.obj = s.owner
	m.essential = a.essential
	m.write = a.writer()
	m.sample = a.sample

	if m.obj != nil {
		objLink(m)
	}

	if target, ok := m.obj.(TargetLifecycle); ok {
		target.RetainAnimation()
	}

	velocity := m.claim(a.key, a.vars.Overwrite)
	if a.vars.Kind != MotionTweenKind {
		a.physics(m, velocity)
	}

	if !m.killed {
		startNow(m, a.vars.Delay)

		if a.vars.Immediate || (m.dur == 0 && a.vars.Delay <= 0) {
			renderMotion(m, localAt(m, m.player.rootTime), true)
		}
	}

	return m
}

func (a *Animation[T]) prepare() bool {
	if a.set == nil || len(a.keys) == 0 {
		return false
	}

	if len(a.keys) == 1 {
		if !a.hasFrom && a.get != nil {
			a.from = a.get()
		}

		a.keys = []T{a.from, a.keys[0]}
	}

	if a.vars.Kind != MotionTweenKind && len(a.keys) != 2 {
		return false
	}

	if a.curve == nil {
		a.curve = a.vars.Ease
	}

	for _, v := range a.keys {
		if !isFinite64(float64(v)) {
			return false
		}
	}

	for _, c := range a.segments {
		if c == nil {
			return false
		}
	}

	if len(a.segments) != 0 && len(a.segments) != len(a.keys)-1 {
		return false
	}

	return a.validTimes()
}

func (a *Animation[T]) validTimes() bool {
	if a.times == nil {
		return true
	}

	n := len(a.times)
	if n != len(a.keys) || a.times[0] != 0 || a.times[n-1] != 1 {
		return false
	}

	for i := 1; i < n; i++ {
		if !(a.times[i] > a.times[i-1]) {
			return false
		}
	}

	return true
}

func (a *Animation[T]) physics(m *Motion, velocity float32) {
	v := &a.vars
	physicsSane(v)

	if v.Spring.Velocity == 0 {
		v.Spring.Velocity = velocity
	}

	if v.Inertia.Velocity == 0 {
		v.Inertia.Velocity = velocity
	}

	from, to := float64(a.keys[0]), float64(a.keys[1])
	if v.Kind == MotionSpringKind {
		// Keep small displacements at large offsets visible to the spring solver.
		m.origin = from
		from, to = 0, to-from
	}

	ph := newPhysics(v.Kind, &v.Spring, &v.Inertia, float32(from), float32(to))

	m.ph, m.dur = &ph, ph.duration
}

func (a *Animation[T]) interval(t float64) (int, float64) {
	if len(a.segments) == 0 && a.curve != Linear {
		t = float64(a.curve.Eval(float32(t)))
	}

	i, u := a.segment(t)
	if len(a.segments) > 0 {
		u = float64(a.segments[i].Eval(float32(u)))
	}

	return i, u
}

func (a *Animation[T]) sample(t float64) float64 {
	i, u := a.interval(t)

	return a.interpolate(i, u)
}

func (a *Animation[T]) interpolate(i int, u float64) float64 {
	x, y := float64(a.keys[i]), float64(a.keys[i+1])
	if a.spline != nil {
		before := float64(a.keys[max(i-1, 0)])
		after := float64(a.keys[min(i+2, len(a.keys)-1)])

		return a.spline(before, x, y, after, u)
	}

	return (1-u)*x + u*y
}

func (a *Animation[T]) segment(t float64) (int, float64) {
	n := len(a.keys) - 1
	if a.times == nil {
		x := t * float64(n)
		i := min(max(int(x), 0), n-1)

		return i, x - float64(i)
	}

	i := sort.Search(n, func(i int) bool { return a.times[i+1] > t })

	i = min(i, n-1)

	return i, (t - a.times[i]) / (a.times[i+1] - a.times[i])
}

func (a *Animation[T]) tweenValue(t float64, convert func(float64) T) T {
	i, u := a.interval(t)
	x, y := a.keys[i], a.keys[i+1]

	if T(1)/T(2) != 0 || a.spline != nil || u < 0 || u > 1 {
		return convert(a.interpolate(i, u))
	}

	if math.Abs(float64(x)) < 1<<52 && math.Abs(float64(y)) < 1<<52 {
		return convert(float64(x) + (float64(y)-float64(x))*u)
	}

	if x > y {
		x, y, u = y, x, 1-u
	}

	// Round from the endpoint nearest zero to preserve large integer offsets.
	switch {
	case x >= 0:
		return x + min(y-x, convert(float64(y-x)*u))
	case y < 0:
		return y - min(y-x, convert(float64(y-x)*(1-u)))
	default:
		return convert(a.interpolate(i, u))
	}
}

func (a *Animation[T]) writer() func(*Motion, time.Duration, bool) {
	convert := numberConverter[T]()

	var last T

	written := false

	return func(m *Motion, it time.Duration, force bool) {
		var value T

		switch {
		case it == m.dur && (m.ph == nil || m.ph.kind == MotionSpringKind):
			value = a.keys[len(a.keys)-1]
		case it == 0 && m.dur > 0:
			value = a.keys[0]
		case m.ph == nil:
			value = a.tweenValue(float64(it)/float64(m.dur), convert)
		default:
			value = convert(m.valueAt(it))
		}

		if !force && written && last == value {
			return
		}

		last, written = value, true
		a.set(value)
	}
}

// Integer interpolation rounds halves away from zero and saturates on overshoot.
func numberConverter[T Number]() func(float64) T {
	if T(1)/T(2) != 0 {
		return func(v float64) T { return T(v) }
	}

	var lo, hi T

	for next := T(1); next > hi; next = next*2 + 1 {
		hi = next
	}

	if hi+1 < 0 {
		lo = hi + 1
	}

	return func(v float64) T {
		v = math.Round(v)
		if v >= float64(hi) {
			return hi
		}

		if v <= float64(lo) {
			return lo
		}

		return T(v)
	}
}
