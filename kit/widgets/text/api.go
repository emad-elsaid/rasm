// SPDX-License-Identifier: GPL-3.0-or-later

package text

import "github.com/emad-elsaid/bui-go/kit"

// NewText creates a Text node.
func NewText() *Text {
	w := &Text{}
	kit.InitBase(w, &w.LabelText, &w.LeadingIcon, &w.TextInput, &w.FieldStyle)

	return w
}

// NewSearch creates a Search node.
func NewSearch() *Search {
	w := &Search{}
	kit.InitBase(w, &w.LabelText, &w.LeadingIcon, &w.TextInput, &w.FieldStyle)
	w.Icon = kit.IconsLookup("SEARCH")
	w.Live = true
	w.Placeholder = "Search"

	return w
}

// NewHotkey creates a Hotkey node.
func NewHotkey() *Hotkey {
	w := &Hotkey{}
	kit.InitBase(w, &w.LabelText, &w.TextInput)

	return w
}

// NewEmptyTextArea creates a Textarea node.
func NewEmptyTextArea() *Textarea {
	w := &Textarea{}
	kit.InitBase(w)
	w.anchor = -1
	taReindex(kit.RendererOf(w), w)
	w.Rows = 8

	return w
}
