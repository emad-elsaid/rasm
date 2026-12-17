// SPDX-License-Identifier: GPL-3.0-or-later

// Package toggle provides buttons that stay pressed while selected.
package toggle

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/control"
)

// Toggle displays a boolean value as a button with optional paired icons.
type Toggle struct {
	control.Boolean
	kit.LabelText
	kit.LeadingIcon
	kit.Relief
	IconOn int
}

// New creates a button that stays pressed.
func New(label string, value bool, o Opt) *Toggle {
	n := &Toggle{}
	kit.InitBase(n, &n.Scalar, &n.LabelText, &n.LeadingIcon, &n.Relief)
	control.Configure(&n.Boolean, value, control.CheckOpts(o))
	if label != "" {
		n.SetLabel(label)
	}
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	if o.IconOn != "" {
		n.SetIconOnName(o.IconOn)
	}
	if o.Flat {
		n.SetEmboss(false)
	}

	return n
}

// Draw uses the alternate icon when on and dims only the icon when idle.
func (b *Toggle) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(b)
	st := kit.StateOf(b)
	on := b.Value != 0
	if on {
		st |= kit.STSelect
	}
	w := kit.WidgetState(&rd.Theme.Toggle, st)
	if b.Emboss {
		rd.WidgetBut(&w, r, st, b.Corners)
	}
	icon := b.Icon
	if on && b.IconOn != 0 {
		icon = b.IconOn
	}
	tc := rd.Theme.Text
	if b.Emboss {
		tc = w.Text
	} else if !b.Enabled() {
		tc[3] /= 2
	}
	rd.ChoiceTextIcon(r, b.Label, icon, tc, kit.AlignCenter, st)
}

// WidgetInfo exposes a value button in the toggle drag group.
func (*Toggle) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:      "toggle",
		A11yRole:  kit.RoleButton,
		Flags:     kit.ClsInteractive | kit.ClsValue,
		DragGroup: kit.DragGroupToggle,
	}
}

// Measure uses the label for text sizing unless an image replaces it.
func (b *Toggle) Measure(rd *kit.Renderer) (int, int) {
	return control.MeasureButton(rd, b.Label, b.Icon)
}

// SetIconOnName looks up the icon shown when the toggle is active.
func (b *Toggle) SetIconOnName(name string) {
	b.Stale()
	b.SetIconOn(kit.IconsLookup(name))
}

// SetIconOn selects the active icon, or zero to reuse the normal icon.
func (b *Toggle) SetIconOn(id int) {
	b.IconOn = id
	b.Invalidate()
}
