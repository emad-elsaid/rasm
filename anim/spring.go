// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"time"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

const piD = 3.14159265358979323846

// Spring describes a damped spring and its settling thresholds.
type Spring struct {
	Stiffness float32 // 100
	Damping   float32 // 10
	Mass      float32 // 1
	Velocity  float32 // units per second at the start
	// Zero thresholds use distance-dependent defaults.
	RestDelta float32
	RestSpeed float32
}

// DefaultSpring returns a unit-mass spring with stiffness 100 and damping 10.
func DefaultSpring() Spring {
	return Spring{Stiffness: 100.0, Damping: 10.0, Mass: 1.0}
}

// SpringBounce builds a spring from bounce in [0, 1] and visual duration.
func SpringBounce(bounce float32, visualDuration time.Duration) Spring {
	s := DefaultSpring()
	root := 2.0 * piD / (max(0.01, visualDuration.Seconds()) * 1.2)

	s.Stiffness = float32(root * root)
	s.Damping = float32(2.0 * scalar.Clamp(1.0-float64(bounce), 0.05, 1.0) * math.Sqrt(float64(s.Stiffness)))

	return s
}

func angular(f, ratio float64) float64 {
	return f * math.Sqrt(1.0-ratio*ratio)
}

// SpringDuration fits a spring to a settling time and a bounce factor.
func SpringDuration(duration time.Duration, bounce, velocity, mass float32) Spring {
	// Newton iteration finds the frequency whose envelope reaches safeMin at duration.
	const safeMin = 0.001

	v := float64(velocity)
	ratio := scalar.Clamp(1.0-float64(bounce), 0.05, 1.0)
	d := scalar.Clamp(duration.Seconds(), 0.01, 10.0)
	f := 5.0 / d

	for range 12 {
		var env, der float64

		if ratio < 1.0 {
			decay := f * ratio
			delta := decay * d

			env = safeMin - (decay-v)/angular(f, ratio)*math.Exp(-delta)

			dd := delta*v + v
			e := ratio * ratio * f * f * d
			g := angular(f*f, ratio)
			factor := 1.0

			if -env+safeMin > 0.0 {
				factor = -1.0
			}

			der = factor * ((dd - e) * math.Exp(-delta)) / g
		} else {
			env = -safeMin + math.Exp(-f*d)*((f-v)*d+1.0)
			der = math.Exp(-f*d) * ((v - f) * d * d)
		}

		if math.Abs(der) < 1e-12 {
			break
		}

		f -= env / der
	}

	s := DefaultSpring()
	m := 1.0

	if mass > 0.0 {
		m = float64(mass)
	}

	if isFinite64(f) && f > 0.0 {
		s.Stiffness = float32(f * f * m)
		s.Damping = float32(ratio * 2.0 * math.Sqrt(m*float64(s.Stiffness)))
	}

	s.Mass = float32(m)
	s.Velocity = velocity

	return s
}

// Eval returns position and velocity after elapsed time.
func (s *Spring) Eval(from, to float32, elapsed time.Duration) (pos, vel float32) {
	x, v := s.evaluate(float64(from), float64(to), float64(s.Velocity), elapsed, 1)

	return float32(x), float32(v)
}

// Settle estimates the settling time, capped at 20 seconds.
func (s *Spring) Settle(from, to float32) time.Duration {
	return s.settlingTime(float64(to)-float64(from), float64(s.Velocity))
}

func (s *Spring) evaluate(from, to, v0 float64, elapsed time.Duration, speed float64) (position, velocity float64) {
	if elapsed == 0 {
		return from, v0 * speed
	}

	t := elapsed.Seconds()
	w0, zeta := s.natural()
	d0 := from - to
	scale := springScale(d0, v0)

	d0 /= scale
	v0 /= scale

	var d, v float64

	switch {
	case zeta < 1.0: // underdamped: it oscillates
		wd := w0 * math.Sqrt(1.0-zeta*zeta)
		e := math.Exp(-zeta * w0 * t)
		b := (v0 + zeta*w0*d0) / wd
		sn, cs := math.Sincos(wd * t)

		d = e * (d0*cs + b*sn)
		v = e * ((b*wd-zeta*w0*d0)*cs - (d0*wd+zeta*w0*b)*sn)
	case zeta == 1.0: // critically damped
		e := math.Exp(-w0 * t)
		b := v0 + w0*d0

		d = e * (d0 + b*t)
		v = e * (b - w0*(d0+b*t))
	default: // overdamped
		r := w0 * math.Sqrt(zeta*zeta-1.0)
		r1 := -zeta*w0 + r
		r2 := -zeta*w0 - r
		c1 := (v0 - r2*d0) / (r1 - r2)
		c2 := d0 - c1
		e1, e2 := math.Exp(r1*t), math.Exp(r2*t)

		d = c1*e1 + c2*e2
		v = c1*r1*e1 + c2*r2*e2
	}

	return (to/scale + d) * scale, v * speed * scale
}

// Leave exponent headroom for frequency products in both spring solvers.
func springScale(span, velocity float64) float64 {
	if max(math.Abs(span), math.Abs(velocity)) > 0x1p512 {
		return 0x1p512
	}

	return 1
}

// Settling.

const settleMax = 20.0

const (
	respUnder = iota
	respCrit
	respOver
)

type response struct {
	kind int
	a, w float64
	p, q float64
}

func responseAt(f *response, t float64) float64 {
	switch f.kind {
	case respUnder:
		return math.Exp(-f.a*t) * (f.p*math.Cos(f.w*t) + f.q*math.Sin(f.w*t))
	case respOver: // the two exponentials, which never overflow (w < a)
		return 0.5*(f.p+f.q)*math.Exp((f.w-f.a)*t) + 0.5*(f.p-f.q)*math.Exp(-(f.a+f.w)*t)
	default:
		return math.Exp(-f.a*t) * (f.p + f.q*t)
	}
}

func responseDerivative(f *response) response {
	d := *f
	switch f.kind {
	case respUnder:
		d.p = -f.a*f.p + f.q*f.w
		d.q = -f.a*f.q - f.p*f.w
	case respOver:
		d.p = -f.a*f.p + f.q*f.w
		d.q = -f.a*f.q + f.p*f.w
	default:
		d.p = -f.a*f.p + f.q
		d.q = -f.a * f.q
	}

	return d
}

// springResponse is the displacement from to as a response.
func springResponse(s *Spring, span, velocity float64) response {
	w0, zeta := s.natural()
	d0 := -span
	a := zeta * w0
	f := response{kind: respCrit, a: a, p: d0, q: velocity + a*d0}
	w := w0 * math.Sqrt(math.Abs(1.0-zeta*zeta))

	if w > 1e-9*w0 {
		if zeta < 1.0 {
			f.kind = respUnder
		} else {
			f.kind = respOver
		}

		f.w = w

		f.q /= w
	}

	return f
}

// responseFall is where |f| falls to th in (lo, hi].
func responseFall(f *response, th, lo, hi float64) float64 {
	for range 40 {
		mid := 0.5 * (lo + hi)
		if math.Abs(responseAt(f, mid)) > th {
			lo = mid
		} else {
			hi = mid
		}
	}

	return hi
}

// exitWave is the last time an under-damped |f| is above th.
func exitWave(f *response, th float64) float64 {
	amp := math.Hypot(f.p, f.q)
	if amp <= th {
		return 0.0
	}

	if f.a < 1e-9 {
		return settleMax // it never decays
	}

	// f = amp e^{-a t} cos(w t - phi): extrema k at (phi - delta + k pi)/w, as large as amp cos(delta) e^{-a t}
	phi := math.Atan2(f.q, f.p)
	delta := math.Atan2(f.a, f.w)
	tLim := (math.Log(amp*math.Cos(delta)) - math.Log(th)) / f.a
	k0 := math.Floor((delta-phi)/piD) + 1.0 // the first after 0
	k1 := k0 - 1.0

	if tLim > 0.0 {
		k1 = math.Ceil((f.w*tLim-phi+delta)/piD) - 1.0
	}

	var lo, hi float64

	switch {
	case k1 >= k0: // the last extremum above th, and the next (within it)
		lo = (phi - delta + k1*piD) / f.w
		hi = lo + piD/f.w
	case math.Abs(f.p) <= th:
		return 0.0 // it starts within, and every extremum is
	default:
		hi = (phi - delta + k0*piD) / f.w
	}

	if lo >= settleMax {
		return settleMax
	}

	return responseFall(f, th, lo, min(hi, settleMax))
}

// responseZero is the time f (critical or over-damped) is 0, or -1.
func responseZero(f *response) float64 {
	if f.q == 0.0 {
		return -1.0
	}

	if f.kind == respCrit {
		return -f.p / f.q
	}

	r := -f.p / f.q // tanh(w t) = r
	if math.Abs(r) < 1.0 {
		return math.Atanh(r) / f.w
	}

	return -1.0
}

// exitDecay is the last time a critically or over-damped |f| is above th.
func exitDecay(f *response, th float64) float64 {
	// |f| <= k e^{-rate t}
	crit := f.kind == respCrit

	var k, rate float64

	if crit {
		k = math.Abs(f.p) + 2.0*math.Abs(f.q)/(2.718281828459045*f.a)
		rate = 0.5 * f.a
	} else {
		k = math.Abs(f.p) + math.Abs(f.q)
		rate = f.a - f.w
	}

	if k <= th {
		return 0.0
	}

	if rate < 1e-9 {
		return settleMax
	}

	// the pieces where |f| is monotone: split at its zero and its extremum (f' = 0)
	up := min(math.Log(k/th)/rate, settleMax)
	d := responseDerivative(f)
	bp := [4]float64{0.0, responseZero(f), responseZero(&d), up}
	n := 1

	for i := 1; i < 3; i++ {
		if bp[i] > 0.0 && bp[i] < up {
			bp[n] = bp[i]
			n++
		}
	}

	if n == 3 && bp[1] > bp[2] {
		bp[1], bp[2] = bp[2], bp[1]
	}

	bp[n] = up

	n++
	for i := n - 1; i > 0; i-- {
		if math.Abs(responseAt(f, bp[i-1])) > th {
			return responseFall(f, th, bp[i-1], bp[i])
		}
	}

	return 0.0
}

func responseExit(f *response, th float64) float64 {
	if f.kind == respUnder {
		return exitWave(f, th)
	}

	return exitDecay(f, th)
}

func (s *Spring) settlingTime(span, velocity float64) time.Duration {
	if !isFinite32(s.Stiffness) || !isFinite32(s.Damping) || !isFinite32(s.Mass) {
		return 0
	}

	if !isFinite64(velocity) || !isFinite64(span) {
		return 0
	}

	rd, rs := s.rest(span)
	scale := springScale(span, velocity)
	pos := springResponse(s, span/scale, velocity/scale)
	vel := responseDerivative(&pos)

	return time.Duration(
		math.Ceil(max(responseExit(&pos, rd/scale), responseExit(&vel, rs/scale)) * float64(time.Second)),
	)
}

// natural is the undamped frequency and damping ratio; 0 or less is the smallest allowed.
func (s *Spring) natural() (w0, zeta float64) {
	m := 1.0
	if s.Mass > 0.0 {
		m = float64(s.Mass)
	}

	k := math.Max(1e-6, float64(s.Stiffness))
	c := math.Max(0.0, float64(s.Damping))

	return math.Sqrt(k / m), c / (2.0 * math.Sqrt(k*m))
}

// Shorter distances use finer settling thresholds.
func (s *Spring) rest(span float64) (delta, speed float64) {
	granular := math.Abs(span) < 5
	switch {
	case s.RestDelta > 0.0:
		delta = float64(s.RestDelta)
	case granular:
		delta = 0.005
	default:
		delta = 0.5
	}

	switch {
	case s.RestSpeed > 0.0:
		speed = float64(s.RestSpeed)
	case granular:
		speed = 0.01
	default:
		speed = 2.0
	}

	return delta, speed
}

// DefaultInertia returns unbounded inertia with the given initial velocity in units per second.
func DefaultInertia(velocity float32) Inertia {
	return Inertia{
		Velocity:        velocity,
		Power:           1,
		TimeConstant:    325 * time.Millisecond,
		Min:             1.0,
		Max:             -1.0,
		BounceStiffness: 500.0,
		BounceDamping:   10.0,
		RestDelta:       0.5,
	}
}

// A single spring or inertia track.

type physics struct {
	kind         int // MotionSpringKind / MotionInertiaKind
	spring       Spring
	decaySeconds float64
	to           float64 // displacement from the typed origin
	velocity     float64
	bound        float32
	switchT      time.Duration // inertia: when it reaches the bound (< 0: never)
	duration     time.Duration // until it settles
}

func newPhysics(v *MotionVars, origin, span, velocity float64) physics {
	ph := physics{kind: v.Kind, to: span, switchT: -1}
	if v.Kind == MotionSpringKind {
		ph.spring = v.Spring
		ph.velocity = velocity
		ph.duration = ph.spring.settlingTime(span, velocity)

		return ph
	}

	in := &v.Inertia

	tc := max(time.Millisecond, in.TimeConstant)

	ph.decaySeconds = tc.Seconds()
	ph.to = float64(in.Power) * ph.decaySeconds * velocity

	lo, hi := float64(in.Min)-origin, float64(in.Max)-origin
	if in.Min <= in.Max && (ph.to < lo || ph.to > hi) {
		bound := in.Min
		if ph.to > hi {
			bound = in.Max
		}

		frac := (float64(bound) - origin) / ph.to
		if frac >= 0 && frac < 1 {
			ph.switchT = scaleTime(tc, -math.Log1p(-frac))
		} else {
			ph.switchT = 0
		}

		ph.bound = bound

		ph.velocity = ph.decayVelocity(ph.switchT)

		ph.spring = Spring{
			Stiffness: in.BounceStiffness,
			Damping:   in.BounceDamping,
			Mass:      1.0,
			RestDelta: in.RestDelta,
			RestSpeed: 0.0,
		}
		ph.duration = addTime(ph.switchT, ph.spring.settlingTime(0, ph.velocity))

		return ph
	}

	// Decay settles within RestDelta.
	a := math.Abs(ph.to)
	rd := max(1e-4, float64(in.RestDelta))

	if a > rd {
		ph.duration = scaleTime(tc, math.Log(a)-math.Log(rd))
	}

	return ph
}

func (ph *physics) bouncing(t time.Duration) bool {
	return ph.switchT >= 0 && t >= ph.switchT
}

func (ph *physics) springAt(t time.Duration, speed float64) (position, velocity float64) {
	if ph.bouncing(t) {
		return ph.spring.evaluate(float64(ph.bound), float64(ph.bound), ph.velocity, t-ph.switchT, speed)
	}

	return ph.spring.evaluate(0, ph.to, ph.velocity, t, speed)
}

func (ph *physics) position(t time.Duration) float64 {
	if ph.kind == MotionInertiaKind && !ph.bouncing(t) {
		return -ph.to * math.Expm1(-t.Seconds()/ph.decaySeconds)
	}

	x, _ := ph.springAt(t, 1)

	return x
}

func (ph *physics) rate(t time.Duration, speed float64) float64 {
	if ph.kind == MotionInertiaKind && !ph.bouncing(t) {
		return ph.decayVelocity(t) * speed
	}

	_, v := ph.springAt(t, speed)

	return v
}

func (ph *physics) decayVelocity(t time.Duration) float64 {
	return ph.to * math.Exp(-t.Seconds()/ph.decaySeconds) / ph.decaySeconds
}
