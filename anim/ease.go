//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"slices"
	"sync"
)

const piF = float32(3.14159265358979)

// Ease kinds.
const (
	EaseKindLinear = iota
	EaseKindPower
	EaseKindSine
	EaseKindExpo
	EaseKindCirc
	EaseKindBack
	EaseKindElastic
	EaseKindBounce
	EaseKindBezier
	EaseKindSteps
	EaseKindTable
	EaseKindSlow
	EaseKindExpoScale
	EaseKindAnticipate
	EaseKindRough
)

// How the base curve is used.
const (
	EaseIn = iota
	EaseOut
	EaseInOut
	EaseAsIs
)

// Step positions.
const (
	StepsEnd = iota
	StepsStart
	StepsNone
	StepsBoth
)

// Ease describes a curve that maps progress to an interpolated fraction.
type Ease struct {
	Kind  uint8 // Ease*
	Mode  uint8 // EaseIn .. EaseAsIs
	Table int
	P     [4]float32
}

// The pool: point tables and inner eases (kept for the program's life).

type easeTable struct {
	xy    []float32 // 2n (x, y) points, x ascending
	inner Ease      // expoScale: the ease it scales
}

type easeName struct {
	name string
	ease Ease
}

// poolGen indexes the generation in the curve parameters.
const poolGen = 3

// shared: Ease values carry table indices that must resolve across players.
var easePool struct {
	tables []easeTable
	names  []easeName
	gen    uint32
}

// easeLut is a sampled cubic bezier, made once per distinct curve.
const easeLutN = 256

type easeLut struct {
	p [4]float32
	y []float32
}

// shared: identical curves reuse their sampled values across animations.
var easeLuts []easeLut

// shared: pool resets must invalidate names and lookup tables together.
var easeMu sync.RWMutex

func easeExit() {
	easeMu.Lock()
	defer easeMu.Unlock()

	easePool.tables = nil
	easePool.names = nil
	easePool.gen++

	easeLuts = nil
}

// poolAdd returns the table ID and generation, using ID zero for invalid input.
func poolAdd(xy []float32, inner *Ease) (int, float32) {
	easeMu.Lock()
	defer easeMu.Unlock()

	gen := float32(easePool.gen)
	if inner == nil && len(xy) < 4 {
		return 0, gen
	}

	var innerEase Ease

	if inner != nil {
		innerEase = *inner
	}

	for i := range easePool.tables {
		tb := &easePool.tables[i]
		if tb.inner == innerEase && slices.Equal(tb.xy, xy) {
			return i + 1, gen
		}
	}

	easePool.tables = append(easePool.tables, easeTable{xy: xy, inner: innerEase})

	return len(easePool.tables), gen
}

// poolGet returns nil for an absent table or a handle from before Exit.
func poolGet(e *Ease) *easeTable {
	easeMu.RLock()
	defer easeMu.RUnlock()

	if e.Table > 0 && e.Table <= len(easePool.tables) && e.P[poolGen] == float32(easePool.gen) {
		return &easePool.tables[e.Table-1]
	}

	return nil
}

func tableEval(tb *easeTable, x float32) float32 {
	p := tb.xy
	n := len(p)/2 - 1

	if n < 1 {
		return x
	}

	if x <= p[0] {
		return p[1]
	}

	if x >= p[2*n] {
		return p[2*n+1]
	}

	lo, hi := 0, n
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if p[2*mid] <= x {
			lo = mid
		} else {
			hi = mid
		}
	}

	x0, x1 := p[2*lo], p[2*hi]
	y0, y1 := p[2*lo+1], p[2*hi+1]

	if x1 > x0 {
		return y0 + (y1-y0)*(x-x0)/(x1-x0)
	}

	return y1
}

// cosQuarter is cos(t pi / 2) for t in 0..1 without a library call.
func cosQuarter(t float32) float32 {
	x := t * t

	return 1.0 + x*(-1.2337005501+x*(0.2536695079+x*(-0.0208634807+x*(0.0009192602+x*-0.0000252020))))
}

// fastExp2 is 2^x without a library call (expo eases, every frame).
func fastExp2(x float32) float32 {
	x = clampF(x, -126.0, 126.0)

	fi := float32(int(x+126.0) - 126)
	f := x - fi
	p := 1.0 + f*(0.6931472+f*(0.2402265+f*(0.0555041+f*(0.0096181+f*0.0013334))))
	bits := uint32(int(fi)+127) << 23

	return math.Float32frombits(bits) * p
}

// clampedInt clamps before conversion and maps NaN to lo.
func clampedInt(x float32, lo, hi int) int {
	if !(x >= float32(lo)) {
		return lo
	}

	if x >= float32(hi) {
		return hi
	}

	return int(x)
}

// The curves.

func bounceOut(t float32) float32 {
	const n1, d1 = float32(7.5625), float32(2.75)

	if t < 1.0/d1 {
		return n1 * t * t
	}

	if t < 2.0/d1 {
		t -= 1.5 / d1

		return n1*t*t + 0.75
	}

	if t < 2.5/d1 {
		t -= 2.25 / d1

		return n1*t*t + 0.9375
	}

	t -= 2.625 / d1

	return n1*t*t + 0.984375
}

// bezier is cubic-bezier(x1, y1, x2, y2): x(s) solved for s (Newton, then bisection).
func bezier(p [4]float32, x float32) float32 {
	cx := 3.0 * p[0]
	bx := 3.0*(p[2]-p[0]) - cx
	ax := 1.0 - cx - bx
	cy := 3.0 * p[1]
	by := 3.0*(p[3]-p[1]) - cy
	ay := 1.0 - cy - by

	s := x
	for range 8 {
		fx := ((ax*s+bx)*s+cx)*s - x
		d := (3.0*ax*s+2.0*bx)*s + cx

		if float32(math.Abs(float64(fx))) < 1e-6 {
			return ((ay*s+by)*s + cy) * s
		}

		if float32(math.Abs(float64(d))) < 1e-6 {
			break
		}

		s -= fx / d
	}

	lo, hi := float32(0.0), float32(1.0)

	s = x
	for i := 0; i < 32 && lo < hi; i++ {
		fx := ((ax*s+bx)*s + cx) * s
		if float32(math.Abs(float64(fx-x))) < 1e-6 {
			break
		}

		if fx < x {
			lo = s
		} else {
			hi = s
		}

		s = 0.5 * (lo + hi)
	}

	return ((ay*s+by)*s + cy) * s
}

func stepsEase(p [4]float32, t float32) float32 {
	n := clampedInt(p[0], 1, math.MaxInt-1)
	pos := clampedInt(p[1], 0, StepsBoth)

	if t >= 1.0 {
		return 1.0
	}

	if !(t >= 0.0) { // before it, and NaN
		return 0.0
	}

	step := int(math.Floor(float64(t * float32(n))))
	if pos == StepsStart || pos == StepsBoth {
		step++
	}

	jumps := n

	switch pos {
	case StepsNone:
		jumps = n - 1
	case StepsBoth:
		jumps = n + 1
	}

	if jumps > 0 {
		return clampF(float32(step)/float32(jumps), 0.0, 1.0)
	}

	return 1.0
}

// slowEase eases in and out around a linear middle segment.
func slowEase(p [4]float32, t float32) float32 {
	ratio := min(1.0, p[0])
	power := p[1]
	p1 := (1.0 - ratio) * 0.5
	p3 := p1 + ratio
	yoyo := p[2] != 0.0
	r := t + (0.5-t)*power

	if t < p1 {
		u := 1.0 - t/p1
		if yoyo {
			return 1.0 - u*u
		}

		return r - u*u*u*u*r
	}

	if t > p3 {
		u := (t - p3) / p1
		if yoyo {
			if t >= 1.0 {
				return 0.0
			}

			return 1.0 - u*u
		}

		return r + (t-r)*u*u*u*u
	}

	if yoyo {
		return 1.0
	}

	return r
}

// shared: parsing and evaluation reverse the same back-out curve.
var motionBackOut = [4]float32{0.33, 1.53, 0.69, 0.99}

func motionBackIn(t float32) float32 {
	return 1.0 - bezier(motionBackOut, 1.0-t)
}

// baseIn is the base ("in") curve of the parametric families.
func baseIn(e *Ease, t float32) float32 {
	switch e.Kind {
	case EaseKindPower:
		k := clampedInt(e.P[0], 0, 9)
		if float32(k) != e.P[0] || k < 1 || k > 8 {
			return float32(math.Pow(float64(t), float64(e.P[0])))
		}

		r := t
		for i := 1; i < k; i++ {
			r *= t
		}

		return r
	case EaseKindSine:
		if t >= 0.0 && t <= 1.0 {
			return 1.0 - cosQuarter(t)
		}

		return 1.0 - float32(math.Cos(float64(t)*float64(piF)*0.5))
	case EaseKindExpo:
		if t <= 0.0 {
			return 0.0
		}

		return fastExp2(10.0 * (t - 1.0))
	case EaseKindCirc:
		return 1.0 - float32(math.Sqrt(float64(max(0.0, 1.0-t*t))))
	case EaseKindBack:
		s := e.P[0]

		return t * t * ((s+1.0)*t - s)
	case EaseKindElastic:
		a := max(1.0, e.P[0])
		period := max(e.P[1]/min(1.0, max(e.P[0], 1e-3)), 1e-3)
		s := period / (2.0 * piF) * float32(math.Asin(float64(1.0/a)))
		u := 1.0 - t

		var out float32

		if u >= 1.0 {
			out = 1.0
		} else {
			out = a*fastExp2(-10.0*u)*float32(math.Sin(float64((u-s)*2.0*piF/period))) + 1.0
		}

		return 1.0 - out
	case EaseKindBounce:
		return 1.0 - bounceOut(1.0-t)
	default:
		return t
	}
}

// Eval applies the easing curve to progress t, allowing values outside [0, 1].
func (e *Ease) Eval(t float32) float32 {
	switch e.Kind {
	case EaseKindLinear:
		return t
	case EaseKindBezier:
		if !(t > 0.0 && t < 1.0) { // the ends, and NaN
			return t
		}

		if y := lutGet(e); y != nil {
			return lutEval(y, t)
		}

		return bezier(e.P, t)
	case EaseKindSteps:
		return stepsEase(e.P, t)
	case EaseKindRough:
		return roughEase(e.P, t)
	case EaseKindTable:
		tb := poolGet(e)
		if tb != nil {
			return tableEval(tb, t)
		}

		return t
	case EaseKindSlow:
		return slowEase(e.P, clampF(t, 0.0, 1.0))
	case EaseKindExpoScale:
		return e.expoScale(t)
	case EaseKindAnticipate:
		u := t * 2.0
		if u < 1.0 {
			return 0.5 * motionBackIn(u)
		}

		return 0.5 * (2.0 - float32(math.Pow(2.0, float64(-10.0*(u-1.0)))))
	}

	if t <= 0.0 || t >= 1.0 {
		if t <= 0.0 {
			return 0.0
		}

		return 1.0
	}

	switch e.Mode {
	case EaseOut:
		return 1.0 - baseIn(e, 1.0-t)
	case EaseInOut:
		if t < 0.5 {
			return 0.5 * baseIn(e, 2.0*t)
		}

		return 1.0 - 0.5*baseIn(e, 2.0-2.0*t)
	default:
		return baseIn(e, t)
	}
}

func (e *Ease) expoScale(t float32) float32 {
	a, b := e.P[0], e.P[1]
	if !(a > 0.0 && b > 0.0) || float32(math.Abs(float64(b-a))) < 1e-9 {
		return t
	}

	tb := poolGet(e)
	inner := t

	if tb != nil {
		inner = tb.inner.Eval(t)
	}

	return (a*float32(math.Pow(float64(b/a), float64(inner))) - a) / (b - a)
}

// lutGet is the sampled table of a bezier ease, or nil; the p compare guards stale handles.
func lutGet(e *Ease) []float32 {
	easeMu.RLock()
	defer easeMu.RUnlock()

	if e.Table > 0 && e.Table <= len(easeLuts) && easeLuts[e.Table-1].p == e.P {
		return easeLuts[e.Table-1].y
	}

	return nil
}

func bezierLut(p [4]float32) int {
	easeMu.Lock()
	defer easeMu.Unlock()

	for i := range easeLuts {
		if easeLuts[i].p == p {
			return i + 1
		}
	}

	y := make([]float32, easeLutN+1)
	for i := 0; i <= easeLutN; i++ {
		x := float32(i) / easeLutN
		switch i {
		case 0:
			y[i] = 0.0
		case easeLutN:
			y[i] = 1.0
		default:
			y[i] = bezier(p, x)
		}
	}

	easeLuts = append(easeLuts, easeLut{p: p, y: y})

	return len(easeLuts)
}

func lutEval(y []float32, t float32) float32 {
	f := t * easeLutN
	i := int(f) // t in (0, 1): 0 .. easeLutN-1

	return y[i] + (y[i+1]-y[i])*(f-float32(i))
}

// EaseBezier builds a CSS cubic Bézier easing curve from two control points.
func EaseBezier(x1, y1, x2, y2 float32) Ease {
	e := Ease{
		Kind: EaseKindBezier,
		Mode: EaseAsIs,
		P: [4]float32{
			clampF(finiteOr32(x1, 0.0), 0.0, 1.0),
			finiteOr32(y1, 0.0),
			clampF(finiteOr32(x2, 0.0), 0.0, 1.0),
			finiteOr32(y2, 0.0),
		},
	}

	e.Table = bezierLut(e.P)

	return e
}

// Tables: points, paths and generated curves.

// EasePoints builds an easing curve from points in ascending x order.
func EasePoints(xy [][2]float32) (ease Ease, ok bool) {
	ease = Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
	if len(xy) < 2 || len(xy) > math.MaxInt/2 {
		return ease, false
	}

	flat := make([]float32, 2*len(xy))
	for i := range xy {
		flat[2*i] = xy[i][0]
		flat[2*i+1] = xy[i][1]
	}

	for _, v := range flat {
		if !isFinite32(v) {
			return ease, false
		}
	}

	for i := 1; i < len(xy); i++ {
		if flat[2*i] < flat[2*i-2] {
			flat[2*i] = flat[2*i-2]
		}
	}

	id, gen := poolAdd(flat, nil)
	if id == 0 {
		return ease, false
	}

	ease = Ease{Kind: EaseKindTable, Mode: EaseAsIs, Table: id, P: [4]float32{0, 0, 0, gen}}

	return ease, true
}

// sampled is a curve sampled from a function at n x's (generated eases).
func sampled(fn func(p []float32, t float32) float32, p []float32, n int) (ease Ease, ok bool) {
	xy := make([][2]float32, n)
	for i := range n {
		x := float32(i) / float32(n-1)

		xy[i][0] = x
		xy[i][1] = fn(p, x)
	}

	return EasePoints(xy)
}

// hash01 is a deterministic random (rough, wiggle "random"): the same curve every run.
func hash01(i uint32) float32 {
	i ^= i >> 16

	i *= 0x7feb352d

	i ^= i >> 15

	i *= 0x846ca68b

	i ^= i >> 16

	return float32(i&0xffffff) / float32(0x1000000)
}

// wiggleFn uses at least one cycle and substitutes decaying noise in mode 4.
func wiggleFn(p []float32, t float32) float32 {
	n := max(1.0, p[0])
	typ := int(p[1])
	amp := 1.0 - t
	phase := t

	switch typ {
	case 1:
		amp = float32(math.Sin(float64(piF * t)))
	case 2:
		if t < 0.25 {
			amp = t * 4.0
		} else {
			amp = (1.0 - t) / 0.75
		}
	case 3:
		if t < 0.02 || t > 0.98 {
			amp = 0.0
		} else {
			amp = 1.0
		}
	case 4:
		k := float32(math.Floor(float64(t * n * 2.0)))

		return (hash01(uint32(k)+7)*2.0 - 1.0) * (1.0 - t)
	}

	return float32(math.Sin(float64(2.0*piF*n*phase))) * amp
}

// customBounceFn models a drop followed by bounces that shrink with strength.
func customBounceFn(p []float32, t float32) float32 {
	k := clampF(p[0], 0.0, 0.999)

	total, h := float32(1.0), float32(1.0)
	for i := 0; i < 12 && h > 1e-3; i++ {
		h *= k

		total += 2.0 * float32(math.Sqrt(float64(h)))
	}

	x := t * total
	if x < 1.0 {
		return x * x
	}

	x -= 1.0

	h = 1.0
	for i := 0; i < 12 && h > 1e-3; i++ {
		h *= k

		w := 2.0 * float32(math.Sqrt(float64(h)))

		if x < w {
			u := x/w*2.0 - 1.0

			return 1.0 - h*(1.0-u*u)
		}

		x -= w
	}

	return 1.0
}

// Sample only the two neighboring points so the count never drives allocation.
func roughEase(p [4]float32, t float32) float32 {
	if !(t > 0 && t < 1) {
		return clampF(t, 0, 1)
	}

	segments := clampedInt(p[1], 2, math.MaxInt-1) + 1
	point := func(i int) float32 {
		x := float32(i) / float32(segments)
		if i == 0 || i == segments {
			return x
		}

		taper := float32(1.0)
		tp := clampedInt(p[2], 0, 3)

		if tp == 1 || tp == 3 {
			taper *= x
		}

		if tp == 2 || tp == 3 {
			taper *= 1.0 - x
		}

		y := x + (hash01(uint32(i)*2654435761)-0.5)*p[0]*0.4*taper
		if p[3] != 0.0 {
			return clampF(y, 0.0, 1.0)
		}

		return y
	}
	pos := float64(t) * float64(segments)
	i := int(pos)
	a, b := point(i), point(i+1)

	return a + (b-a)*float32(pos-float64(i))
}
