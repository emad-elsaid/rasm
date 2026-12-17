// SPDX-License-Identifier: GPL-3.0-or-later

package text

import "github.com/emad-elsaid/bui-go/kit"

// NewText creates a Text node.
func NewText() *Text {
	w := &Text{}
	kit.InitBase(w)

	return w
}

// NewSearch creates a Search node.
func NewSearch() *Search {
	w := &Search{}
	kit.InitBase(w)
	w.Icon = kit.IconsLookup("SEARCH")
	w.Flags |= kit.NFLive
	w.Placeholder = "Search"

	return w
}

// NewHotkey creates a Hotkey node.
func NewHotkey() *Hotkey {
	w := &Hotkey{}
	kit.InitBase(w)

	return w
}

// NewTextarea creates a Textarea node.
func NewTextarea() *Textarea {
	w := &Textarea{}
	n := kit.InitBase(w)
	t := &w.textareaData
	t.anchor = -1
	taReindex(kit.RendererOf(n), n)
	w.Rows = 8

	return w
}
