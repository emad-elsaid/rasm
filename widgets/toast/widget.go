// SPDX-License-Identifier: GPL-3.0-or-later

// Package toast provides dismissible in-app notifications.
package toast

import (
	"cmp"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

const defaultDuration = 5 * time.Second

// Toast displays a message until dismissed or its lifetime expires.
type Toast struct {
	Message   text.Text
	Duration  time.Duration
	OnDismiss func()
	rasm.Base
	layout      flex.Layout
	closeButton button.Button
	started     time.Time
}

// Init binds the toast at its final address.
func (w *Toast) Init() {
	if w.Widget() != nil {
		return
	}

	w.layout.Bind(w, nil)

	w.Duration = cmp.Or(w.Duration, defaultDuration)

	if w.Message.Icon.IsZero() {
		w.Message.Icon = icons.Info()
	}

	w.closeButton.Tooltip = tooltip.Text("Dismiss notification")
	w.closeButton.Disabled = w.Disabled
	w.closeButton.Caption.Icon = icons.X()
	w.closeButton.Flat = true
	w.closeButton.OnClick = w.Dismiss

	w.layout.SetItem(&w.Message, flex.Portion(1))
	w.layout.SetPaddingUnits(0.25)
}

// ChildCount includes the message and dismiss button.
func (*Toast) ChildCount() int {
	return 2
}

// Child returns the message followed by the dismiss button.
func (w *Toast) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.Message
	case 1:
		return &w.closeButton
	}

	return nil
}

// SetEnabled toggles the close button without pausing expiration.
func (w *Toast) SetEnabled(on bool) {
	w.Base.SetEnabled(on)
	w.closeButton.SetEnabled(on)
}

// Draw paints the notification background.
func (w *Toast) Draw(rd *rasm.Renderer) {
	box.DrawBackground(rd, &w.Base)
}

// Measure returns the preferred size of the controls.
func (w *Toast) Measure(rd *rasm.Renderer) (width, height float32) {
	return w.layout.Measure(rd)
}

// Arrange keeps the controls at their natural height even in a taller notification.
func (w *Toast) Arrange(rd *rasm.Renderer) {
	r := w.LayoutRect
	_, height := w.layout.Measure(rd)

	r.Ymax = r.Ymin + height
	w.layout.ArrangeIn(rd, r)
}

// Detached clears the removed control's layout rules and cached size.
func (w *Toast) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// WidgetInfo identifies the notification container.
func (*Toast) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "toast"}
}

// Show replaces the message and restarts its lifetime on the next frame.
func (w *Toast) Show(message string) {
	w.Message.SetText(message)

	w.started = time.Time{}
	w.SetVisible(true)
	w.RequestFrame(0)
}

// Dismiss hides a visible toast before invoking OnDismiss once.
func (w *Toast) Dismiss() {
	if !w.Visible() {
		return
	}

	w.started = time.Time{}
	w.SetVisible(false)

	if w.OnDismiss != nil {
		w.OnDismiss()
	}
}

// InvalidateContent rechecks the lifetime on redraw, even at unchanged bounds.
func (w *Toast) InvalidateContent() {
	if w.Duration < 0 {
		w.started = time.Time{}
	}

	w.RequestFrame(0)
}

// Frame measures elapsed time on the owning context's clock from first display.
func (w *Toast) Frame() {
	if w.Duration < 0 || w.Ctx() == nil {
		w.started = time.Time{}

		return
	}

	now := w.Ctx().Now()
	if w.started.IsZero() {
		w.started = now
	}

	remaining := cmp.Or(w.Duration, defaultDuration) - now.Sub(w.started)
	if remaining <= 0 {
		w.Dismiss()

		return
	}

	w.RequestFrame(remaining)
}
