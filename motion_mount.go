// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"time"

	"github.com/emad-elsaid/rasm/anim"
)

// Widget targets use high IDs to stay clear of anim's sequentially interned properties.
const (
	PropFactor = 1<<30 + iota
	PropWeight
)

// Motion stores a widget's initial values, animation targets and transition settings.
type Motion struct {
	Initial    map[int]any
	Animate    map[int]any
	Transition map[string]any // Use time.Duration for delays and durations.
}

// mountMotion starts the node's Initial/Animate tween on the toolkit clock.
func mountMotion(n *Base, m *Motion) {
	if n == nil || m == nil || !anim.Available() {
		return
	}

	if len(m.Initial) == 0 && len(m.Animate) == 0 {
		return
	}

	vars := anim.DefaultMotionVars()

	var tracks []anim.Track

	// Initial-only tracks hold their value from the first tick.
	for prop, v := range m.Initial {
		if _, animating := m.Animate[prop]; !animating {
			if tr, ok := motionTrack(prop, v, v); ok && AnimNodeHas(n, prop, tr.N) {
				tracks = append(tracks, tr)
			}
		}
	}

	nkeys := 1

	for prop, to := range m.Animate {
		tr, ok := motionTrack(prop, m.Initial[prop], to)
		if !ok || !AnimNodeHas(n, prop, tr.N) {
			continue
		}

		tracks = append(tracks, tr)
		if tr.N == 1 {
			keys := tr.NKeys
			if _, initial := motionScalar(m.Initial[prop]); initial {
				keys--
			}

			nkeys = max(nkeys, keys)
		}
	}

	if len(tracks) == 0 {
		return
	}

	applyTimes(tracks, m.Transition)
	applyTransition(&vars, m.Transition, nkeys)
	anim.Tween(n, tracks, &vars).Release()
}

// motionTrack prepends the initial value when supplied.
func motionTrack(prop int, from, to any) (anim.Track, bool) {
	tr := anim.Track{Prop: prop, N: 1}
	if prop <= 0 {
		return tr, false
	}

	if color, ok := motionColor(to); ok {
		tr.N, tr.Unit = 4, anim.UnitColor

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

	return scalarTrack(tr.Prop, keys)
}

// scalar is a parsed number: "50%" is {50, UnitPercent, 0}, "+=2" is {2, UnitNone, 1}.
type scalar struct {
	V    float32
	Unit int
	Rel  int
}

// Unitless keys can mix with one unit; the node target cannot convert between units.
func scalarTrack(prop int, keys []scalar) (anim.Track, bool) {
	tr := anim.Track{Prop: prop, N: 1}
	if len(keys) == 0 {
		return tr, false
	}

	unit, relative := anim.UnitNone, false

	tr.Values = make([]float32, len(keys))

	rel := make([]int8, len(keys))
	for i, k := range keys {
		if k.Unit != anim.UnitNone {
			if unit != anim.UnitNone && unit != k.Unit {
				return tr, false
			}

			unit = k.Unit
		}

		tr.Values[i] = k.V
		rel[i] = int8(min(max(k.Rel, -1), 1))
		relative = relative || k.Rel != 0
	}

	tr.NKeys, tr.Unit = len(keys), unit
	if relative {
		tr.Rel = rel
	}

	return tr, true
}

// applyTimes maps Motion's `times` (keyframe positions 0..1) and a
// per-segment `ease` list onto the tracks.
func applyTimes(tracks []anim.Track, t map[string]any) {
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

// motionScalar reads a number or a numeric CSS string with its unit and relative op.
func motionScalar(v any) (scalar, bool) {
	if x, ok := v.(string); ok {
		if value, unit, rel, ok := anim.ParseValue(x); ok && unit != anim.UnitColor {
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
		if value, unit, _, ok := anim.ParseValue(x); ok && unit != anim.UnitColor {
			return value[0], true
		}
	}

	return 0, false
}

// motionColor reads a CSS color string or a 3/4-number color.
func motionColor(v any) ([4]float32, bool) {
	switch x := v.(type) {
	case Color:
		return x, true
	case string:
		if value, unit, _, ok := anim.ParseValue(x); ok && unit == anim.UnitColor {
			return value, true
		}
	case [4]float32:
		return x, true
	case [3]float32:
		return [4]float32{x[0], x[1], x[2], 1}, true
	}

	return [4]float32{}, false
}

// applyTransition maps Motion's options onto Rasm's tween vars.
func applyTransition(v *anim.MotionVars, t map[string]any, nkeys int) {
	dur, hasDur := t["duration"].(time.Duration)
	kind, hasType := t["type"].(string)

	v.Duration, v.Ease = anim.MotionDefaults(nkeys, hasType || hasDur)

	if hasDur {
		v.Duration = dur
	}

	if f, ok := t["delay"].(time.Duration); ok {
		v.Delay = f
	}

	if f, ok := t["repeat_delay"].(time.Duration); ok {
		v.RepeatDelay = f
	}

	if f, ok := motionNumber(t["repeat"]); ok {
		v.Repeat = anim.ClampRepeat(float64(f))
	}

	if b, ok := t["yoyo"].(bool); ok {
		v.Yoyo = b
	}

	if e, ok := motionEase(t["ease"]); ok {
		v.Ease = e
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

	applySpring(v, t, kind, dur, hasDur)
	applyInertia(v, t, kind)
}

func applySpring(v *anim.MotionVars, t map[string]any, kind string, dur time.Duration, hasDur bool) {
	stiffness, hasStiffness := motionNumber(t["stiffness"])
	damping, hasDamping := motionNumber(t["damping"])
	velocity, _ := motionNumber(t["velocity"])
	mass, hasMass := motionNumber(t["mass"])
	bounce, hasBounce := motionNumber(t["bounce"])

	if !hasBounce {
		bounce = 0.25
	}

	vd, hasVD := t["visual_duration"].(time.Duration)

	if kind == "spring" {
		switch {
		case hasVD:
			v.Spring = anim.SpringBounce(bounce, vd)
		case hasDur && !hasStiffness:
			m := float32(1)
			if hasMass {
				m = mass
			}

			v.Spring = anim.SpringDuration(dur, bounce, velocity, m)
		default:
			v.Spring = anim.DefaultSpring()
			if !hasStiffness && !hasDamping { // Motion's default spring
				v.Spring.Stiffness = 500
				v.Spring.Damping = 25
				v.Spring.RestSpeed = 10
			}
		}

		v.Kind = anim.MotionSpringKind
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

	if f, ok := motionNumber(t["rest_speed"]); ok {
		v.Spring.RestSpeed = f
	}
}

func applyInertia(v *anim.MotionVars, t map[string]any, kind string) {
	switch kind {
	case "inertia", "decay":
		v.Kind = anim.MotionInertiaKind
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

	if f, ok := t["time_constant"].(time.Duration); ok {
		v.Inertia.TimeConstant = f
	}
}

// motionEaseList reads a per-segment ease list of names/Eases/beziers.
func motionEaseList(v any) ([]anim.Ease, bool) {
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

	out := make([]anim.Ease, len(raw))
	for i := range raw {
		e, ok := motionEase(raw[i])
		if !ok {
			return nil, false
		}

		out[i] = e
	}

	return out, true
}

// motionEase reads Motion's ease forms: a name, an anim.Ease or [x1,y1,x2,y2].
func motionEase(v any) (anim.Ease, bool) {
	switch x := v.(type) {
	case anim.Ease:
		return x, true
	case string:
		if e, ok := anim.ParseEase(x); ok {
			return e, true
		}
	}

	if f, ok := motionFloats(v); ok && len(f) == 4 {
		return anim.EaseBezier(f[0], f[1], f[2], f[3]), true
	}

	return anim.Ease{}, false
}
