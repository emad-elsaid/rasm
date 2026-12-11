//go:build !noanim

// Ease paths, names and the string parser (port of anim/ease.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"strings"

	"github.com/emad-elsaid/bui-go/core"
)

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
	easeMu.Lock()
	defer easeMu.Unlock()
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
		if base == easeFamilies[i].name {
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
		if n == wholeBeziers[i].name {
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

func easeNamed(name string) (Ease, bool) {
	easeMu.RLock()
	defer easeMu.RUnlock()
	for i := range easePool.names {
		if core.StrCasecmp(easePool.names[i].name, name) == 0 {
			return easePool.names[i].ease, true
		}
	}
	return Ease{}, false
}

// EaseParse is BK_ease_parse: every ease by name, parsed once.
func EaseParse(name string, rEase *Ease) bool {
	*rEase = Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
	if name == "" {
		return false
	}
	name = strings.TrimLeft(name, " ")
	// registered names first (exact, before the lowercasing)
	if e, ok := easeNamed(name); ok {
		*rEase = e
		return true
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
	if low == "cubic-bezier" && nargs == 4 {
		*rEase = EaseBezier(v[0], v[1], v[2], v[3])
		return true
	}
	if low == "steps" {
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
	if low == "linear" && hasArgs { // linear(0, 0.25 75%, 1)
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
	if low == "backin" || low == "backinout" { // Motion's: reverse / mirror of backOut
		rev := [4]float32{1.0 - motionBackOut[2], 1.0 - motionBackOut[3], 1.0 - motionBackOut[0], 1.0 - motionBackOut[1]}
		if low == "backin" {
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
	if low == "slow" {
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
	if low == "exposcale" {
		inner := Ease{Kind: EaseKindLinear, Mode: EaseAsIs}
		if word != "" {
			EaseParse(word, &inner)
		}
		id, gen := poolAdd(nil, &inner)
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
		*rEase = Ease{Kind: EaseKindExpoScale, Mode: EaseAsIs, Table: uint16(id), P: [4]float32{a, b, 0, gen}}
		return true
	}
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
		if nargs > 0 {
			n = v[0]
		}
		return sampled(wiggleFn, []float32{n, typ}, 256, rEase)
	}
	if low == "custombounce" {
		n := float32(0.7)
		if nargs > 0 {
			n = v[0]
		}
		return sampled(customBounceFn, []float32{n}, 256, rEase)
	}
	if low == "rough" {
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
