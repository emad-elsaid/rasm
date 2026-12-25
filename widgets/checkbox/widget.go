// SPDX-License-Identifier: GPL-3.0-or-later

// Package checkbox provides labeled boolean checkboxes.
package checkbox

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Checkbox shows a boolean value beside an optional label.
type Checkbox struct {
	rasm.Base
	tooltip.Support
	caption label.Label
	Boolean
	rasm.LabelText
}

// New creates an option box.
func New(label string, value bool, o Opt) *Checkbox {
	n := &Checkbox{}
	rasm.InitBase(n, &n.Scalar, &n.LabelText)

	n.caption.InitCaption(&n.Base)
	n.SetTooltip(o.Tooltip)
	n.Configure(value, o)

	if label != "" {
		n.SetLabel(label)
	}

	return n
}

// Measure reserves 0.7 units for an unlabeled box.
func (b *Checkbox) Measure(rd *rasm.Renderer) (float32, float32) {
	w := 0.7 * rd.LayoutUnit() // the box alone
	if b.Label != "" {
		w = rd.LayoutUnit() + label.TextWidth(rd, b.Label) + rd.LayoutPad()
	}

	return w, rd.LayoutUnit()
}

// Arrange fits the caption to the control.
func (b *Checkbox) Arrange(rd *rasm.Renderer) {
	b.caption.Fit(rd)
}

// Draw checks the box for nonzero values and dims disabled text.
func (b *Checkbox) Draw(rd *rasm.Renderer) {
	r := rasm.NodeRect(b)
	st := rasm.StateOf(b)

	if b.Value != 0 {
		st |= rasm.STSelect
	}

	w := rd.WidgetState(&rd.Theme.Option, st)
	check := rd.Tween("check", float32(scalar.Btof(b.Value != 0)), rd.Theme.Motion.Selection)
	rd.Control(&w).Check(&r, st, check)
	// The checkbox already reserved space for the label.
	b.caption.Plain(r, b.Label, w.Text, rasm.AlignLeft, 0)
}

// WidgetInfo places the checkbox in the shared toggle drag group.
func (*Checkbox) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:      "checkbox",
		A11yRole:  rasm.RoleCheckbox,
		Flags:     rasm.ClsInteractive | rasm.ClsValue,
		DragGroup: rasm.DragGroupToggle,
	}
}

// Boolean shares value and input behavior between boolean controls.
type Boolean struct {
	rasm.Scalar
	HTML bool
}

// Configure sets the initial value, reset target and change callback.
func (n *Boolean) Configure(value bool, o Opt) {
	owner := n.OwnerBase()
	o.Apply(owner)
	n.SetValueInitial(scalar.Btof(value))

	if o.Default != nil {
		n.SetDefault(scalar.Btof(*o.Default))
	}

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(owner, rasm.Handlers{Change: func(rasm.Widget) { cb(n.Value != 0) }})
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
	if input.KeysymIs(s, "1") || input.KeysymIs(s, "true") || input.KeysymIs(s, "yes") || input.KeysymIs(s, "on") {
		b.SetValue(1)

		return true
	}

	if input.KeysymIs(s, "0") || input.KeysymIs(s, "false") || input.KeysymIs(s, "no") || input.KeysymIs(s, "off") {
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
	owner := b.OwnerBase()
	if b.HTML == on {
		return
	}

	b.HTML = on

	owner.Stale()
	owner.Relayout()
	owner.Invalidate()
}

// Press starts drag toggling unless HTML mode defers the change to release.
func (b *Boolean) Press(e *input.Event) int {
	owner := b.OwnerBase()
	if b.HTML {
		owner.Invalidate()

		return 1
	}

	b.Activate()

	if ctx := owner.Ctx(); ctx != nil {
		ctx.StartDragToggle(rasm.DragGroupToggle, scalar.Btoi(b.Value != 0))
	}

	return 1
}

// Release toggles an enabled HTML control when released inside.
func (b *Boolean) Release(e *input.Event) int {
	owner := b.OwnerBase()
	if b.HTML && e.Inside && owner.Enabled() {
		b.Activate()
	}

	owner.Invalidate()

	return 1
}

// Activate flips the current boolean value.
func (b *Boolean) Activate() {
	b.SetValue(scalar.Btof(b.Value == 0))
}
