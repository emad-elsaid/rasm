// SPDX-License-Identifier: GPL-3.0-or-later

// Package screenmodal captures input for an interactive screen operation.
package screenmodal

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
)

// Host handles an interactive split or join preview.
type Host interface {
	PointerMove(e *input.Event) int
	Press(e *input.Event) int
	Destroy()
}

// ScreenModal tracks a menu-initiated split or join until confirmation.
type ScreenModal struct {
	rasm.Base

	Host Host
}

// Init binds the screenmodal at its final address.
func (w *ScreenModal) Init() {
	if w.Widget() != nil {
		return
	}

	if w.Host == nil {
		panic("screenmodal: missing Host")
	}

	rasm.InitBase(w)
}

// WidgetInfo requests a crosshair for interactive placement.
func (*ScreenModal) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "screen_modal", Cursor: input.CursorCrosshair}
}

// PointerMove updates the preview under the pointer.
func (w *ScreenModal) PointerMove(e *input.Event) int {
	return w.Host.PointerMove(e)
}

// Press confirms the pending operation.
func (w *ScreenModal) Press(e *input.Event) int {
	return w.Host.Press(e)
}

// Destroy clears the preview once, even during nested cleanup.
func (w *ScreenModal) Destroy() {
	if w.Host == nil {
		return
	}

	host := w.Host

	w.Host = nil

	host.Destroy()
}
