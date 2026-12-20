// SPDX-License-Identifier: GPL-3.0-or-later

// Package button provides clickable buttons with text, icons or images.
package button

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/internal/control"
)

// Button fires a click on release inside its bounds or on Enter.
type Button struct {
	rasm.Base
	rasm.ImageData
	rasm.LabelText
	rasm.Caption
	rasm.LeadingIcon
	rasm.Relief
	OnClick       func()
	activeDefault bool
}

// New runs OnClick when released over the button.
func New(text string, o Opt) *Button {
	n := &Button{}
	rasm.InitBase(n, &n.ImageData, &n.LabelText, &n.Caption, &n.LeadingIcon, &n.Relief)
	o.Apply(n)
	if text != "" || o.Icon == "" {
		n.SetText(text)
	}
	if o.Icon != "" {
		n.SetIconName(o.Icon)
	}
	if o.Flat {
		n.SetEmboss(false)
	}
	if o.OnClick != nil {
		rasm.On(n, rasm.Handlers{Click: o.OnClick})
	}

	return n
}

// SetActiveDefault highlights the button as the default action.
func (b *Button) SetActiveDefault(on bool) {
	if b.activeDefault == on {
		return
	}
	b.activeDefault = on
	b.Invalidate()
}

// IsActiveDefault reports whether the button is the default action.
func (b *Button) IsActiveDefault() bool {
	return b.activeDefault
}

// Press requests a redraw to show the pressed state.
func (b *Button) Press(e *rasm.InputEvent) int {
	b.Invalidate()

	return 1
}

// Release fires a click only if the pointer is still inside.
func (b *Button) Release(e *rasm.InputEvent) int {
	if e.Inside {
		b.click()
	}

	return 1
}

// Key fires a click on Return or keypad Enter.
func (b *Button) Key(e *rasm.InputEvent) int {
	if rasm.KeysymIs(e.Keysym, "Return") || rasm.KeysymIs(e.Keysym, "KP_Enter") {
		b.click()

		return 1
	}

	return 0
}

// Draw paints the button with an image in preference to text.
func (b *Button) Draw(rd *rasm.Renderer) {
	r := rasm.NodeRect(b)
	st := rasm.StateOf(b)
	if b.Pressed() {
		st = (st &^ rasm.STHover) | rasm.STSelect
	}
	w := rasm.WidgetState(&rd.Theme.Regular, st)
	if b.Emboss {
		rd.WidgetBut(&w, r, st, b.Corners)
	}
	if rasm.NodeHasImage(b) { // Use the image even before its size is known.
		rd.DrawNodeImage(&b.Base, r, rasm.AlphaOr(b, 1, 0.5))

		return
	}
	col := rd.Theme.Text
	if b.Emboss {
		col = w.Text
	} else if !b.Enabled() {
		col[3] /= 2
	}
	rd.TextIcon(r, b.Text, b.Icon, col, rasm.AlignCenter, b.Enabled())
}

// WidgetInfo identifies a clickable button without a value.
func (*Button) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "button", A11yRole: rasm.RoleButton, Flags: rasm.ClsInteractive}
}

// Measure sizes to the image if present, otherwise to the button text.
func (b *Button) Measure(rd *rasm.Renderer) (int, int) {
	if iw, ih, ok := b.ImageSize(); ok { // The image replaces the text.
		return iw + rd.Pad(), max(rd.Unit(), ih+rd.Pad()/2)
	}

	return control.MeasureButton(rd, b.Text, b.Icon)
}

func (b *Button) click() {
	if b.Enabled() {
		if b.OnClick != nil {
			b.OnClick()
		}
		rasm.Emit(&b.Base, rasm.EvClick, nil, 0, 0)
	}
}
