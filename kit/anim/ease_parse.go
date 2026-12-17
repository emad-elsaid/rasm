//go:build !noanim

// Ease paths, names and the string parser (port of anim/ease.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"strings"
)

// EasePath is BK_ease_path: GSAP's CustomEase, an SVG path normalized to 0..1.
func EasePath(path string) (ease Ease, ok bool) {
	xy := pathPoints(path)
	if len(xy) < 2 { // normalized: x from the first to the last point, y likewise
		return ease, false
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

	return EasePoints(xy)
}

func pathPoints(path string) [][2]float32 {
	const (
		seg       = 32
		maxPoints = 4096
	)
	var xy [][2]float32
	var cx, cy float32
	cmd := byte('M')

	s := path
	for len(s) > 0 && len(xy) < maxPoints-seg {
		s = strings.TrimLeft(s, " ,\n\t")
		if len(s) == 0 {
			break
		}
		if (s[0] >= 'a' && s[0] <= 'z') || (s[0] >= 'A' && s[0] <= 'Z') {
			cmd = s[0]
			s = s[1:]
			continue
		}
		v, rest, ok := pathCoordinates(s, cmd, cx, cy)
		if !ok {
			break
		}
		s = rest

		if cmd == 'C' || cmd == 'c' { // sample the cubic
			xy = appendCubic(xy, cx, cy, v, seg)
			cx = v[4]
			cy = v[5]
		} else {
			xy = append(xy, [2]float32{v[0], v[1]})
			cx = v[0]
			cy = v[1]

			switch cmd {
			case 'M':
				cmd = 'L'
			case 'm':
				cmd = 'l'
			}
		}
	}

	return xy
}

func appendCubic(xy [][2]float32, cx, cy float32, v [6]float32, seg int) [][2]float32 {
	for k := 1; k <= seg; k++ {
		t := float32(k) / float32(seg)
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

	return xy
}

func pathCoordinates(s string, cmd byte, cx, cy float32) ([6]float32, string, bool) {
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
		return v, s, false
	}
	rel := cmd >= 'a' && cmd <= 'z'
	if rel {
		for i := 0; i < need; i += 2 {
			v[i] += cx
			v[i+1] += cy
		}
	}

	return v, s, true
}

// Names.

// EaseRegister is BK_ease_register: a name ParseEase finds.
func EaseRegister(name string, e *Ease) bool {
	if name == "" || e == nil {
		return false
	}
	easeMu.Lock()
	defer easeMu.Unlock()

	for i := range easePool.names {
		if strings.EqualFold(easePool.names[i].name, name) {
			easePool.names[i].ease = *e

			return true
		}
	}
	easePool.names = append(easePool.names, easeName{name: name, ease: *e})

	return true
}

// readArgs reads the arguments in parentheses ("75%" is 0.75), and a word.
func readArgs(s string) (v [8]float32, n int, word string) {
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

		wordStart := i
		for i < len(s) && s[i] != ',' && s[i] != ')' && s[i] != ' ' && s[i] != '}' {
			i++
		}
		word = strings.ToLower(s[wordStart:i])
	}

	return v, n, word
}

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
	{"power0", EaseKindLinear, 0},
	{"linear", EaseKindLinear, 0},
	{"none", EaseKindLinear, 0},
	{"power1", EaseKindPower, 2},
	{"quad", EaseKindPower, 2},
	{"power2", EaseKindPower, 3},
	{"cubic", EaseKindPower, 3},
	{"power3", EaseKindPower, 4},
	{"quart", EaseKindPower, 4},
	{"power4", EaseKindPower, 5},
	{"quint", EaseKindPower, 5},
	{"strong", EaseKindPower, 5},
	{"sine", EaseKindSine, 0},
	{"expo", EaseKindExpo, 0},
	{"circ", EaseKindCirc, 0},
	{"back", EaseKindBack, 1.70158},
	{"elastic", EaseKindElastic, 1},
	{"bounce", EaseKindBounce, 0},
}

// familyEase is family(): the Penner families by name.
func familyEase(base string) (Ease, bool) {
	for i := range easeFamilies {
		if base == easeFamilies[i].name {
			return Ease{Kind: easeFamilies[i].kind, Mode: EaseOut, P: [4]float32{easeFamilies[i].p0, 0.3, 0, 0}}, true
		}
	}

	return Ease{}, false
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
func wholeEase(n string) (Ease, bool) {
	for i := range wholeBeziers {
		if n == wholeBeziers[i].name {
			return EaseBezier(
				wholeBeziers[i].p[0],
				wholeBeziers[i].p[1],
				wholeBeziers[i].p[2],
				wholeBeziers[i].p[3],
			), true
		}
	}

	switch n {
	case "step-start", "constant":
		pos := StepsStart
		if n[0] == 'c' {
			pos = StepsEnd
		}

		return Ease{Kind: EaseKindSteps, Mode: EaseAsIs, P: [4]float32{1.0, float32(pos)}}, true
	case "step-end":
		return Ease{Kind: EaseKindSteps, Mode: EaseAsIs, P: [4]float32{1, StepsEnd}}, true
	case "circin":
		return Ease{Kind: EaseKindCirc, Mode: EaseIn}, true
	case "circout":
		return Ease{Kind: EaseKindCirc, Mode: EaseOut}, true
	case "circinout":
		return Ease{Kind: EaseKindCirc, Mode: EaseInOut}, true
	case "anticipate":
		return Ease{Kind: EaseKindAnticipate, Mode: EaseAsIs}, true
	}

	return Ease{}, false
}

func easeNamed(name string) (Ease, bool) {
	easeMu.RLock()
	defer easeMu.RUnlock()

	for i := range easePool.names {
		if strings.EqualFold(easePool.names[i].name, name) {
			return easePool.names[i].ease, true
		}
	}

	return Ease{}, false
}

// ParseEase is BK_ease_parse: every ease by name, parsed once.
func ParseEase(name string) (ease Ease, ok bool) {
	ease = Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
	if name == "" {
		return ease, false
	}
	name = strings.TrimLeft(name, " ")
	// registered names first (exact, before the lowercasing)
	if e, ok := easeNamed(name); ok {
		return e, true
	}
	name, args, hasArgs := strings.Cut(name, "(")
	low := strings.ToLower(strings.ReplaceAll(name, " ", ""))
	v, nargs, word := readArgs(args)
	// ".config(...)" (GSAP 2): the arguments are the config's
	if idx := strings.Index(low, ".config"); idx >= 0 {
		low = low[:idx]
	}

	if low == "cubic-bezier" && nargs == 4 {
		return EaseBezier(v[0], v[1], v[2], v[3]), true
	}
	if low == "steps" {
		return parseSteps(v[:nargs], word), true
	}
	if low == "linear" && hasArgs {
		return parseLinear(args)
	}
	if e, ok := wholeEase(low); ok {
		return e, true
	}

	switch low {
	case "backin", "backinout":
		return parseBack(low)
	case "slow", "exposcale":
		return parsePlugin(low, v[:nargs], word)
	case "wiggle", "custombounce":
		return parseSampled(low, v[:nargs], word)
	case "rough":
		return parseRough(args, v[:nargs], word)
	default:
		return parseFamily(low, v[:nargs])
	}
}

func parseSteps(v []float32, word string) Ease {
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
	if len(v) > 0 {
		n = v[0]
	}

	return Ease{Kind: EaseKindSteps, Mode: EaseAsIs, P: [4]float32{n, float32(pos)}}
}

func linearStops(args string) []float32 {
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

	return pts
}

func parseLinear(args string) (Ease, bool) {
	pts := linearStops(args)
	n := len(pts) / 2
	if n < 2 {
		return Ease{Kind: EaseKindLinear, Mode: EaseAsIs}, false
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

	return EasePoints(flatPairs(pts))
}

func parseBack(low string) (Ease, bool) {
	rev := [4]float32{1.0 - motionBackOut[2], 1.0 - motionBackOut[3], 1.0 - motionBackOut[0], 1.0 - motionBackOut[1]}
	if low == "backin" {
		return EaseBezier(rev[0], rev[1], rev[2], rev[3]), true
	}
	in := EaseBezier(rev[0], rev[1], rev[2], rev[3])
	xy := make([][2]float32, 65)

	for i := range 65 {
		t := float32(i) / 64.0
		xy[i][0] = t
		if t < 0.5 {
			xy[i][1] = 0.5 * in.Eval(2.0*t)
		} else {
			xy[i][1] = 1.0 - 0.5*in.Eval(2.0-2.0*t)
		}
	}

	return EasePoints(xy)
}

func parsePlugin(low string, v []float32, word string) (Ease, bool) {
	var ease Ease
	if low == "slow" {
		a, b, c := float32(0.7), float32(0.7), float32(0.0)
		if len(v) > 0 {
			a = v[0]
		}
		if len(v) > 1 {
			b = v[1]
		}
		if len(v) > 2 {
			c = v[2]
		}
		ease = Ease{Kind: EaseKindSlow, Mode: EaseAsIs, P: [4]float32{a, b, c, 0}}

		return ease, true
	}

	inner := Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
	if word != "" {
		inner, _ = ParseEase(word)
	}
	id, gen := poolAdd(nil, &inner)
	if id == 0 {
		return Ease{Kind: EaseKindLinear, Mode: EaseAsIs}, false
	}
	a, b := float32(1.0), float32(2.0)
	if len(v) > 0 {
		a = v[0]
	}
	if len(v) > 1 {
		b = v[1]
	}
	ease = Ease{Kind: EaseKindExpoScale, Mode: EaseAsIs, Table: uint16(id), P: [4]float32{a, b, 0, gen}}

	return ease, true
}

func parseSampled(low string, v []float32, word string) (Ease, bool) {
	if low == "wiggle" {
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
		if len(v) > 0 {
			n = v[0]
		}

		return sampled(wiggleFn, []float32{n, typ}, 256)
	}

	n := float32(0.7)
	if len(v) > 0 {
		n = v[0]
	}

	return sampled(customBounceFn, []float32{n}, 256)
}

func parseRough(args string, v []float32, word string) (Ease, bool) {
	// rough({strength: 1, points: 20, taper: none, clamp: false})
	strength, points := float32(1.0), float32(20.0)
	if len(v) > 0 {
		strength = v[0]
	}
	if len(v) > 1 {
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

	return roughEase([4]float32{strength, points, taper, clamp}, &none)
}

func parseFamily(low string, v []float32) (Ease, bool) {
	base, tail, dotted := strings.Cut(low, ".")
	if len(base) >= 32 {
		return Ease{Kind: EaseKindLinear, Mode: EaseAsIs}, false
	}
	// Motion's and Blender's run-together names: "quadin", "sineinout"
	modes := []string{"inout", "in", "out"}
	if !dotted {
		for _, m := range modes {
			if len(base) > len(m) && strings.HasSuffix(base, m) {
				head := base[:len(base)-len(m)]
				if _, ok := familyEase(head); ok {
					base = head
					tail = m
					break
				}
			}
		}
	}
	ease, ok := familyEase(base)
	mode := modeOf(tail, EaseOut)
	if !ok || mode < 0 {
		return Ease{Kind: EaseKindLinear, Mode: EaseAsIs}, false
	}
	if ease.Kind == EaseKindLinear {
		ease.Mode = EaseAsIs
	} else {
		ease.Mode = uint8(mode)
	}
	if ease.Kind == EaseKindBack && len(v) > 0 {
		ease.P[0] = v[0]
	}
	if ease.Kind == EaseKindElastic {
		ease.P[0], ease.P[1] = 1.0, 0.3
		if mode == EaseInOut {
			ease.P[1] = 0.45
		}
		copy(ease.P[:2], v)
	}

	return ease, true
}

func flatPairs(flat []float32) [][2]float32 {
	xy := make([][2]float32, len(flat)/2)
	for i := range xy {
		xy[i][0] = flat[2*i]
		xy[i][1] = flat[2*i+1]
	}

	return xy
}
