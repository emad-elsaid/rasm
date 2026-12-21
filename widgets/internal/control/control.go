// SPDX-License-Identifier: GPL-3.0-or-later

// Package control shares behavior between buttons and boolean controls.
package control

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
)

// Boolean shares value and input behavior between boolean controls.
type Boolean struct {
	rasm.Base
	rasm.Scalar
	HTML bool
}

// CheckOpts configures Checkbox, Toggle and Decorator.
type CheckOpts struct {
	rasm.Opt
	Icon     *icons.Icon // Toggle
	IconOn   *icons.Icon // Toggle's icon while on
	Flat     bool        // Toggle without emboss
	Switch   bool        // Toggle with a sliding thumb
	Default  *bool       // reset value; nil uses value
	OnChange func(value bool)
}

// Configure sets the initial value, reset target and change callback.
func Configure(n *Boolean, value bool, o CheckOpts) {
	o.Apply(n)
	n.SetValueInitial(rasm.OnOff(value))

	if o.Default != nil {
		n.SetDefault(rasm.OnOff(*o.Default))
	}

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(n, rasm.Handlers{Change: func(rasm.Widget) { cb(n.Value != 0) }})
	}
}

// ToText formats the value as True or False.
func (b *Boolean) ToText() (string, bool) {
	if b.Value != 0 {
		return "True", true
	}

	return "False", true
}

// FromText recognizes 1/0, true/false, yes/no and on/off.
func (b *Boolean) FromText(s string) bool {
	if rasm.KeysymIs(s, "1") || rasm.KeysymIs(s, "true") || rasm.KeysymIs(s, "yes") || rasm.KeysymIs(s, "on") {
		b.SetValue(1)

		return true
	}

	if rasm.KeysymIs(s, "0") || rasm.KeysymIs(s, "false") || rasm.KeysymIs(s, "no") || rasm.KeysymIs(s, "off") {
		b.SetValue(0)

		return true
	}

	return false
}

// StepBy toggles the value regardless of step direction.
func (b *Boolean) StepBy(dir int) {
	b.Activate()
}

// Reset restores the configured default value.
func (b *Boolean) Reset() {
	b.SetValue(b.Defval)
}

// HTMLMode reports whether the change waits for a click inside the control.
func (b *Boolean) HTMLMode() bool {
	return b.HTML
}

// SetHTML switches between toggling on press and toggling on release.
func (b *Boolean) SetHTML(on bool) {
	if b.HTML == on {
		return
	}

	b.HTML = on
	b.Stale()
	b.Relayout()
	b.Invalidate()
}

// Press starts drag toggling unless HTML mode defers the change to release.
func (b *Boolean) Press(e *rasm.InputEvent) int {
	if b.HTML {
		b.Invalidate()

		return 1
	}

	b.Activate()

	if ctx := b.Ctx(); ctx != nil {
		ctx.StartDragToggle(rasm.DragGroupToggle, rasm.Btoi(b.Value != 0))
	}

	return 1
}

// Release toggles an enabled HTML control when released inside.
func (b *Boolean) Release(e *rasm.InputEvent) int {
	if b.HTML && e.Inside && b.Enabled() {
		b.Activate()
	}

	b.Invalidate()

	return 1
}

// Activate flips the current boolean value.
func (b *Boolean) Activate() {
	b.SetValue(rasm.Btof(b.Value == 0))
}

// MeasureButton sizes a button or toggle to its label and icon.
func MeasureButton(rd *rasm.Renderer, s string, icon *icons.Icon) (int, int) {
	w := rd.Unit()
	if s != "" {
		w = max(int(rd.ContentWidth(s, icon, false))+2*rd.Unit(), 3*rd.Unit())
	}

	return w, rd.Unit()
}
