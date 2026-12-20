// SPDX-License-Identifier: GPL-3.0-or-later

package zoomview

import "github.com/emad-elsaid/rasm"

// Opt configures the initial camera, guides and completed gestures.
type Opt struct {
	rasm.Opt
	Zoom             float64
	Rulers           bool
	GuidesX, GuidesY []float64
	OnMeasure        func(from, to Point, distance float64)
	OnSelect         func(Selection)
}
