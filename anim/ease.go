// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"encoding/binary"
	"math"
	"slices"
	"time"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Curve maps a time fraction to an interpolation fraction.
type Curve interface {
	Eval(t float32) float32
}

// EaseFunc adapts a custom easing function to Curve.
type EaseFunc func(float32) float32

// EaseMode selects a direction for an easing curve.
type EaseMode uint8

// Ease maps progress to an interpolated fraction. Copies retain their curve data.
type Ease struct {
	Kind    uint8
	Mode    EaseMode
	builtin uint8
	P       [4]float32
	points  *[][2]float32
	inner   *Ease
	lut     *easeLut
}

type easeLut struct {
	p [4]float32
	y [easeLutN + 1]float32
}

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

// As standalone curves the directional modes use a quadratic easing.
const (
	EaseIn EaseMode = iota
	EaseOut
	EaseInOut
	EaseAsIs
	Linear
)

// Step positions.
const (
	StepsEnd = iota
	StepsStart
	StepsNone
	StepsBoth
)

const easeLutN = 256

const builtinSamples = motionSamples + easeSamples + inSamples + outSamples + inOutSamples + smoothSamples + backSamples

// TransitionProgress returns eased progress for the elapsed transition time.
func TransitionProgress(elapsed, duration time.Duration, smooth bool) float32 {
	if elapsed >= duration || duration <= 0 {
		return 1
	}

	x := max(0, float32(elapsed)/float32(duration))
	if smooth {
		return x * x * (3 - 2*x)
	}

	return x * (2 - x)
}

// Eval samples the function at t.
func (f EaseFunc) Eval(t float32) float32 {
	return f(t)
}

// Eval applies a directional curve to t.
func (mode EaseMode) Eval(t float32) float32 {
	if mode == Linear || mode == EaseAsIs {
		return t
	}

	return Ease{Kind: EaseKindPower, Mode: mode, P: [4]float32{2}}.Eval(t)
}

// EaseBezier builds a CSS cubic Bézier easing curve from two control points.
func EaseBezier(x1, y1, x2, y2 float32) Ease {
	p := [4]float32{
		scalar.Clamp(finiteOr32(x1, 0), 0, 1),
		finiteOr32(y1, 0),
		scalar.Clamp(finiteOr32(x2, 0), 0, 1),
		finiteOr32(y2, 0),
	}

	for id := uint8(1); id <= 7; id++ {
		if builtinControl(id) == p {
			return Ease{Kind: EaseKindBezier, Mode: EaseAsIs, P: p, builtin: id}
		}
	}

	return sampleBezier(p)
}

// Tables: points, paths and generated curves.

// EasePoints copies the points and clamps each x to at least the preceding x.
func EasePoints(xy [][2]float32) (Ease, bool) {
	if len(xy) < 2 {
		return Ease{Mode: EaseAsIs}, false
	}

	points := slices.Clone(xy)
	for i, p := range points {
		if !isFinite32(p[0]) || !isFinite32(p[1]) {
			return Ease{Mode: EaseAsIs}, false
		}

		if i > 0 && p[0] < points[i-1][0] {
			points[i][0] = points[i-1][0]
		}
	}

	return Ease{Kind: EaseKindTable, Mode: EaseAsIs, points: &points}, true
}

func linearCurve(c Curve) bool {
	switch e := c.(type) {
	case EaseMode:
		return e == Linear || e == EaseAsIs
	case *EaseMode:
		return *e == Linear || *e == EaseAsIs
	case Ease:
		return e.Kind == EaseKindLinear
	case *Ease:
		return e.Kind == EaseKindLinear
	}

	return false
}

func curveProgress(c Curve, t float64) float64 {
	if c == EaseOut {
		return float64(easeOut(float32(t)))
	}

	if linearCurve(c) {
		return t
	}

	return float64(c.Eval(float32(t)))
}

func easeOut(t float32) float32 {
	u := 1 - t

	return 1 - u*u
}

func tableEval(p [][2]float32, x float32) float32 {
	lo, hi := 0, len(p)-1
	if x <= p[lo][0] {
		return p[lo][1]
	}

	if x >= p[hi][0] {
		return p[hi][1]
	}

	for hi-lo > 1 {
		mid := lo + (hi-lo)/2
		if p[mid][0] <= x {
			lo = mid
		} else {
			hi = mid
		}
	}

	x0, x1 := p[lo][0], p[hi][0]
	y0, y1 := p[lo][1], p[hi][1]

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
	x = scalar.Clamp(x, -126.0, 126.0)

	fi := float32(int(x+126.0) - 126)
	f := x - fi
	p := 1.0 + f*(0.6931472+f*(0.2402265+f*(0.0555041+f*(0.0096181+f*0.0013334))))
	bits := uint32(fi+127) << 23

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
		return scalar.Clamp(float32(step)/float32(jumps), 0.0, 1.0)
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

	if t == 1 && p1 > 0 {
		if yoyo {
			return 0
		}

		return 1
	}

	if t > p3 {
		u := (t - p3) / p1
		if yoyo {
			return 1.0 - u*u
		}

		return r + (t-r)*u*u*u*u
	}

	if yoyo {
		return 1.0
	}

	return r
}

func motionBackOut() [4]float32 {
	return [4]float32{0.33, 1.53, 0.69, 0.99}
}

func motionBackIn(t float32) float32 {
	return 1.0 - bezier(motionBackOut(), 1.0-t)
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
func (e Ease) Eval(t float32) float32 {
	switch e.Kind {
	case EaseKindLinear:
		return t
	case EaseKindBezier:
		if !(t > 0 && t < 1) {
			return t
		}

		if e.builtin != 0 && e.P == builtinControl(e.builtin) {
			return builtinEval(e.builtin, t)
		}

		if e.lut != nil && e.lut.p == e.P {
			return lutEval(e.lut.y[:], t)
		}

		return bezier(e.P, t)
	case EaseKindSteps:
		return stepsEase(e.P, t)
	case EaseKindRough:
		return roughEase(e.P, t)
	case EaseKindTable:
		if e.points != nil {
			return tableEval(*e.points, t)
		}

		return t
	case EaseKindSlow:
		return slowEase(e.P, scalar.Clamp(t, 0.0, 1.0))
	case EaseKindExpoScale:
		return e.expoScale(t)
	case EaseKindAnticipate:
		return anticipate(t)
	}

	if t <= 0.0 || t >= 1.0 {
		if t <= 0.0 {
			return 0.0
		}

		return 1.0
	}

	switch e.Mode {
	case EaseOut:
		return 1.0 - baseIn(&e, 1.0-t)
	case EaseInOut:
		if t < 0.5 {
			return 0.5 * baseIn(&e, 2.0*t)
		}

		return 1.0 - 0.5*baseIn(&e, 2.0-2.0*t)
	default:
		return baseIn(&e, t)
	}
}

func (e Ease) animationCurve() Curve {
	if e.Kind == EaseKindLinear {
		return Linear
	}

	if e.Kind == EaseKindPower && e.P[0] == 2 && e.Mode == EaseOut {
		return EaseOut
	}

	return e
}

func anticipate(t float32) float32 {
	if t == 1 {
		return 1
	}

	u := t * 2
	if u < 1 {
		return 0.5 * motionBackIn(u)
	}

	return 0.5 * (2 - float32(math.Pow(2, float64(-10*(u-1)))))
}

func (e Ease) expoScale(t float32) float32 {
	a, b := e.P[0], e.P[1]
	if !(a > 0.0 && b > 0.0) || float32(math.Abs(float64(b-a))) < 1e-9 {
		return t
	}

	inner := t
	if e.inner != nil {
		inner = e.inner.Eval(t)
	}

	if inner == 0 || inner == 1 {
		return inner
	}

	return (a*float32(math.Pow(float64(b/a), float64(inner))) - a) / (b - a)
}

func lutEval(y []float32, t float32) float32 {
	f := t * easeLutN
	i := int(f) // t in (0, 1): 0 .. easeLutN-1

	return y[i] + (y[i+1]-y[i])*(f-float32(i))
}

func builtinControl(id uint8) [4]float32 {
	switch id {
	case 1:
		return [4]float32{0.25, 0.1, 0.35, 1}
	case 2:
		return [4]float32{0.25, 0.1, 0.25, 1}
	case 3:
		return [4]float32{0.42, 0, 1, 1}
	case 4:
		return [4]float32{0, 0, 0.58, 1}
	case 5:
		return [4]float32{0.42, 0, 0.58, 1}
	case 6:
		return [4]float32{1.0 / 3, 0, 2.0 / 3, 1}
	case 7:
		return motionBackOut()
	}

	return [4]float32{}
}

func builtinEval(id uint8, t float32) float32 {
	f := t * easeLutN
	i := (int(id-1)*(easeLutN+1) + int(f)) * 4
	a := math.Float32frombits(binary.LittleEndian.Uint32([]byte(builtinSamples[i : i+4])))
	b := math.Float32frombits(binary.LittleEndian.Uint32([]byte(builtinSamples[i+4 : i+8])))

	return a + (b-a)*(f-float32(int(f)))
}

func sampleBezier(p [4]float32) Ease {
	e := Ease{Kind: EaseKindBezier, Mode: EaseAsIs, P: p, lut: &easeLut{p: p}}

	e.lut.y[easeLutN] = 1

	for i := 1; i < easeLutN; i++ {
		e.lut.y[i] = bezier(e.P, float32(i)/easeLutN)
	}

	return e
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

func indexHash(i int) uint32 {
	return uint32(int64(i)&math.MaxUint32) * 2654435761
}

// hash01 keeps random rough and wiggle curves deterministic.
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
	if t == 1 {
		return 0
	}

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
	if t == 1 {
		return 1
	}

	k := scalar.Clamp(p[0], 0.0, 0.999)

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
		return scalar.Clamp(t, 0, 1)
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

		y := x + (hash01(indexHash(i))-0.5)*p[0]*0.4*taper
		if p[3] != 0.0 {
			return scalar.Clamp(y, 0.0, 1.0)
		}

		return y
	}
	pos := float64(t) * float64(segments)
	i := int(pos)
	a, b := point(i), point(i+1)

	return a + (b-a)*float32(pos-float64(i))
}
