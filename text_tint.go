// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// TextTint overrides the theme's foreground color.
type TextTint struct {
	component
	ColorText    [4]uint8
	HasColorText bool
}

// SetTextColorF overrides the text color with RGBA components.
func (v *TextTint) SetTextColorF(c Color) {
	n := v.owner

	v.ColorText = rgbaBytes(c)
	v.HasColorText = true

	n.Invalidate()
}
