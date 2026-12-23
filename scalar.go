// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ScalarValue returns the current numeric value.
func (v *Scalar) ScalarValue() float64 {
	return v.Value
}

// SetDefault sets the value restored by a reset.
func (v *Scalar) SetDefault(value float64) {
	n := v.owner
	n.Stale()

	v.Defval = value
	v.defaultSet = true
}

// SetValueInitial sets the numeric value and uses the first assignment as the reset default.
func (v *Scalar) SetValueInitial(value float64) {
	n := v.owner
	n.Stale()

	if !v.defaultSet {
		v.SetDefault(value)
	}

	v.SetValueSilent(value)
}

// ClampValue applies the widget's bounds and rounding rules.
func (s *Scalar) ClampValue(v float64) float64 {
	if c, ok := s.owner.Widget.(interface{ clamp(float64) float64 }); ok {
		return c.clamp(v)
	}

	return v
}

// SetValueSilent clamps and stores the value, requesting layout and redraw without notification.
func (s *Scalar) SetValueSilent(v float64) {
	n := s.owner

	v = s.ClampValue(v)

	if v == s.Value {
		return
	}

	s.Value = v

	n.Relayout()
	n.Invalidate()
}

// SetValue clamps the value and requests layout and notification only on change.
func (s *Scalar) SetValue(v float64) {
	n := s.owner

	v = s.ClampValue(v)

	if v == s.Value {
		return
	}

	if !s.NoUndo {
		recordUndoImpl(n, UndoNumber)
	}

	s.Value = v

	n.Relayout()
	Changed(n)
}

func (s *Scalar) clampItems(count int) {
	if int(s.Value) >= count {
		s.Value = float64(max(0, count-1))
	}
}

// Scalar tracks a numeric or boolean value and its reset target.
type Scalar struct {
	ChangeHook
	NoUndo     bool // The owner manages its own edit history.
	defaultSet bool
	component
	Value, Defval float64
}
