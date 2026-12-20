// SPDX-License-Identifier: GPL-3.0-or-later

package zoomview

import "github.com/emad-elsaid/bui-go/kit"

// Opt configures the initial camera, guides and completed gestures.
type Opt struct {
	kit.Opt
	Zoom             float64
	Rulers           bool
	GuidesX, GuidesY []float64
	OnMeasure        func(from, to Point, distance float64)
	OnSelect         func(Selection)
}
