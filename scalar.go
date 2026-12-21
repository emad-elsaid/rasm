// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "math"

// ItemIndex stores a nonnegative integral selection without numeric formatting options.
type ItemIndex struct{ Scalar }

// Bounds reports the zero lower bound and unit increment of a selection.
func (*ItemIndex) Bounds() (float64, float64, float64, bool, bool) {
	return 0, 0, 1, true, false
}

func (*ItemIndex) clamp(v float64) float64 {
	return math.Floor(max(v, 0) + 0.5)
}

// ClampValue applies the widget's bounds and rounding rules.
func (s *Scalar) ClampValue(v float64) float64 {
	if c, ok := s.owner.Widget.(interface{ clamp(float64) float64 }); ok {
		return c.clamp(v)
	}

	return v
}

func (r *ValueRange) clamp(v float64) float64 {
	if r.HasMin && v < r.Vmin {
		v = r.Vmin
	}

	if r.HasMax && v > r.Vmax {
		v = r.Vmax
	}

	return v
}

func (r *NumericRange) clamp(v float64) float64 {
	v = r.ValueRange.clamp(v)
	if r.Integer {
		v = math.Floor(v + 0.5)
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

	Relayout(n)
	Invalidate(n)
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

	Relayout(n)
	Changed(n)
}

func (s *Scalar) clampItems(count int) {
	if int(s.Value) >= count {
		s.Value = float64(max(0, count-1))
	}
}
