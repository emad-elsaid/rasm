//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"strings"
)

// EasePath builds an easing curve from an SVG path normalized to [0, 1].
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
	const seg = 32

	var (
		xy     [][2]float32
		cx, cy float32
	)

	cmd := byte('M')

	s := path
	for len(s) > 0 {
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

// EaseParser resolves local curve names before built-in easing expressions.
type EaseParser struct {
	names []easeName
}

type easeName struct {
	name string
	ease Ease
}

// Register adds or replaces a case-insensitive name before concurrent parsing begins.
func (p *EaseParser) Register(name string, e Ease) bool {
	if name == "" {
		return false
	}

	for i := range p.names {
		if strings.EqualFold(p.names[i].name, name) {
			p.names[i].ease = e

			return true
		}
	}

	p.names = append(p.names, easeName{name: name, ease: e})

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

// modeOf parses direction suffixes such as .in, .out, .inout and .easein.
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

// familyEase looks up a Penner curve family by name.
func familyEase(base string) (Ease, bool) {
	e := Ease{Mode: EaseOut, P: [4]float32{0, 0.3}}

	switch base {
	case "power0", "linear", "none":
		e.Kind = EaseKindLinear
	case "power1", "quad":
		e.Kind, e.P[0] = EaseKindPower, 2
	case "power2", "cubic":
		e.Kind, e.P[0] = EaseKindPower, 3
	case "power3", "quart":
		e.Kind, e.P[0] = EaseKindPower, 4
	case "power4", "quint", "strong":
		e.Kind, e.P[0] = EaseKindPower, 5
	case "sine":
		e.Kind = EaseKindSine
	case "expo":
		e.Kind = EaseKindExpo
	case "circ":
		e.Kind = EaseKindCirc
	case "back":
		e.Kind, e.P[0] = EaseKindBack, 1.70158
	case "elastic":
		e.Kind, e.P[0] = EaseKindElastic, 1
	case "bounce":
		e.Kind = EaseKindBounce
	default:
		return Ease{}, false
	}

	return e, true
}

// wholeEase resolves names that specify a complete curve.
func wholeEase(n string) (Ease, bool) {
	switch n {
	case "ease":
		return EaseBezier(0.25, 0.1, 0.25, 1), true
	case "ease-in", "easein":
		return EaseBezier(0.42, 0, 1, 1), true
	case "ease-out", "easeout":
		return EaseBezier(0, 0, 0.58, 1), true
	case "ease-in-out", "easeinout":
		return EaseBezier(0.42, 0, 0.58, 1), true
	case "bezier":
		return EaseBezier(1.0/3, 0, 2.0/3, 1), true
	case "backout":
		p := motionBackOut()

		return EaseBezier(p[0], p[1], p[2], p[3]), true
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

// ParseEase parses a built-in easing expression.
func ParseEase(name string) (Ease, bool) {
	var parser EaseParser

	return parser.Parse(name)
}

// Parse resolves a local name or parses an easing expression.
func (p *EaseParser) Parse(name string) (ease Ease, ok bool) {
	ease = Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
	if name == "" {
		return ease, false
	}

	name = strings.TrimLeft(name, " ")
	for _, named := range p.names {
		if strings.EqualFold(named.name, name) {
			return named.ease, true
		}
	}

	name, args, hasArgs := strings.Cut(name, "(")
	low := strings.ToLower(strings.ReplaceAll(name, " ", ""))
	// Read arguments from the .config(...) suffix.
	if idx := strings.Index(low, ".config"); idx >= 0 {
		low = low[:idx]
	}

	if low == "linear" && hasArgs {
		return parseLinear(args)
	}

	v, nargs, word := readArgs(args)
	if low == "cubic-bezier" && nargs == 4 {
		return EaseBezier(v[0], v[1], v[2], v[3]), true
	}

	if low == "steps" {
		return parseSteps(v[:nargs], word), true
	}

	if e, ok := wholeEase(low); ok {
		return e, true
	}

	switch low {
	case "backin", "backinout":
		return parseBack(low)
	case "slow", "exposcale":
		return p.parsePlugin(low, v[:nargs], word)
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

func linearStops(args string) [][2]float32 {
	var pts [][2]float32

	i := 0

	for i < len(args) && args[i] != ')' {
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

		pts = append(pts, [2]float32{x, float32(y)})
	}

	return pts
}

func parseLinear(args string) (Ease, bool) {
	pts := linearStops(args)
	n := len(pts)

	if n < 2 {
		return Ease{Kind: EaseKindLinear, Mode: EaseAsIs}, false
	}

	if pts[0][0] < 0.0 {
		pts[0][0] = 0.0
	}

	if pts[n-1][0] < 0.0 {
		pts[n-1][0] = 1.0
	}

	for k := 1; k < n-1; k++ { // stops without an input: spread between their neighbors
		if pts[k][0] >= 0.0 {
			continue
		}

		j := k + 1
		for pts[j][0] < 0.0 {
			j++
		}

		a, b := pts[k-1][0], pts[j][0]
		for m := k; m < j; m++ {
			pts[m][0] = a + (b-a)*float32(m-k+1)/float32(j-k+1)
		}

		k = j
	}

	return EasePoints(pts)
}

func parseBack(low string) (Ease, bool) {
	out := motionBackOut()
	rev := [4]float32{1 - out[2], 1 - out[3], 1 - out[0], 1 - out[1]}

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

func (p *EaseParser) parsePlugin(low string, v []float32, word string) (Ease, bool) {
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
		inner, _ = p.Parse(word)
	}

	a, b := float32(1.0), float32(2.0)
	if len(v) > 0 {
		a = v[0]
	}

	if len(v) > 1 {
		b = v[1]
	}

	ease = Ease{Kind: EaseKindExpoScale, Mode: EaseAsIs, inner: &inner, P: [4]float32{a, b}}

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

	return Ease{Kind: EaseKindRough, Mode: EaseAsIs, P: [4]float32{strength, points, taper, clamp}}, true
}

func parseFamily(low string, v []float32) (Ease, bool) {
	base, tail, dotted := strings.Cut(low, ".")
	// Joined names such as "quadin" and "sineinout".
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
