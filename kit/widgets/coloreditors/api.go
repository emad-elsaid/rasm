// SPDX-License-Identifier: GPL-3.0-or-later

package coloreditors

import "github.com/emad-elsaid/bui-go/kit"

// RampClass returns the Ramp class.
func RampClass() *kit.Class { return rampClass }

// NewRamp creates a Ramp node.
func NewRamp() *kit.Node { return kit.NewNode(rampClass) }

// CurveClass returns the Curve class.
func CurveClass() *kit.Class { return curveClass }

// NewCurve creates a Curve node.
func NewCurve() *kit.Node { return kit.NewNode(curveClass) }

// NormalClass returns the Normal class.
func NormalClass() *kit.Class { return normalClass }

// NewNormal creates a Normal node.
func NewNormal() *kit.Node { return kit.NewNode(normalClass) }

// HistogramClass returns the Histogram class.
func HistogramClass() *kit.Class { return histogramClass }

// NewHistogram creates a Histogram node.
func NewHistogram() *kit.Node { return kit.NewNode(histogramClass) }
