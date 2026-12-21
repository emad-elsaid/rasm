// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"github.com/emad-elsaid/rasm"
)

// Zoom returns the editor's zoom factor.
func (e *NodeEditor) Zoom() float64 {
	if e == nil {
		return 0
	}

	return float64(e.data.zoom)
}

// SetZoom clamps the zoom factor to [0.09, 2.31].
func (e *NodeEditor) SetZoom(z float64) {
	if e == nil {
		return
	}

	e.data.zoom = rasm.ClampF(float32(z), 0.09, 2.31)
	rasm.Relayout(e)
	rasm.Invalidate(e)
}

// Pan returns the editor's pan offsets in pixels.
func (e *NodeEditor) Pan() (x, y float64) {
	if e == nil {
		return 0, 0
	}

	return float64(e.data.panx), float64(e.data.pany)
}

// SetPan sets the editor's pan offsets in pixels.
func (e *NodeEditor) SetPan(x, y float64) {
	if e == nil {
		return
	}

	e.data.panx, e.data.pany = float32(x), float32(y)
	rasm.Relayout(e)
	rasm.Invalidate(e)
}

// ViewAll frames every node in the viewport.
func (e *NodeEditor) ViewAll() {
	if e == nil {
		return
	}

	viewAll(e)
	rasm.Relayout(e)
	rasm.Invalidate(e)
}
