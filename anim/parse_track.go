// SPDX-License-Identifier: GPL-3.0-or-later

package anim

// ParseTrack builds a track and counts scalar keyframes excluding the initial value.
func ParseTrack(prop int, from, to any) (Track, int, bool) {
	tr := Track{Prop: prop, N: 1}
	if prop <= 0 {
		return tr, 0, false
	}

	if color, ok := motionColor(to); ok {
		tr.N, tr.Unit = 4, UnitColor

		start, haveFrom := motionColor(from)

		if haveFrom {
			tr.NKeys = 2

			tr.Values = append(start[:], color[:]...)
		} else {
			tr.NKeys = 1
			tr.Values = color[:]
		}

		return tr, 0, true
	}

	keys, ok := motionScalars(to)
	if !ok {
		return tr, 0, false
	}

	count := len(keys)
	if f, ok := motionScalar(from); ok {
		keys = append([]scalar{f}, keys...)
	}

	tr, ok = buildScalarTrack(prop, keys)

	return tr, count, ok
}

// scalar is a parsed number: "50%" is {50, UnitPercent, 0}, "+=2" is {2, UnitNone, 1}.
type scalar struct {
	V    float32
	Unit int
	Rel  int
}

// Unitless keys can mix with one unit; the node target cannot convert between units.
func buildScalarTrack(prop int, keys []scalar) (Track, bool) {
	tr := Track{Prop: prop, N: 1}
	if len(keys) == 0 {
		return tr, false
	}

	unit, relative := UnitNone, false

	tr.Values = make([]float32, len(keys))

	rel := make([]int8, len(keys))
	for i, k := range keys {
		if k.Unit != UnitNone {
			if unit != UnitNone && unit != k.Unit {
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
		if value, unit, rel, ok := ParseValue(x); ok && unit != UnitColor {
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

// motionNumber discards the unit and relative operator.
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
		if value, unit, _, ok := ParseValue(x); ok && unit != UnitColor {
			return value[0], true
		}
	}

	return 0, false
}

// motionColor reads a CSS color string or a 3/4-number color.
func motionColor(v any) ([4]float32, bool) {
	switch x := v.(type) {
	case string:
		if value, unit, _, ok := ParseValue(x); ok && unit == UnitColor {
			return value, true
		}
	case [4]float32:
		return x, true
	case [3]float32:
		return [4]float32{x[0], x[1], x[2], 1}, true
	}

	return [4]float32{}, false
}
