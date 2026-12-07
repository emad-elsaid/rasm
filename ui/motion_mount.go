// Motion props (bui.motion.mount): Initial/Animate/Transition on the kit
// animation engine, from the node's first frame.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package ui

import (
	"github.com/emad-elsaid/bui-go/kit"
)

// mountMotion starts the node's Initial/Animate tween. Python mounts at
// construction (bui.motion.mount); the kit clock then drives it.
func mountMotion(n *kit.Node, m *Motion) {
	if n == nil || m == nil || !kit.AnimAvailable() {
		return
	}
	if len(m.Initial) == 0 && len(m.Animate) == 0 {
		return
	}
	vars := kit.MotionVarsDefault()
	applyTransition(&vars, m.Transition)
	var tracks []kit.Track
	// initial-only props hold their value: Python folds them into the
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
	if keys, ok := motionKeyframes(to); ok {
		if f, ok := motionNumber(from); ok {
			keys = append([]float32{f}, keys...)
		}
		tr.NKeys = len(keys)
		tr.Values = keys
		return tr, len(keys) > 0
	}
	f, ok := motionNumber(to)
	if !ok {
		return tr, false
	}
	if fromValue, ok := motionNumber(from); ok {
		tr.NKeys = 2
		tr.Values = []float32{fromValue, f}
	} else {
		tr.NKeys = 1
		tr.Values = []float32{f}
	}
	return tr, true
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
	if names, ok := motionStrings(t["ease"]); ok {
		for i := range tracks {
			if tracks[i].NKeys-1 != len(names) {
				continue
			}
			eases := make([]kit.Ease, len(names))
			good := true
			for j := range names {
				if !kit.EaseParse(names[j], &eases[j]) {
					good = false
					break
				}
			}
			if good {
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

// motionNumber reads a number or a numeric CSS string ("50%", "2em").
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
	case []float64:
		if len(x) == 3 || len(x) == 4 {
			var c [4]float32
			c[3] = 1
			for i := range x {
				c[i] = float32(x[i])
			}
			return c, true
		}
	case []any:
		if len(x) == 3 || len(x) == 4 {
			var c [4]float32
			c[3] = 1
			for i := range x {
				f, ok := motionNumber(x[i])
				if !ok {
					return c, false
				}
				c[i] = f
			}
			return c, true
		}
	}
	return [4]float32{}, false
}

// motionKeyframes reads a list of values for one property.
func motionKeyframes(v any) ([]float32, bool) {
	var list []any
	switch x := v.(type) {
	case []float64:
		list = make([]any, len(x))
		for i := range x {
			list[i] = x[i]
		}
	case []any:
		list = x
	default:
		return nil, false
	}
	if len(list) < 2 {
		return nil, false
	}
	out := make([]float32, 0, len(list))
	for _, item := range list {
		f, ok := motionNumber(item)
		if !ok {
			return nil, false
		}
		out = append(out, f)
	}
	return out, true
}

// applyTransition maps Motion's options onto the kit's tween vars.
func applyTransition(v *kit.MotionVars, t map[string]any) {
	if t == nil {
		return
	}
	if _, ok := t["duration"]; !ok {
		v.Duration = 0.3 // Motion's default tween
	}
	if f, ok := motionNumber(t["duration"]); ok && f >= 0 {
		v.Duration = float64(f)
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
	if s, ok := t["ease"].(string); ok {
		kit.EaseParse(s, &v.Ease)
	}
	if s, ok := t["type"].(string); ok {
		switch s {
		case "spring":
			v.Kind = kit.MotionSpringKind
		case "inertia":
			v.Kind = kit.MotionInertiaKind
		}
	}
	if f, ok := motionNumber(t["stiffness"]); ok {
		v.Spring.Stiffness = f
	}
	if f, ok := motionNumber(t["damping"]); ok {
		v.Spring.Damping = f
	}
	if f, ok := motionNumber(t["mass"]); ok {
		v.Spring.Mass = f
	}
	if f, ok := motionNumber(t["visual_duration"]); ok {
		dur := f
		if bounce, ok := t["bounce"].(float64); ok {
			v.Spring = kit.SpringBounce(float32(bounce), dur)
		}
	}
	if f, ok := motionNumber(t["rest_delta"]); ok {
		v.Spring.RestDelta = f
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
	if b, ok := t["bounce"].(float64); ok {
		dur := v.Duration
		if dur <= 0 {
			dur = 0.3
		}
		v.Spring = kit.SpringBounce(float32(b), float32(dur))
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
