// SPDX-License-Identifier: GPL-3.0-or-later

// Package search provides a live text field with a magnifier.
package search

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/textfield"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
)

// Search is a single-line field with the search input accessibility role.
type Search struct{ text.Text }

// New creates a live search field with an optional placeholder.
func New(value string, o Opt) *Search {
	w := &Search{}
	kit.InitBase(w, &w.LabelText, &w.LeadingIcon, &w.TextInput, &w.FieldStyle)
	w.Icon = kit.IconsLookup("SEARCH")
	w.Live = true
	textfield.Configure(&w.Field, "", value, textfield.Options(o))
	w.SetPlaceholder(o.Placeholder)
	if o.Icon != "" {
		w.SetIconName(o.Icon)
	}
	if o.Live {
		w.SetLive(true)
	}

	return w
}

// WidgetInfo identifies a searchable text input with drag selection.
func (*Search) WidgetInfo() kit.Metadata {
	return kit.Metadata{
		Name:     "search",
		A11yRole: kit.RoleSearchInput,
		Flags:    kit.ClsInteractive | kit.ClsValue | kit.ClsDrags,
		Caps:     kit.CapTextInput,
		Cursor:   kit.CursorText,
	}
}
