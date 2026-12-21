// SPDX-License-Identifier: GPL-3.0-or-later

// Package checkbox provides labeled boolean checkboxes.
package checkbox

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/internal/control"
)

// Checkbox shows a boolean value beside an optional label.
type Checkbox struct {
	control.Boolean
	rasm.LabelText
}

// New creates an option box.
func New(label string, value bool, o Opt) *Checkbox {
	n := &Checkbox{}
	rasm.InitBase(n, &n.Scalar, &n.LabelText)
	control.Configure(&n.Boolean, value, control.CheckOpts(o))

	if label != "" {
		n.SetLabel(label)
	}

	return n
}

// Measure reserves 0.7 units for an unlabeled box.
func (b *Checkbox) Measure(rd *rasm.Renderer) (int, int) {
	w := rasm.IRound(0.7 * float32(rd.Unit())) // the box alone
	if b.Label != "" {
		w = rd.Unit() + int(rd.TextWidth(b.Label, false)) + rd.Pad()
	}

	return w, rd.Unit()
}

// Draw checks the box for nonzero values and dims disabled text.
func (b *Checkbox) Draw(rd *rasm.Renderer) {
	r := rasm.NodeRect(b)
	st := rasm.StateOf(b)

	if b.Value != 0 {
		st |= rasm.STSelect
	}

	w := rd.WidgetState(&rd.Theme.Option, st)
	check := rd.Tween("check", float32(rasm.OnOff(b.Value != 0)), rd.Theme.Motion.Selection)
	rd.WidgetCheck(&w, &r, st, check)
	// The checkbox already reserved space for the label.
	rd.TextInPad(r, b.Label, w.Text, rasm.AlignLeft, false, 0)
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
