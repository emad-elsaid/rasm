//go:build !noanim

// Springs and inertia, as Motion defines them, solved in closed form (port of anim/spring.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import "math"

const piD = 3.14159265358979323846

// Spring is BKSpring.
type Spring struct {
	Stiffness float32 // 100
	Damping   float32 // 10
	Mass      float32 // 1
	Velocity  float32 // units per second at the start
	// settled within these (0: Motion's defaults for the distance)
	RestDelta float32
	RestSpeed float32
}

// Inertia is BKInertia.
type Inertia struct {
	Velocity        float32 // units per second
	Power           float32 // 0.8
	TimeConstant    float32 // 0.325 s
	Min, Max        float32 // bounds (min > max: none)
	BounceStiffness float32 // the spring at a bound: 500
	BounceDamping   float32 // 10
	RestDelta       float32 // 0.5
}

// SpringDefault is BK_spring_default.
func SpringDefault() Spring {
	return Spring{Stiffness: 100.0, Damping: 10.0, Mass: 1.0}
}

// SpringBounce is BK_spring_bounce: how bouncy (0 none .. 1) and the time it takes.
func SpringBounce(bounce, visualDuration float32) Spring {
	// Motion: root = 2 pi / (visualDuration * 1.2); stiffness = root^2; damping = 2*clampi(0.05,1,1-bounce)*sqrt(stiffness)
	s := SpringDefault()
	root := 2.0 * piD / (maxd(0.01, float64(visualDuration)) * 1.2)
	s.Stiffness = float32(root * root)
	s.Damping = float32(2.0 * clampd(1.0-float64(bounce), 0.05, 1.0) * math.Sqrt(float64(s.Stiffness)))
	return s
}

func angular(f, ratio float64) float64 {
	return f * math.Sqrt(1.0-ratio*ratio)
}

// SpringDuration is BK_spring_duration: Motion's findSpring, settling in duration with bounce.
func SpringDuration(duration, bounce, velocity, mass float32) Spring {
	// Motion's findSpring: the frequency whose envelope reaches safe_min at duration, by Newton from 5/duration
	const safeMin = 0.001
	v := float64(velocity)
	ratio := clampd(1.0-float64(bounce), 0.05, 1.0)
	d := clampd(float64(duration), 0.01, 10.0)
	f := 5.0 / d
	for i := 0; i < 12; i++ {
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
	s := SpringDefault()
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

// natural is the undamped frequency and damping ratio; 0 or less is the smallest allowed.
func natural(s *Spring, rW0, rZeta *float64) {
	m := 1.0
	if s.Mass > 0.0 {
		m = float64(s.Mass)
	}
	k := math.Max(1e-6, float64(s.Stiffness))
	c := math.Max(0.0, float64(s.Damping))
	*rW0 = math.Sqrt(k / m)
	*rZeta = c / (2.0 * math.Sqrt(k*m))
}

// SpringEval is BK_spring_eval: position and velocity t seconds into a spring. rVel may be nil.
func SpringEval(s *Spring, from, to float32, t float64, rPos, rVel *float32) {
	var w0, zeta float64
	natural(s, &w0, &zeta)
	d0 := float64(from) - float64(to)
	v0 := float64(s.Velocity)
	var d, v float64
	if zeta < 1.0 { // underdamped: it oscillates
		wd := w0 * math.Sqrt(1.0-zeta*zeta)
		e := math.Exp(-zeta * w0 * t)
		b := (v0 + zeta*w0*d0) / wd
		cs, sn := math.Cos(wd*t), math.Sin(wd*t)
		d = e * (d0*cs + b*sn)
		v = e * ((b*wd-zeta*w0*d0)*cs - (d0*wd+zeta*w0*b)*sn)
	} else if zeta == 1.0 { // critically damped
		e := math.Exp(-w0 * t)
		b := v0 + w0*d0
		d = e * (d0 + b*t)
		v = e * (b - w0*(d0+b*t))
	} else { // overdamped
		r := w0 * math.Sqrt(zeta*zeta-1.0)
		r1 := -zeta*w0 + r
		r2 := -zeta*w0 - r
		c1 := (v0 - r2*d0) / (r1 - r2)
		c2 := d0 - c1
		e1, e2 := math.Exp(r1*t), math.Exp(r2*t)
		d = c1*e1 + c2*e2
		v = c1*r1*e1 + c2*r2*e2
	}
	if rPos != nil {
		*rPos = float32(float64(to) + d)
	}
	if rVel != nil {
		*rVel = float32(v)
	}
}

// rest is Motion's rest thresholds: finer for small distances.
func springRest(s *Spring, from, to float32, rDelta, rSpeed *float64) {
	granular := float32(math.Abs(float64(to-from))) < 5.0
	if s.RestDelta > 0.0 {
		*rDelta = float64(s.RestDelta)
	} else if granular {
		*rDelta = 0.005
	} else {
		*rDelta = 0.5
	}
	if s.RestSpeed > 0.0 {
		*rSpeed = float64(s.RestSpeed)
	} else if granular {
		*rSpeed = 0.01
	} else {
		*rSpeed = 2.0
	}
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
func springResponse(s *Spring, from, to float32) response {
	var w0, zeta float64
	natural(s, &w0, &zeta)
	d0 := float64(from) - float64(to)
	a := zeta * w0
	f := response{kind: respCrit, a: a, p: d0, q: float64(s.Velocity) + a*d0}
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
	for i := 0; i < 40; i++ {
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
	tLim := math.Log(amp*math.Cos(delta)/th) / f.a // extrema after it are within th
	k0 := math.Floor((delta-phi)/piD) + 1.0        // the first after 0
	k1 := k0 - 1.0
	if tLim > 0.0 {
		k1 = math.Ceil((f.w*tLim-phi+delta)/piD) - 1.0
	}
	var lo, hi float64
	if k1 >= k0 { // the last extremum above th, and the next (within it)
		lo = (phi - delta + k1*piD) / f.w
		hi = lo + piD/f.w
	} else if math.Abs(f.p) <= th {
		return 0.0 // it starts within, and every extremum is
	} else {
		hi = (phi - delta + k0*piD) / f.w
	}
	if lo >= settleMax {
		return settleMax
	}
	return responseFall(f, th, lo, mind(hi, settleMax))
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
	up := mind(math.Log(k/th)/rate, settleMax)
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

// SpringSettle is BK_spring_settle: when it settles (seconds, at most 20).
func SpringSettle(s *Spring, from, to float32) float64 {
	if !isFinite32(s.Stiffness) || !isFinite32(s.Damping) || !isFinite32(s.Mass) ||
		!isFinite32(s.Velocity) || !isFinite32(from) || !isFinite32(to) {
		return 0.0
	}
	var rd, rs float64
	springRest(s, from, to, &rd, &rs)
	pos := springResponse(s, from, to)
	vel := responseDerivative(&pos)
	return maxd(responseExit(&pos, rd), responseExit(&vel, rs))
}

// InertiaDefault is BK_inertia_default.
func InertiaDefault(velocity float32) Inertia {
	return Inertia{
		Velocity:        velocity,
		Power:           0.8,
		TimeConstant:    0.325,
		Min:             1.0,
		Max:             -1.0,
		BounceStiffness: 500.0,
		BounceDamping:   10.0,
		RestDelta:       0.5,
	}
}

// One value driven by physics (motion.c's spring and inertia tracks).

type physics struct {
	kind      int // MotionSpringKind / MotionInertiaKind
	spring    Spring
	inertia   Inertia
	bspring   Spring // inertia: the spring at the bound
	from      float32
	to        float32 // inertia: where the decay heads
	amplitude float32
	bound     float32
	switchT   float64 // inertia: when it reaches the bound (< 0: never)
	duration  float64 // until it settles
}

func physicsInit(ph *physics, kind int, s *Spring, in *Inertia, from, to float32) {
	ph.kind = kind
	ph.from = from
	ph.to = to
	ph.switchT = -1.0
	if kind == MotionSpringKind {
		ph.spring = *s
		ph.duration = SpringSettle(s, from, to)
		return
	}
	// inertia: decays toward origin + power * velocity; at a bound, a spring to it
	ph.inertia = *in
	ph.amplitude = in.Power * in.Velocity
	ph.to = from + ph.amplitude
	bounded := in.Min <= in.Max
	tc := maxf(1e-3, in.TimeConstant)
	// when the decay crosses a bound: target + delta(t) = bound
	if bounded && (ph.to < in.Min || ph.to > in.Max) {
		bound := in.Min
		if ph.to > in.Max {
			bound = in.Max
		}
		frac := (bound - ph.to) / -ph.amplitude // exp(-t / tc)
		if frac > 0.0 && frac <= 1.0 {
			ph.switchT = float64(-tc * float32(math.Log(float64(frac))))
		} else {
			ph.switchT = 0.0
		}
		ph.bound = bound
		var pos, vel float32
		physicsEval(ph, ph.switchT-1e-6, &pos, &vel)
		ph.bspring = Spring{
			Stiffness: in.BounceStiffness,
			Damping:   in.BounceDamping,
			Mass:      1.0,
			Velocity:  vel,
			RestDelta: in.RestDelta,
			RestSpeed: 0.0,
		}
		ph.duration = ph.switchT + SpringSettle(&ph.bspring, bound, bound)
		return
	}
	// settled when the decay is within rest_delta
	a := float32(math.Abs(float64(ph.amplitude)))
	rd := maxf(1e-4, in.RestDelta)
	if a > rd {
		ph.duration = float64(tc * float32(math.Log(float64(a/rd))))
	} else {
		ph.duration = 0.0
	}
}

func physicsEval(ph *physics, t float64, rPos, rVel *float32) {
	if ph.kind == MotionSpringKind {
		SpringEval(&ph.spring, ph.from, ph.to, t, rPos, rVel)
		return
	}
	if ph.switchT >= 0.0 && t >= ph.switchT {
		SpringEval(&ph.bspring, ph.bound, ph.bound, t-ph.switchT, rPos, rVel)
		return
	}
	tc := maxd(1e-3, float64(ph.inertia.TimeConstant))
	e := math.Exp(-t / tc)
	*rPos = float32(float64(ph.to) - float64(ph.amplitude)*e)
	if rVel != nil {
		*rVel = float32(float64(ph.amplitude) / tc * e)
	}
}
