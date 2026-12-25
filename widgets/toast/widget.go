// SPDX-License-Identifier: GPL-3.0-or-later

// Package toast provides dismissible in-app notifications.
package toast

import (
	"time"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/row"
)

// Toast displays a message until dismissed or its lifetime expires.
type Toast struct {
	rasm.Base
	layout      flex.Layout
	message     *label.Label
	closeButton *button.Button
	duration    time.Duration
	started     time.Duration
	running     bool
	onDismiss   func()
}

// New displays a toast for five seconds by default, or indefinitely for negative durations.
func New(message string, o Opt) *Toast {
	if o.Duration == 0 {
		o.Duration = 5 * time.Second
	}

	if o.Icon.IsZero() {
		o.Icon = icons.Info()
	}

	w := &Toast{
		message:  label.New(message, label.Opt{Icon: o.Icon}),
		duration: o.Duration, onDismiss: o.OnDismiss,
	}

	w.closeButton = button.New("", button.Opt{
		Tooltip: tooltip.Text("Dismiss notification"), Disabled: o.Disabled,
		Icon: icons.X(), Flat: true, OnClick: w.Dismiss,
	})

	content := row.New(row.Opt{Items: []flex.Item{flex.Portion(1), {}}}, w.message, w.closeButton)

	w.layout.Init(w, flex.Opt{Opt: o.Opt, Direction: flex.Column}, []rasm.Widget{content})
	w.layout.SetPaddingUnits(0.25)

	return w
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
func (w *Toast) Measure(rd *rasm.Renderer) (float32, float32) {
	return w.layout.Measure(rd)
}

// Arrange places the controls in the assigned bounds.
func (w *Toast) Arrange(rd *rasm.Renderer) {
	w.layout.Arrange(rd)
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
	w.message.SetText(message)

	w.running = false
	w.SetVisible(true)
	w.RequestFrame(0)
}

// Dismiss hides a visible toast before invoking OnDismiss once.
func (w *Toast) Dismiss() {
	if !w.Visible() {
		return
	}

	w.running = false
	w.SetVisible(false)

	if w.onDismiss != nil {
		w.onDismiss()
	}
}

// Frame measures elapsed time on the owning context's clock from first display.
func (w *Toast) Frame() {
	if w.duration < 0 || w.Ctx() == nil {
		return
	}

	now := w.Ctx().Now()
	if !w.running {
		w.started = now
		w.running = true
	}

	remaining := w.duration - (now - w.started)
	if remaining <= 0 {
		w.Dismiss()

		return
	}

	w.RequestFrame(remaining)
}
