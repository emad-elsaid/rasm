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
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Toast displays a message until dismissed or its lifetime expires.
type Toast struct {
	rasm.Base

	Message     text.Text
	Icon        icons.Icon
	mark        image.Image
	label       row.Row
	Duration    time.Duration
	OnDismiss   func()
	layout      flex.Layouter
	closeButton button.Button
	started     time.Time
}

const defaultDuration = 5 * time.Second

// Init binds the toast at its final address.
func (w *Toast) Init() {
	if w.Widget() != nil {
		return
	}

	w.label.Spacing = flex.NoGap
	w.label.InitFixed(2, func(i int) rasm.Widget { return [...]rasm.Widget{&w.mark, &w.Message}[i] })
	w.label.SetItem(&w.mark, flex.Item{})

	w.Duration = cmp.Or(w.Duration, defaultDuration)

	if w.Icon.IsZero() {
		w.Icon = icons.Info()
	}

	w.mark.Icon = w.Icon
	w.mark.Meta.SetDecorative()

	w.closeButton.Tooltip = tooltip.Text("Dismiss notification")

	w.closeButton.Icon = icons.X()
	w.closeButton.Flat = true
	w.closeButton.OnClick = w.Dismiss
	w.layout.Bind(w, nil)

	w.layout.SetItem(&w.label, flex.Portion(1))
	w.layout.SetPaddingUnits(0.25)
}

// ChildCount includes the icon, message and dismiss button.
func (*Toast) ChildCount() int {
	return 2
}

// Child returns the icon, message and the dismiss button.
func (w *Toast) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &w.label
	case 1:
		return &w.closeButton
	}

	return nil
}

// Draw paints the notification background.
func (w *Toast) Draw(rd *rasm.Renderer) {
	box.DrawBackground(rd, &w.Base)
}

// Layout returns the preferred size of the controls.
func (w *Toast) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	c.MinHeight, c.MaxHeight = 0, rasm.Unbounded

	return w.layout.Layout(rd, c)
}

// Detached clears the removed control's layout rules and cached size.
func (w *Toast) Detached(child *rasm.Base) {
	w.layout.Detached(child)
}

// Metadata identifies the notification container.
func (*Toast) Metadata() rasm.Metadata {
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
	w.mark.Icon = w.Icon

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
