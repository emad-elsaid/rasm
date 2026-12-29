// SPDX-License-Identifier: GPL-3.0-or-later

// Package meter displays bounded values with low, high and optimum marks.
package meter

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Meter displays a bounded value and tracks low, high and optimum marks.
type Meter struct {
	rasm.Base
	tooltip.Support
	rasm.ChangeHook

	Value                       float64
	Vmin, Vmax                  float64
	HasMin, HasMax              bool
	NoUndo                      bool
	LowLimit, HighLimit, Target float64
	HasLow, HasHigh, HasOptimum bool
}

// Init binds the meter at its final address.
func (w *Meter) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w)

	if !w.HasMax && w.Vmax == 0 {
		w.Vmax = 1
	}

	w.HasMin, w.HasMax = true, true
	w.HasLow = w.HasLow || w.LowLimit != 0
	w.HasHigh = w.HasHigh || w.HighLimit != 0
	w.HasOptimum = w.HasOptimum || w.Target != 0
	w.SetValueSilent(w.Value)
}

// ScalarValue returns the gauge value.
func (w *Meter) ScalarValue() float64 {
	return w.Value
}

// SetMin sets the lower bound of the gauge.
func (w *Meter) SetMin(value float64) {
	w.Stale()

	w.Vmin, w.HasMin = value, true
	w.Invalidate()
}

// SetMax sets the upper bound of the gauge.
func (w *Meter) SetMax(value float64) {
	w.Stale()

	w.Vmax, w.HasMax = value, true
	w.Invalidate()
}

// ClampValue applies the meter's active limits.
func (w *Meter) ClampValue(value float64) float64 {
	return scalar.ClampBounds(value, w.Vmin, w.Vmax, w.HasMin, w.HasMax)
}

// SetValueSilent clamps the gauge value without notifying listeners.
func (w *Meter) SetValueSilent(value float64) {
	rasm.StoreScalar(&w.Base, &w.Value, w.ClampValue(value), false, w.NoUndo)
}

// SetValue notifies listeners only when the constrained value changes.
func (w *Meter) SetValue(value float64) {
	rasm.StoreScalar(&w.Base, &w.Value, w.ClampValue(value), true, w.NoUndo)
}

// SetBounds sets the low, high and optimum marks.
func (w *Meter) SetBounds(low, high, optimum float64) {
	w.SetLow(low)
	w.SetHigh(high)
	w.SetOptimum(optimum)
}

// SetLow sets the boundary of the low region.
func (w *Meter) SetLow(v float64) {
	w.Stale()

	w.LowLimit, w.HasLow = v, true
	w.Invalidate()
}

// Low returns the clamped low mark, defaulting to the minimum.
func (w *Meter) Low() float64 {
	if !w.HasLow {
		return w.Vmin
	}

	return scalar.Clamp(w.LowLimit, w.Vmin, fmaxFloat(w.Vmin, w.Vmax))
}

// SetHigh sets the boundary of the high region.
func (w *Meter) SetHigh(v float64) {
	w.Stale()

	w.HighLimit, w.HasHigh = v, true
	w.Invalidate()
}

// High returns the high mark clamped between Low and the effective maximum.
func (w *Meter) High() float64 {
	hi := fmaxFloat(w.Vmin, w.Vmax)
	if !w.HasHigh {
		return hi
	}

	return scalar.Clamp(w.HighLimit, w.Low(), hi)
}

// SetOptimum sets the preferred value used to rank regions.
func (w *Meter) SetOptimum(v float64) {
	w.Stale()

	w.Target, w.HasOptimum = v, true
	w.Invalidate()
}

// Optimum returns the clamped preferred value, defaulting to the range midpoint.
func (w *Meter) Optimum() float64 {
	hi := fmaxFloat(w.Vmin, w.Vmax)
	if !w.HasOptimum {
		return (w.Vmin + hi) * 0.5
	}

	return scalar.Clamp(w.Target, w.Vmin, hi)
}

// meterRegion classifies the value as optimal (0), suboptimal (1) or least favorable (2).
func meterRegion(w *Meter) int {
	low, high, opt := w.Low(), w.High(), w.Optimum()
	v := scalar.Clamp(w.Value, w.Vmin, fmaxFloat(w.Vmin, w.Vmax))

	if opt < low { // the low region is optimal
		if v <= low {
			return 0
		}

		if v <= high {
			return 1
		}

		return 2
	}

	if opt > high { // the high region is optimal
		if v >= high {
			return 0
		}

		if v >= low {
			return 1
		}

		return 2
	}

	if v >= low && v <= high { // the middle is optimal
		return 0
	}

	return 1
}

// Draw fills the clamped fraction of the range, leaving nonpositive spans empty.
func (w *Meter) Draw(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	st := 0

	if !w.Enabled() {
		st = rasm.STDisabled
	}

	palette := rd.Theme.Progress

	switch meterRegion(w) {
	case 1:
		palette.Item = [4]uint8{230, 160, 40, 255}
	case 2:
		palette.Item = [4]uint8{210, 65, 55, 255}
	}

	col := rd.WidgetState(&palette, st)
	span := w.Vmax - w.Vmin
	f := float32(0)

	if span > 0 {
		f = float32(scalar.Clamp((w.Value-w.Vmin)/span, 0, 1))
	}

	progress.DrawBar(rd, &col, r, w.Corners, f)
}

func fmaxFloat(a, b float64) float64 {
	if a > b {
		return a
	}

	return b
}

// LayoutWidget returns a six-unit width and one-unit height.
func (w *Meter) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(w)

		return 0, 0
	}

	return 6 * rd.LayoutUnit(), rd.LayoutUnit() // the progress bar's natural size
}

// WidgetInfo exposes a read-only gauge to accessibility clients.
func (*Meter) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "meter", A11yRole: a11y.RoleMeter}
}

// Bounds returns the meter limits and the default accessibility increment.
func (w *Meter) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	return w.Vmin, w.Vmax, 0.1, w.HasMin, w.HasMax
}
