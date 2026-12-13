// Motion props: Initial/Animate/Transition on the kit
// animation engine, from the node's first frame.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/anim"
)

// mountMotion starts the node's Initial/Animate tween. Upstream mounts at
// construction; the kit clock then drives it.
func mountMotion(n *kit.Node, m *Motion) {
	if n == nil || m == nil || !kit.AnimAvailable() {
		return
	}
	if len(m.Initial) == 0 && len(m.Animate) == 0 {
		return
	}
	vars := kit.MotionVarsDefault()
	var tracks []kit.Track
	// initial-only props hold their value: upstream folds them into the
	// tween, so the first tick (not the constructor) writes them
	for name, v := range m.Initial {
		if _, animating := m.Animate[name]; !animating {
			if tr, ok := motionTrack(name, v, v); ok {
				tracks = append(tracks, tr)
			}
		}
	}
	for name, to := range m.Animate {
		if tr, ok := motionTrack(name, m.Initial[name], to); ok {
			tracks = append(tracks, tr)
		}
	}
	applyTimes(tracks, m.Transition)
	applyTransition(&vars, m.Transition, tracks, givenKeys(m.Animate))
	if len(tracks) > 0 {
		kit.Tween(&kit.AnimNode, n, tracks, &vars)
	}
}

// motionTrack is one property: values[0] is where it starts when Initial
// has the property, values[1] is where it goes.
func motionTrack(name string, from, to any) (kit.Track, bool) {
	tr := kit.Track{Prop: kit.AnimProp(name), N: 1}
	if tr.Prop == 0 {
		return tr, false
	}
	if color, ok := motionColor(to); ok {
		tr.N, tr.Unit = 4, kit.UnitColor
		start, haveFrom := motionColor(from)
		if haveFrom {
			tr.NKeys = 2
			tr.Values = append(start[:], color[:]...)
		} else {
			tr.NKeys = 1
			tr.Values = color[:]
		}
		return tr, true
	}
	keys, ok := motionScalars(to)
	if !ok {
		return tr, false
	}
	if f, ok := motionScalar(from); ok {
		keys = append([]scalar{f}, keys...)
	}
	return tr, fillScalarTrack(&tr, keys)
}

// scalar is a parsed number: "50%" is {50, UnitPercent, 0}, "+=2" is {2, UnitNone, 1}.
type scalar struct {
	V    float32
	Unit int
	Rel  int
}

// fillScalarTrack copies keys into tr, keeping relative ops. Units must
// agree (unitless matches any); the node target stores plain numbers and
// does not convert them, so mixed units reject the track.
func fillScalarTrack(tr *kit.Track, keys []scalar) bool {
	if len(keys) == 0 {
		return false
	}
	unit, relative := anim.UnitNone, false
	tr.Values = make([]float32, len(keys))
	rel := make([]int8, len(keys))
	for i, k := range keys {
		if k.Unit != anim.UnitNone {
			if unit != anim.UnitNone && unit != k.Unit {
				return false
			}
			unit = k.Unit
		}
		tr.Values[i] = k.V
		rel[i] = int8(k.Rel)
		relative = relative || k.Rel != 0
	}
	tr.NKeys, tr.Unit = len(keys), unit
	if relative {
		tr.Rel = rel
	}
	return true
}

// applyTimes maps Motion's `times` (keyframe positions 0..1) and a
// per-segment `ease` list onto the tracks.
func applyTimes(tracks []kit.Track, t map[string]any) {
	if t == nil {
		return
	}
	if times, ok := motionFloats(t["times"]); ok {
		for i := range tracks {
			if tracks[i].NKeys == len(times) {
				tracks[i].Times = times
			}
		}
	}
	if eases, ok := motionEaseList(t["ease"]); ok {
		for i := range tracks {
			if tracks[i].NKeys-1 == len(eases) {
				tracks[i].Eases = eases
			}
		}
	}
}

// motionFloats reads a []float64 or []any of numbers.
func motionFloats(v any) ([]float32, bool) {
	var list []any
	switch x := v.(type) {
	case []float64:
		out := make([]float32, len(x))
		for i := range x {
			out[i] = float32(x[i])
		}
		return out, true
	case []float32:
		return append([]float32(nil), x...), true
	case []int:
		out := make([]float32, len(x))
		for i := range x {
			out[i] = float32(x[i])
		}
		return out, true
	case []any:
		list = x
	default:
		return nil, false
	}
	out := make([]float32, len(list))
	for i := range list {
		f, ok := motionNumber(list[i])
		if !ok {
			return nil, false
		}
		out[i] = f
	}
	return out, true
}

// motionStrings reads a []string or []any of strings.
func motionStrings(v any) ([]string, bool) {
	var list []any
	switch x := v.(type) {
	case []string:
		return append([]string(nil), x...), true
	case []any:
		list = x
	default:
		return nil, false
	}
	out := make([]string, len(list))
	for i := range list {
		s, ok := list[i].(string)
		if !ok {
			return nil, false
		}
		out[i] = s
	}
	return out, true
}

// motionScalar reads a number or a numeric CSS string with its unit and relative op.
func motionScalar(v any) (scalar, bool) {
	if x, ok := v.(string); ok {
		var value [4]float32
		var unit, rel int
		if kit.AnimParseValue(x, &value, &unit, &rel) == 1 {
			return scalar{value[0], unit, rel}, true
		}
		return scalar{}, false
	}
	f, ok := motionNumber(v)
	return scalar{V: f}, ok
}

// motionScalars reads one value or a keyframe list (two or more) of scalars.
func motionScalars(v any) ([]scalar, bool) {
	var list []any
	switch x := v.(type) {
	case []any:
		list = x
	case []float64, []float32, []int:
		f, ok := motionFloats(x)
		if !ok {
			return nil, false
		}
		out := make([]scalar, len(f))
		for i := range f {
			out[i] = scalar{V: f[i]}
		}
		return out, len(out) >= 2
	case []string:
		for _, e := range x {
			list = append(list, e)
		}
	default:
		sc, ok := motionScalar(v)
		return []scalar{sc}, ok
	}
	if len(list) < 2 {
		return nil, false
	}
	out := make([]scalar, len(list))
	for i := range list {
		sc, ok := motionScalar(list[i])
		if !ok {
			return nil, false
		}
		out[i] = sc
	}
	return out, true
}

// motionNumber reads a number or a numeric CSS string ("50%", "2em"),
// dropping unit and relative op: use motionScalar to keep them.
func motionNumber(v any) (float32, bool) {
	switch x := v.(type) {
	case nil:
		return 0, false
	case float64:
		return float32(x), true
	case float32:
		return x, true
	case int:
		return float32(x), true
	case int32:
		return float32(x), true
	case int64:
		return float32(x), true
	case string:
		var value [4]float32
		var unit, rel int
		if kit.AnimParseValue(x, &value, &unit, &rel) == 1 {
			return value[0], true
		}
	}
	return 0, false
}

// motionColor reads a CSS color string or a 3/4-number color.
func motionColor(v any) ([4]float32, bool) {
	switch x := v.(type) {
	case string:
		var value [4]float32
		var unit, rel int
		if kit.AnimParseValue(x, &value, &unit, &rel) == 4 {
			return value, true
		}
	case [4]float32:
		return x, true
	case [3]float32:
		return [4]float32{x[0], x[1], x[2], 1}, true
	}
	return [4]float32{}, false
}

// applyTransition maps Motion's options onto the kit's tween vars.
func applyTransition(v *kit.MotionVars, t map[string]any, tracks []kit.Track, nkeys int) {
	hasDur := false
	dur := 0.0
	if f, ok := motionNumber(t["duration"]); ok {
		hasDur, dur = true, float64(f)
	}
	_, hasType := t["type"].(string)
	// Motion's getDefaultTransition: 0.8 s + easeInOut for keyframes,
	// Motion's bezier otherwise (0.3 s when type/duration is given)
	kit.MotionVarsMotionDefaults(nkeys, hasType || hasDur, &v.Duration, &v.Ease)
	if hasDur {
		v.Duration = dur
	}
	if f, ok := motionNumber(t["delay"]); ok {
		v.Delay = float64(f)
	}
	if f, ok := motionNumber(t["repeat_delay"]); ok {
		v.RepeatDelay = float64(f)
	}
	if f, ok := motionNumber(t["repeat"]); ok {
		v.Repeat = kit.MotionClampRepeat(float64(f))
	}
	if b, ok := t["yoyo"].(bool); ok {
		v.Yoyo = b
	}
	if e, ok := motionEase(t["ease"]); ok {
		v.Ease = e
	}
	kind := ""
	if s, ok := t["type"].(string); ok {
		kind = s
	}
	switch kind {
	case "inertia", "decay":
		v.Kind = kit.MotionInertiaKind
	}
	stiffness, hasStiffness := motionNumber(t["stiffness"])
	damping, hasDamping := motionNumber(t["damping"])
	velocity, _ := motionNumber(t["velocity"])
	mass, hasMass := motionNumber(t["mass"])
	bounce, hasBounce := motionNumber(t["bounce"])
	if !hasBounce {
		bounce = 0.25
	}
	vd, hasVD := motionNumber(t["visual_duration"])
	if kind == "spring" {
		switch {
		case hasVD:
			v.Spring = kit.SpringBounce(bounce, vd)
		case hasDur && !hasStiffness:
			m := float32(1)
			if hasMass {
				m = mass
			}
			v.Spring = kit.SpringDuration(float32(dur), bounce, velocity, m)
		default:
			v.Spring = kit.SpringDefault()
			if !hasStiffness && !hasDamping { // Motion's default spring
				v.Spring.Stiffness = 500
				v.Spring.Damping = 25
				v.Spring.RestSpeed = 10
			}
		}
		v.Kind = kit.MotionSpringKind
	}
	if hasStiffness {
		v.Spring.Stiffness = stiffness
	}
	if hasDamping {
		v.Spring.Damping = damping
	}
	if hasMass {
		v.Spring.Mass = mass
	}
	if f, ok := motionNumber(t["rest_delta"]); ok {
		v.Spring.RestDelta = f
		v.Inertia.RestDelta = f
	}
	if f, ok := motionNumber(t["bounce_stiffness"]); ok {
		v.Inertia.BounceStiffness = f
	}
	if f, ok := motionNumber(t["bounce_damping"]); ok {
		v.Inertia.BounceDamping = f
	}
	if f, ok := motionNumber(t["rest_speed"]); ok {
		v.Spring.RestSpeed = f
	}
	if f, ok := motionNumber(t["min"]); ok {
		v.Inertia.Min = f
	}
	if f, ok := motionNumber(t["max"]); ok {
		v.Inertia.Max = f
	}
	if f, ok := motionNumber(t["velocity"]); ok {
		v.Spring.Velocity = f
		v.Inertia.Velocity = f
	}
	if f, ok := motionNumber(t["power"]); ok {
		v.Inertia.Power = f
	}
	if f, ok := motionNumber(t["time_constant"]); ok {
		v.Inertia.TimeConstant = f
	}
	if b, ok := t["paused"].(bool); ok {
		v.Paused = b
	}
	if b, ok := t["reversed"].(bool); ok {
		v.Reversed = b
	}
	if f, ok := motionNumber(t["time_scale"]); ok && f != 0 {
		v.TimeScale = float64(f)
	}
}

// givenKeys is Motion's nkeys: the values in animate, without an initial.
func givenKeys(animate map[string]any) int {
	n := 1
	for _, v := range animate {
		if keys, ok := motionScalars(v); ok && len(keys) > n {
			n = len(keys)
		}
	}
	return n
}

// motionEaseList reads a per-segment ease list of names/Eases/beziers.
func motionEaseList(v any) ([]kit.Ease, bool) {
	var raw []any
	switch x := v.(type) {
	case []string:
		for _, s := range x {
			raw = append(raw, s)
		}
	case []any:
		raw = x
	default:
		return nil, false
	}
	if len(raw) == 0 {
		return nil, false
	}
	out := make([]kit.Ease, len(raw))
	for i := range raw {
		e, ok := motionEase(raw[i])
		if !ok {
			return nil, false
		}
		out[i] = e
	}
	return out, true
}

// motionEase reads Motion's ease forms: a name, a kit.Ease or [x1,y1,x2,y2].
func motionEase(v any) (kit.Ease, bool) {
	switch x := v.(type) {
	case kit.Ease:
		return x, true
	case string:
		var e kit.Ease
		if kit.EaseParse(x, &e) {
			return e, true
		}
	}
	if f, ok := motionFloats(v); ok && len(f) == 4 {
		return kit.EaseBezier(f[0], f[1], f[2], f[3]), true
	}
	return kit.Ease{}, false
}
