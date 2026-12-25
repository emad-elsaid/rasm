// SPDX-License-Identifier: GPL-3.0-or-later

// Package search provides a live text field with a magnifier.
package search

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
)

// Search is a single-line field with the search input accessibility role.
type Search struct {
	rasm.Base
	tooltip.Support
	text.Line
}

// New creates a live search field with an optional placeholder.
func New(value string, o Opt) *Search {
	w := &Search{}
	rasm.InitBase(w, &w.LabelText, &w.LeadingIcon, &w.TextInput, &w.FieldStyle)

	w.Icon = icons.Search()
	w.Live = true
	w.SetTooltip(o.Tooltip)
	w.Configure("", value, o.Opt, o.OnChange)
	w.SetPlaceholder(o.Placeholder)

	if !o.Icon.IsZero() {
		w.SetIcon(o.Icon)
	}

	return w
}

// WidgetInfo identifies a searchable text input with drag selection.
func (*Search) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{
		Name:     "search",
		A11yRole: rasm.RoleSearchInput,
		Flags:    rasm.ClsInteractive | rasm.ClsValue | rasm.ClsDrags,
		Caps:     rasm.CapTextInput,
		Cursor:   input.CursorText,
	}
}
