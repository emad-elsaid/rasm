//go:build !noanim

// Easing: the Penner families, cubic curves, steps and sampled tables (port of anim/ease.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"slices"
	"strings"

	"github.com/emad-elsaid/bui-go/core"
)

const piF = float32(3.14159265358979)

// Ease kinds (BK_EASE_*).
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
)

// How the base curve is used (BK_EASE_*).
const (
	EaseIn = iota
	EaseOut
	EaseInOut
	EaseAsIs
)

// Step positions (BK_STEPS_*).
const (
	StepsEnd = iota
	StepsStart
	StepsNone
	StepsBoth
)

// EasePoolMax is BK_EASE_POOL_MAX: the pool's ids are 16 bits.
const EasePoolMax = 65535

// Ease is BKEase: a parsed curve.
type Ease struct {
	Kind  uint8 // Ease*
	Mode  uint8 // EaseIn .. EaseAsIs
	Table uint16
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

// poolGen is POOL_GEN, the p[] slot holding the generation.
const poolGen = 3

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

var easeLuts []easeLut

func easeExit() {
	easePool.tables = nil
	easePool.names = nil
	easePool.gen++
	easeLuts = nil
}

// poolAdd is pool_add: the id of a table with this content, or 0 when the pool is full.
func poolAdd(xy []float32, inner *Ease) int {
	var innerEase Ease
	if inner != nil {
		innerEase = *inner
	}
	for i := range easePool.tables {
		tb := &easePool.tables[i]
		if tb.inner == innerEase && slices.Equal(tb.xy, xy) {
			return i + 1
		}
	}
	if len(easePool.tables) >= EasePoolMax {
		return 0
	}
	easePool.tables = append(easePool.tables, easeTable{xy: xy, inner: innerEase})
	return len(easePool.tables)
}

// poolGet is pool_get: the table an ease points to, or nil (none or from before AnimExit).
func poolGet(e *Ease) *easeTable {
	if e.Table != 0 && int(e.Table) <= len(easePool.tables) && e.P[poolGen] == float32(easePool.gen) {
		return &easePool.tables[e.Table-1]
	}
	return nil
}

func tableEval(tb *easeTable, x float32) float32 {
	p := tb.xy
	if x <= p[0] {
		return p[1]
	}
	if x >= p[2*(len(tb.xy)/2-1)] {
		return p[2*(len(tb.xy)/2-1)+1]
	}
	lo, hi := 0, len(tb.xy)/2-1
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
	x = clampf(x, -126.0, 126.0)
	fi := float32(int(x+126.0) - 126)
	f := x - fi
	p := 1.0 + f*(0.6931472+f*(0.2402265+f*(0.0555041+f*(0.0096181+f*0.0013334))))
	bits := uint32(int(fi)+127) << 23
	return math.Float32frombits(bits) * p
}

// clampedInt is clamped_int: an int from a user's float, clamped first (NaN: lo).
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
	for i := 0; i < 8; i++ {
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
	n := clampedInt(p[0], 1, 1000000)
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
	if pos == StepsNone {
		jumps = n - 1
	} else if pos == StepsBoth {
		jumps = n + 1
	}
	if jumps > 0 {
		return clampf(float32(step)/float32(jumps), 0.0, 1.0)
	}
	return 1.0
}

// slowEase is GSAP's SlowMo: ease in, linear through the middle, ease out.
func slowEase(p [4]float32, t float32) float32 {
	ratio := minf(1.0, p[0])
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

// motionBackOut is Motion's backOut: cubic-bezier(0.33, 1.53, 0.69, 0.99).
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
		return 1.0 - float32(math.Sqrt(float64(maxf(0.0, 1.0-t*t))))
	case EaseKindBack:
		s := e.P[0]
		return t * t * ((s+1.0)*t - s)
	case EaseKindElastic:
		a := maxf(1.0, e.P[0])
		period := maxf(e.P[1]/minf(1.0, maxf(e.P[0], 1e-3)), 1e-3)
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

// EaseEval is BK_ease_eval: the eased value of t (0 .. 1; outside it, curves go on).
func EaseEval(e *Ease, t float32) float32 {
	switch e.Kind {
	case EaseKindLinear:
		return t
	case EaseKindBezier:
		if !(t > 0.0 && t < 1.0) { // the ends, and NaN
			return t
		}
		if e.Table != 0 && int(e.Table) <= len(easeLuts) && easeLuts[e.Table-1].p == e.P {
			return lutEval(easeLuts[e.Table-1].y, t)
		}
		return bezier(e.P, t)
	case EaseKindSteps:
		return stepsEase(e.P, t)
	case EaseKindTable:
		tb := poolGet(e)
		if tb != nil {
			return tableEval(tb, t)
		}
		return t
	case EaseKindSlow:
		return slowEase(e.P, clampf(t, 0.0, 1.0))
	case EaseKindExpoScale:
		a, b := e.P[0], e.P[1]
		if !(a > 0.0 && b > 0.0) || float32(math.Abs(float64(b-a))) < 1e-9 {
			return t
		}
		tb := poolGet(e)
		inner := t
		if tb != nil {
			inner = EaseEval(&tb.inner, t)
		}
		return (a*float32(math.Pow(float64(b/a), float64(inner))) - a) / (b - a)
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

func bezierLut(p [4]float32) uint16 {
	for i := range easeLuts {
		if easeLuts[i].p == p {
			return uint16(i + 1)
		}
	}
	if len(easeLuts) >= 0xffff {
		return 0 // solve instead
	}
	y := make([]float32, easeLutN+1)
	for i := 0; i <= easeLutN; i++ {
		x := float32(i) / easeLutN
		if i == 0 {
			y[i] = 0.0
		} else if i == easeLutN {
			y[i] = 1.0
		} else {
			y[i] = bezier(p, x)
		}
	}
	easeLuts = append(easeLuts, easeLut{p: p, y: y})
	return uint16(len(easeLuts))
}

func lutEval(y []float32, t float32) float32 {
	f := t * easeLutN
	i := int(f) // t in (0, 1): 0 .. easeLutN-1
	return y[i] + (y[i+1]-y[i])*(f-float32(i))
}

// EaseKindBezier is BK_ease_bezier: Motion's array form and CSS's cubic-bezier().
func EaseBezier(x1, y1, x2, y2 float32) Ease {
	e := Ease{
		Kind: EaseKindBezier,
		Mode: EaseAsIs,
		P: [4]float32{
			clampf(finiteOr32(x1, 0.0), 0.0, 1.0),
			finiteOr32(y1, 0.0),
			clampf(finiteOr32(x2, 0.0), 0.0, 1.0),
			finiteOr32(y2, 0.0),
		},
	}
	e.Table = bezierLut(e.P)
	return e
}

// Tables: points, paths and generated curves.

// EasePoints is BK_ease_points: a curve through (x, y) points, x ascending.
func EasePoints(xy [][2]float32, rEase *Ease) bool {
	*rEase = Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
	if len(xy) < 2 {
		return false
	}
	flat := make([]float32, 2*len(xy))
	for i := range xy {
		flat[2*i] = xy[i][0]
		flat[2*i+1] = xy[i][1]
	}
	for _, v := range flat {
		if !isFinite32(v) {
			return false
		}
	}
	for i := 1; i < len(xy); i++ {
		if flat[2*i] < flat[2*i-2] {
			flat[2*i] = flat[2*i-2]
		}
	}
	id := poolAdd(flat, nil)
	if id == 0 {
		return false
	}
	*rEase = Ease{Kind: EaseKindTable, Mode: EaseAsIs, Table: uint16(id), P: [4]float32{0, 0, 0, float32(easePool.gen)}}
	return true
}

// sampled is a curve sampled from a function at n x's (generated eases).
func sampled(fn func(p []float32, t float32) float32, p []float32, n int, rEase *Ease) bool {
	xy := make([][2]float32, n)
	for i := 0; i < n; i++ {
		x := float32(i) / float32(n-1)
		xy[i][0] = x
		xy[i][1] = fn(p, x)
	}
	return EasePoints(xy, rEase)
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

// wiggleFn is GSAP's CustomWiggle: oscillates p[0] times around 0.
func wiggleFn(p []float32, t float32) float32 {
	n := maxf(1.0, p[0])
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

// customBounceFn is GSAP's CustomBounce: a drop, then bounces that shrink by strength.
func customBounceFn(p []float32, t float32) float32 {
	k := clampf(p[0], 0.0, 0.999)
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

// roughEase is GSAP's RoughEase: a template ease with seeded noise.
func roughEase(p [4]float32, tmpl *Ease, rEase *Ease) bool {
	n := clampedInt(p[1], 2, 200) + 2
	xy := make([][2]float32, n)
	xy[0][0] = 0.0
	xy[0][1] = 0.0
	for i := 1; i < n-1; i++ {
		x := float32(i) / float32(n-1)
		taper := float32(1.0)
		tp := clampedInt(p[2], 0, 3)
		if tp == 1 || tp == 3 {
			taper *= x
		}
		if tp == 2 || tp == 3 {
			taper *= 1.0 - x
		}
		y := EaseEval(tmpl, x) + (hash01(uint32(i)*2654435761)-0.5)*p[0]*0.4*taper
		if p[3] != 0.0 {
			y = clampf(y, 0.0, 1.0)
		}
		xy[i][0] = x
		xy[i][1] = y
	}
	xy[n-1][0] = 1.0
	xy[n-1][1] = 1.0
	return EasePoints(xy, rEase)
}

// EasePath is BK_ease_path: GSAP's CustomEase, an SVG path normalized to 0..1.
func EasePath(path string, rEase *Ease) bool {
	const (
		seg = 32
		max = 4096
	)
	var xy [][2]float32
	var cx, cy float32
	cmd := byte('M')
	s := path
	for len(s) > 0 && len(xy) < max-seg {
		for len(s) > 0 && (s[0] == ' ' || s[0] == ',' || s[0] == '\n' || s[0] == '\t') {
			s = s[1:]
		}
		if len(s) == 0 {
			break
		}
		if (s[0] >= 'a' && s[0] <= 'z') || (s[0] >= 'A' && s[0] <= 'Z') {
			cmd = s[0]
			s = s[1:]
			continue
		}
		need := 2
		if cmd == 'C' || cmd == 'c' {
			need = 6
		}
		var v [6]float32
		got := 0
		for ; got < need; got++ {
			for len(s) > 0 && (s[0] == ' ' || s[0] == ',') {
				s = s[1:]
			}
			f, rest, ok := scanFloatPrefix(s)
			if !ok {
				break
			}
			v[got] = float32(f)
			s = rest
		}
		if got < need {
			break
		}
		rel := cmd >= 'a' && cmd <= 'z'
		if rel {
			for i := 0; i < need; i += 2 {
				v[i] += cx
				v[i+1] += cy
			}
		}
		if cmd == 'C' || cmd == 'c' { // sample the cubic
			for k := 1; k <= seg; k++ {
				t := float32(k) / seg
				u := 1.0 - t
				b0 := u * u * u
				b1 := 3 * u * u * t
				b2 := 3 * u * t * t
				b3 := t * t * t
				xy = append(xy, [2]float32{
					b0*cx + b1*v[0] + b2*v[2] + b3*v[4],
					b0*cy + b1*v[1] + b2*v[3] + b3*v[5],
				})
			}
			cx = v[4]
			cy = v[5]
		} else {
			xy = append(xy, [2]float32{v[0], v[1]})
			cx = v[0]
			cy = v[1]
			if cmd == 'M' {
				cmd = 'L'
			} else if cmd == 'm' {
				cmd = 'l'
			}
		}
	}
	if len(xy) < 2 { // normalized: x from the first to the last point, y likewise
		return false
	}
	x0, x1 := xy[0][0], xy[len(xy)-1][0]
	y0, y1 := xy[0][1], xy[len(xy)-1][1]
	sx, sy := float32(1.0), float32(1.0)
	if float32(math.Abs(float64(x1-x0))) > 1e-9 {
		sx = 1.0 / (x1 - x0)
	}
	if float32(math.Abs(float64(y1-y0))) > 1e-9 {
		sy = 1.0 / (y1 - y0)
	}
	for i := range xy {
		xy[i][0] = (xy[i][0] - x0) * sx
		xy[i][1] = (xy[i][1] - y0) * sy
	}
	return EasePoints(xy, rEase)
}

// Names.

// EaseRegister is BK_ease_register: a name EaseParse finds.
func EaseRegister(name string, e *Ease) bool {
	if name == "" || e == nil {
		return false
	}
	for i := range easePool.names {
		if core.StrCasecmp(easePool.names[i].name, name) == 0 {
			easePool.names[i].ease = *e
			return true
		}
	}
	easePool.names = append(easePool.names, easeName{name: name, ease: *e})
	return true
}

// readArgs reads the arguments in parentheses ("75%" is 0.75), and a word in rWord.
func readArgs(s string, v []float32, rWord *string) int {
	n := 0
	if rWord != nil {
		*rWord = ""
	}
	i := 0
	for i < len(s) && s[i] != ')' {
		for i < len(s) && (s[i] == ' ' || s[i] == ',' || s[i] == '(' || s[i] == '{' || s[i] == '}') {
			i++
		}
		if i >= len(s) || s[i] == ')' {
			break
		}
		f, rest, ok := scanFloatPrefix(s[i:])
		if ok {
			fv := finiteOr32(float32(f), 0.0)
			pct := strings.HasPrefix(rest, "%")
			if pct {
				fv /= 100.0
				rest = rest[1:]
			}
			if n < len(v) {
				v[n] = fv
				n++
			}
			i = len(s) - len(rest)
			continue
		}
		var wb strings.Builder
		for i < len(s) && s[i] != ',' && s[i] != ')' && s[i] != ' ' && s[i] != '}' {
			if rWord != nil && wb.Len()+1 < 32 {
				wb.WriteByte(asciiLower(s[i]))
			}
			i++
		}
		if rWord != nil {
			*rWord = wb.String()
		}
	}
	return n
}

func eqStr(a, b string) bool { return a == b }

// modeOf is the mode after a GSAP name: ".in", ".out", ".inout", the old ".easein" ...
func modeOf(suffix string, fallback int) int {
	if suffix == "" {
		return fallback
	}
	switch suffix {
	case "in", "easein":
		return EaseIn
	case "out", "easeout":
		return EaseOut
	case "inout", "easeinout":
		return EaseInOut
	}
	return -1
}

var easeFamilies = []struct {
	name string
	kind uint8
	p0   float32
}{
	{"power0", EaseKindLinear, 0}, {"linear", EaseKindLinear, 0}, {"none", EaseKindLinear, 0},
	{"power1", EaseKindPower, 2}, {"quad", EaseKindPower, 2}, {"power2", EaseKindPower, 3},
	{"cubic", EaseKindPower, 3}, {"power3", EaseKindPower, 4}, {"quart", EaseKindPower, 4},
	{"power4", EaseKindPower, 5}, {"quint", EaseKindPower, 5}, {"strong", EaseKindPower, 5},
	{"sine", EaseKindSine, 0}, {"expo", EaseKindExpo, 0}, {"circ", EaseKindCirc, 0},
	{"back", EaseKindBack, 1.70158}, {"elastic", EaseKindElastic, 1}, {"bounce", EaseKindBounce, 0},
}

// familyEase is family(): the Penner families by name.
func familyEase(base string, e *Ease) bool {
	for i := range easeFamilies {
		if eqStr(base, easeFamilies[i].name) {
			*e = Ease{Kind: easeFamilies[i].kind, Mode: EaseOut, P: [4]float32{easeFamilies[i].p0, 0.3, 0, 0}}
			return true
		}
	}
	return false
}

var wholeBeziers = []struct {
	name string
	p    [4]float32
}{
	{"ease", [4]float32{0.25, 0.1, 0.25, 1.0}},
	{"ease-in", [4]float32{0.42, 0, 1, 1}},
	{"ease-out", [4]float32{0, 0, 0.58, 1}},
	{"ease-in-out", [4]float32{0.42, 0, 0.58, 1}},
	{"easein", [4]float32{0.42, 0, 1, 1}},
	{"easeout", [4]float32{0, 0, 0.58, 1}},
	{"easeinout", [4]float32{0.42, 0, 0.58, 1}},
	{"bezier", [4]float32{1.0 / 3, 0, 2.0 / 3, 1}},
	{"backout", [4]float32{0.33, 1.53, 0.69, 0.99}},
}

// wholeEase is whole(): names that are one curve (CSS, Motion, Blender).
func wholeEase(n string, e *Ease) bool {
	for i := range wholeBeziers {
		if eqStr(n, wholeBeziers[i].name) {
			*e = EaseBezier(wholeBeziers[i].p[0], wholeBeziers[i].p[1], wholeBeziers[i].p[2], wholeBeziers[i].p[3])
			return true
		}
	}
	switch n {
	case "step-start", "constant":
		pos := StepsStart
		if n[0] == 'c' {
			pos = StepsEnd
		}
		*e = Ease{Kind: EaseKindSteps, Mode: EaseAsIs, P: [4]float32{1.0, float32(pos)}}
		return true
	case "step-end":
		*e = Ease{Kind: EaseKindSteps, Mode: EaseAsIs, P: [4]float32{1, StepsEnd}}
		return true
	case "circin":
		*e = Ease{Kind: EaseKindCirc, Mode: EaseIn}
		return true
	case "circout":
		*e = Ease{Kind: EaseKindCirc, Mode: EaseOut}
		return true
	case "circinout":
		*e = Ease{Kind: EaseKindCirc, Mode: EaseInOut}
		return true
	case "anticipate":
		*e = Ease{Kind: EaseKindAnticipate, Mode: EaseAsIs}
		return true
	}
	return false
}

// EaseParse is BK_ease_parse: every ease by name, parsed once.
func EaseParse(name string, rEase *Ease) bool {
	*rEase = Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
	if name == "" {
		return false
	}
	name = strings.TrimLeft(name, " ")
	// registered names first (exact, before the lowercasing)
	for i := range easePool.names {
		if core.StrCasecmp(easePool.names[i].name, name) == 0 {
			*rEase = easePool.names[i].ease
			return true
		}
	}
	var lowB strings.Builder
	lowB.Grow(64)
	args := ""
	hasArgs := false
	for i := 0; i < len(name) && lowB.Len()+1 < 64; i++ {
		if name[i] == '(' {
			args = name[i+1:]
			hasArgs = true
			break
		}
		if name[i] != ' ' {
			lowB.WriteByte(asciiLower(name[i]))
		}
	}
	low := lowB.String()
	var v [8]float32
	word := ""
	nargs := 0
	if hasArgs {
		nargs = readArgs(args, v[:], &word)
	}
	// ".config(...)" (GSAP 2): the arguments are the config's
	if idx := strings.Index(low, ".config"); idx >= 0 {
		low = low[:idx]
	}

	// curves given whole
	if eqStr(low, "cubic-bezier") && nargs == 4 {
		*rEase = EaseBezier(v[0], v[1], v[2], v[3])
		return true
	}
	if eqStr(low, "steps") {
		pos := StepsEnd
		switch word {
		case "start", "jump-start":
			pos = StepsStart
		case "jump-none":
			pos = StepsNone
		case "jump-both":
			pos = StepsBoth
		}
		n := float32(1.0)
		if nargs > 0 {
			n = v[0]
		}
		*rEase = Ease{Kind: EaseKindSteps, Mode: EaseAsIs, P: [4]float32{n, float32(pos)}}
		return true
	}
	if eqStr(low, "linear") && hasArgs { // linear(0, 0.25 75%, 1)
		pts := make([]float32, 0, 128)
		i := 0
		n := 0
		for i < len(args) && args[i] != ')' && n < 64 {
			for i < len(args) && (args[i] == ' ' || args[i] == ',') {
				i++
			}
			y, rest, ok := scanFloatPrefix(args[i:])
			if !ok {
				break
			}
			i = len(args) - len(rest)
			x := float32(-1.0)
			for i < len(args) && args[i] == ' ' {
				i++
			}
			maybe, rest2, ok2 := scanFloatPrefix(args[i:])
			if ok2 && strings.HasPrefix(rest2, "%") {
				x = float32(maybe) / 100.0
				i = len(args) - len(rest2) + 1
			}
			pts = append(pts, x, float32(y))
			n++
		}
		if n < 2 {
			return false
		}
		if pts[0] < 0.0 {
			pts[0] = 0.0
		}
		if pts[2*(n-1)] < 0.0 {
			pts[2*(n-1)] = 1.0
		}
		for k := 1; k < n-1; k++ { // stops without an input: spread between their neighbors
			if pts[2*k] >= 0.0 {
				continue
			}
			j := k + 1
			for pts[2*j] < 0.0 {
				j++
			}
			a, b := pts[2*(k-1)], pts[2*j]
			for m := k; m < j; m++ {
				pts[2*m] = a + (b-a)*float32(m-k+1)/float32(j-k+1)
			}
		}
		return EasePoints(flatPairs(pts), rEase)
	}
	if wholeEase(low, rEase) {
		return true
	}
	if eqStr(low, "backin") || eqStr(low, "backinout") { // Motion's: reverse / mirror of backOut
		rev := [4]float32{1.0 - motionBackOut[2], 1.0 - motionBackOut[3], 1.0 - motionBackOut[0], 1.0 - motionBackOut[1]}
		if eqStr(low, "backin") {
			*rEase = EaseBezier(rev[0], rev[1], rev[2], rev[3])
			return true
		}
		in := EaseBezier(rev[0], rev[1], rev[2], rev[3])
		xy := make([][2]float32, 65)
		for i := 0; i <= 64; i++ {
			t := float32(i) / 64.0
			xy[i][0] = t
			if t < 0.5 {
				xy[i][1] = 0.5 * EaseEval(&in, 2.0*t)
			} else {
				xy[i][1] = 1.0 - 0.5*EaseEval(&in, 2.0-2.0*t)
			}
		}
		return EasePoints(xy, rEase)
	}
	// EasePack and the ease plugins
	if eqStr(low, "slow") {
		a, b, c := float32(0.7), float32(0.7), float32(0.0)
		if nargs > 0 {
			a = v[0]
		}
		if nargs > 1 {
			b = v[1]
		}
		if nargs > 2 {
			c = v[2]
		}
		*rEase = Ease{Kind: EaseKindSlow, Mode: EaseAsIs, P: [4]float32{a, b, c, 0}}
		return true
	}
	if eqStr(low, "exposcale") {
		inner := Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
		if word != "" {
			EaseParse(word, &inner)
		}
		id := poolAdd(nil, &inner)
		if id == 0 {
			return false
		}
		a, b := float32(1.0), float32(2.0)
		if nargs > 0 {
			a = v[0]
		}
		if nargs > 1 {
			b = v[1]
		}
		*rEase = Ease{Kind: EaseKindExpoScale, Mode: EaseAsIs, Table: uint16(id), P: [4]float32{a, b, 0, float32(easePool.gen)}}
		return true
	}
	if eqStr(low, "wiggle") {
		typ := float32(0)
		switch word {
		case "easeinout":
			typ = 1
		case "anticipate":
			typ = 2
		case "uniform":
			typ = 3
		case "random":
			typ = 4
		}
		n := float32(10.0)
		if nargs > 0 {
			n = v[0]
		}
		return sampled(wiggleFn, []float32{n, typ}, 256, rEase)
	}
	if eqStr(low, "custombounce") {
		n := float32(0.7)
		if nargs > 0 {
			n = v[0]
		}
		return sampled(customBounceFn, []float32{n}, 256, rEase)
	}
	if eqStr(low, "rough") {
		// rough({strength: 1, points: 20, taper: none, clamp: false})
		strength, points := float32(1.0), float32(20.0)
		if nargs > 0 {
			strength = v[0]
		}
		if nargs > 1 {
			points = v[1]
		}
		taper := float32(0)
		switch word {
		case "in":
			taper = 1
		case "out":
			taper = 2
		case "both":
			taper = 3
		}
		clamp := float32(0)
		if strings.Contains(args, "clamp: true") || strings.Contains(args, "clamp:true") {
			clamp = 1
		}
		none := Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
		return roughEase([4]float32{strength, points, taper, clamp}, &none, rEase)
	}

	// the Penner families: "power2.out", "back.inOut(2)", "Power2.easeOut", "quad"
	base := low
	tail := ""
	if dot := strings.Index(low, "."); dot >= 0 {
		base = low[:dot]
		tail = low[dot+1:]
	}
	if len(base) >= 32 {
		return false
	}
	// Motion's and Blender's run-together names: "quadin", "sineinout"
	modes := []string{"inout", "in", "out"}
	if !strings.Contains(low, ".") {
		for _, m := range modes {
			if len(base) > len(m) && strings.HasSuffix(base, m) {
				head := base[:len(base)-len(m)]
				var probe Ease
				if familyEase(head, &probe) {
					base = head
					tail = m
					break
				}
			}
		}
	}
	if !familyEase(base, rEase) {
		*rEase = Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
		return false
	}
	mode := modeOf(tail, EaseOut)
	if mode < 0 {
		*rEase = Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
		return false
	}
	if rEase.Kind == EaseKindLinear {
		rEase.Mode = EaseAsIs
	} else {
		rEase.Mode = uint8(mode)
	}
	if rEase.Kind == EaseKindBack && nargs > 0 {
		rEase.P[0] = v[0]
	}
	if rEase.Kind == EaseKindElastic {
		if nargs > 0 {
			rEase.P[0] = v[0]
		} else {
			rEase.P[0] = 1.0
		}
		if nargs > 1 {
			rEase.P[1] = v[1]
		} else if mode == EaseInOut {
			rEase.P[1] = 0.45
		} else {
			rEase.P[1] = 0.3
		}
	}
	return true
}

func flatPairs(flat []float32) [][2]float32 {
	xy := make([][2]float32, len(flat)/2)
	for i := range xy {
		xy[i][0] = flat[2*i]
		xy[i][1] = flat[2*i+1]
	}
	return xy
}
