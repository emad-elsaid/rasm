// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import "github.com/emad-elsaid/bui-go/kit"

// ProgressOpts configures Progress.
type ProgressOpts struct {
	kit.Opts
	Text string
}

// NewProgress creates a bar whose drawing clamps value to 0..1.
func NewProgress(value float64, options ...ProgressOpts) *Progress {
	o := kit.OneOption(options)
	n := &Progress{}
	kit.InitBase(n, &n.Caption, &n.FactorValue)
	o.Apply(n)
	n.SetFactor(value)
	if o.Text != "" {
		n.SetText(o.Text)
	}

	return n
}

// MeterOpts configures Meter.
type MeterOpts struct {
	kit.Opts
	Min, Max           *float64
	Low, High, Optimum *float64
}

// NewMeter creates a progress bar with HTML's low/high/optimum gauge.
func NewMeter(value float64, options ...MeterOpts) *Meter {
	o := kit.OneOption(options)
	n := &Meter{}
	kit.InitBase(n, &n.ValueRange)
	n.Vmin, n.Vmax = 0, 1
	n.HasMin, n.HasMax = true, true
	o.Apply(n)
	if o.Min != nil {
		n.SetMin(*o.Min)
	}
	if o.Max != nil {
		n.SetMax(*o.Max)
	}
	if o.Low != nil {
		n.SetLow(*o.Low)
	}
	if o.High != nil {
		n.SetHigh(*o.High)
	}
	if o.Optimum != nil {
		n.SetOptimum(*o.Optimum)
	}
	n.SetValueInitial(value)

	return n
}
