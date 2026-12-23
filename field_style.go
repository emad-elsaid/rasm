// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"unicode/utf8"
)

// InputStyle returns the placeholder and password mask.
func (v *FieldStyle) InputStyle() (placeholder string, mask rune) {
	return v.Placeholder, v.Mask
}

// SetPlaceholder sets the hint displayed when a field is empty.
func (v *FieldStyle) SetPlaceholder(s string) {
	n := v.owner
	n.Stale()

	v.Placeholder = s

	n.Invalidate()
}

// SetMask displays the first rune of s in place of each character; an empty string restores plain text.
func (v *FieldStyle) SetMask(s string) {
	n := v.owner
	n.Stale()

	v.Mask = 0
	if s != "" {
		v.Mask, _ = utf8.DecodeRuneInString(s)
	}

	if edit := activeEdit(n); edit != nil {
		edit.Mask = v.Mask
	}

	n.Invalidate()
}

// SetLive controls whether text edits emit changes before confirmation.
func (v *FieldStyle) SetLive(on bool) {
	n := v.owner
	n.UpdateStyle(&v.Live, on, false)
}

// FieldStyle holds the presentation and password mask of a text input.
type FieldStyle struct {
	Live bool
	component
	Placeholder string
	Mask        rune
}
