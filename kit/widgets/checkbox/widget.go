// SPDX-License-Identifier: GPL-3.0-or-later

// Package checkbox provides labeled boolean checkboxes.
package checkbox

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/control"
)

// Checkbox shows a boolean value beside an optional label.
type Checkbox struct {
	control.Boolean
	kit.LabelText
}

// New creates an option box.
func New(label string, value bool, o Opt) *Checkbox {
	n := &Checkbox{}
	kit.InitBase(n, &n.Scalar, &n.LabelText)
	control.Configure(&n.Boolean, value, control.CheckOpts(o))
	if label != "" {
		n.SetLabel(label)
	}

	return n
}

// Measure reserves 0.7 units for an unlabeled box.
func (b *Checkbox) Measure(rd *kit.Renderer) (int, int) {
	w := kit.IRound(0.7 * float32(rd.Unit())) // the box alone
	if b.Label != "" {
		w = rd.Unit() + int(rd.TextWidth(b.Label, false)) + rd.Pad()
	}

	return w, rd.Unit()
}

// Draw checks the box for nonzero values and dims disabled text.
func (b *Checkbox) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(b)
	st := kit.StateOf(b)
	if b.Value != 0 {
		st |= kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Option, st)
	rd.WidgetOptionbut(&w, &r, st)
	// widget_optionbut set the text space; BUT_NO_TEXT_PADDING: nothing more
	rd.TextInPad(r, b.Label, w.Text, kit.AlignLeft, false, 0)
}

// WidgetInfo places the checkbox in the shared toggle drag group.
func (*Checkbox) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:      "checkbox",
		A11yRole:  kit.RoleCheckbox,
		Flags:     kit.ClsInteractive | kit.ClsValue,
		DragGroup: kit.DragGroupToggle,
	}
}
