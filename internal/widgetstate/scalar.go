// SPDX-License-Identifier: GPL-3.0-or-later

// Package widgetstate binds shared control properties to their owning widgets.
package widgetstate

import (
	"github.com/emad-elsaid/rasm"
)

// ClampItems silently bounds the current selection after its item list changes.
func (v *Scalar) ClampItems(count int) {
	if int(v.Value) >= count {
		v.Value = float64(max(0, count-1))
	}
}

// ScalarValue returns the current numeric value.
func (v *Scalar) ScalarValue() float64 {
	return v.Value
}

// SetDefault sets the value restored by a reset.
func (v *Scalar) SetDefault(value float64) {
	n := v.OwnerBase()
	n.Stale()

	v.Defval = value
	v.defaultSet = true
}

// SetValueInitial sets the numeric value and uses the first assignment as the reset default.
func (v *Scalar) SetValueInitial(value float64) {
	n := v.OwnerBase()
	n.Stale()

	if !v.defaultSet {
		v.SetDefault(value)
	}

	v.SetValueSilent(value)
}

// ClampValue applies the widget's bounds and rounding rules.
func (s *Scalar) ClampValue(v float64) float64 {
	if c, ok := s.OwnerBase().Widget.(interface{ Clamp(float64) float64 }); ok {
		return c.Clamp(v)
	}

	return v
}

// SetValueSilent clamps and stores the value, requesting layout and redraw without notification.
func (s *Scalar) SetValueSilent(v float64) {
	n := s.OwnerBase()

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
	n := s.OwnerBase()

	v = s.ClampValue(v)

	if v == s.Value {
		return
	}

	if !s.NoUndo {
		rasm.RecordUndo(n, rasm.UndoNumber)
	}

	s.Value = v

	n.Relayout()
	rasm.Changed(n)
}

// Scalar tracks a numeric or boolean value and its reset target.
type Scalar struct {
	rasm.ChangeHook
	NoUndo     bool // The owner manages its own edit history.
	defaultSet bool
	rasm.Binding
	Value, Defval float64
}
