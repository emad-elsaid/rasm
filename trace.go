// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// Phase identifies a nested span of UI work; submission ends at the raster boundary.
type Phase string

// Render phases nest layout, painting and submission inside a frame.
const (
	PhaseInput   Phase = "input"
	PhaseFrame   Phase = "frame"
	PhaseLayout  Phase = "layout"
	PhaseMeasure Phase = "measure"
	PhaseArrange Phase = "arrange"
	PhasePaint   Phase = "paint"
	PhaseSubmit  Phase = "submit"
)

// Trace observes UI work synchronously; callbacks must not mutate the observed tree.
type Trace struct {
	Phase   func(Phase, bool)
	Region  func(image.Rectangle)
	Draw    func(*Base, image.Rectangle)
	Event   func(*Base, Event)
	Overlay func(*Renderer) // draw diagnostics inside the current damage clip
	Pick    func(*Base)     // intercept primary presses for inspection; Escape passes nil
}

func (tr *Trace) enter(p Phase) func() {
	f := tr.Phase
	if f == nil {
		return func() {}
	}

	f(p, true)

	return func() { f(p, false) }
}
