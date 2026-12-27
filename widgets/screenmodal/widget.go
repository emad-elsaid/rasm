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
	host Host
}

// New routes modal pointer events to the active screen operation.
func New(host Host) *ScreenModal {
	w := &ScreenModal{host: host}
	rasm.InitBase(w)

	return w
}

// WidgetInfo requests a crosshair for interactive placement.
func (*ScreenModal) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "screen_modal", Cursor: input.CursorCrosshair}
}

// PointerMove updates the preview under the pointer.
func (w *ScreenModal) PointerMove(e *input.Event) int {
	return w.host.PointerMove(e)
}

// Press confirms the pending operation.
func (w *ScreenModal) Press(e *input.Event) int {
	return w.host.Press(e)
}

// Destroy clears the preview once, even during nested cleanup.
func (w *ScreenModal) Destroy() {
	if w.host == nil {
		return
	}

	host := w.host

	w.host = nil
	host.Destroy()
}
