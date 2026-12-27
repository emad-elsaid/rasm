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
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Toast displays a message until dismissed or its lifetime expires.
type Toast struct {
	Message string
	Icon    icons.Icon
	rasm.Base
	layout      flex.Layout
	message     *text.Text
	closeButton *button.Button
	Duration    time.Duration
	started     time.Time
	OnDismiss   func()
}

// Init binds the toast at its final address.
func (w *Toast) Init() {
	if w.Widget != nil {
		return
	}

	if w.Duration == 0 {
		w.Duration = 5 * time.Second
	}

	if w.Icon.IsZero() {
		w.Icon = icons.Info()
	}

	w.message = rasm.Init(&text.Text{Text: w.Message, Icon: w.Icon})
	w.closeButton = button.New("", button.Opt{
		Tooltip: tooltip.Text("Dismiss notification"), Disabled: w.Disabled,
		Icon: icons.X(), Flat: true, OnClick: w.Dismiss,
	})

	content := rasm.Init(&row.Row{Items: []flex.Item{flex.Portion(1), {}}, Content: []rasm.Widget{w.message, w.closeButton}})

	w.layout = flex.Layout{Direction: flex.Column}
	w.layout.Bind(w, []rasm.Widget{content})

	w.layout.SetPaddingUnits(0.25)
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
	w.Message = message
	w.message.SetText(message)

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

// Frame measures elapsed time on the owning context's clock from first display.
func (w *Toast) Frame() {
	if w.Duration < 0 || w.Ctx() == nil {
		return
	}

	now := w.Ctx().Now()
	if w.started.IsZero() {
		w.started = now
	}

	remaining := w.Duration - now.Sub(w.started)
	if remaining <= 0 {
		w.Dismiss()

		return
	}

	w.RequestFrame(remaining)
}
