// SPDX-License-Identifier: GPL-3.0-or-later

// Package search provides a live text field with a magnifier.
package search

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

// Search is a single-line field with the search input accessibility role.
type Search struct {
	textfield.TextField
}

// Init binds the search at its final address.
func (w *Search) Init() {
	if w.Widget != nil {
		return
	}

	if w.Icon.IsZero() {
		w.Icon = icons.Search()
	}
	w.Live = true
	w.TextField.InitFor(w)
}

// WidgetInfo identifies a searchable text input with drag selection.
func (*Search) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "search",
		A11yRole: a11y.RoleSearchInput,
		Flags:    rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:     rasm.CapTextInput,
		Cursor:   input.CursorText,
	}
}
