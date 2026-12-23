// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import "time"

// applyTimes assigns matching keyframe times and segment eases.
func applyTimes(tracks []Track, t map[string]any) {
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

// ApplyTransition configures track timing and playback using the longest scalar keyframe count.
func ApplyTransition(v *MotionVars, tracks []Track, t map[string]any, nkeys int) {
	applyTimes(tracks, t)

	dur, hasDur := t["duration"].(time.Duration)
	kind, hasType := t["type"].(string)

	v.Duration, v.Ease = MotionDefaults(nkeys, hasType || hasDur)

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
		v.Repeat = ClampRepeat(float64(f))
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

func applySpring(v *MotionVars, t map[string]any, kind string, dur time.Duration, hasDur bool) {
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
			v.Spring = SpringBounce(bounce, vd)
		case hasDur && !hasStiffness:
			m := float32(1)
			if hasMass {
				m = mass
			}

			v.Spring = SpringDuration(dur, bounce, velocity, m)
		default:
			v.Spring = DefaultSpring()
			if !hasStiffness && !hasDamping { // Motion's default spring
				v.Spring.Stiffness = 500
				v.Spring.Damping = 25
				v.Spring.RestSpeed = 10
			}
		}

		v.Kind = MotionSpringKind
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

func applyInertia(v *MotionVars, t map[string]any, kind string) {
	switch kind {
	case "inertia", "decay":
		v.Kind = MotionInertiaKind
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
func motionEaseList(v any) ([]Ease, bool) {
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

	out := make([]Ease, len(raw))
	for i := range raw {
		e, ok := motionEase(raw[i])
		if !ok {
			return nil, false
		}

		out[i] = e
	}

	return out, true
}

// motionEase reads Motion's ease forms: a name, an Ease or [x1,y1,x2,y2].
func motionEase(v any) (Ease, bool) {
	switch x := v.(type) {
	case Ease:
		return x, true
	case string:
		if e, ok := ParseEase(x); ok {
			return e, true
		}
	}

	if f, ok := motionFloats(v); ok && len(f) == 4 {
		return EaseBezier(f[0], f[1], f[2], f[3]), true
	}

	return Ease{}, false
}
