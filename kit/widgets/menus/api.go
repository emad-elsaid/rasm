// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import "github.com/emad-elsaid/bui-go/kit"

// NewEmptyDropdown creates a combo box with zero-based integer choices.
func NewEmptyDropdown() *Dropdown {
	w := &Dropdown{}
	kit.InitBase(w, &w.LabelText, &w.ChoiceItems, &w.ItemIndex, &w.IconItems)

	return w
}

// NewEnum creates a segmented selector with zero-based choices.
func NewEnum() *Enum {
	w := &Enum{}
	kit.InitBase(w, &w.LabelText, &w.ChoiceItems, &w.ItemIndex, &w.IconItems, &w.HoverIndex)

	return w
}

// NewPopover creates a popup button with an empty body column.
func NewPopover() *Popover {
	w := &Popover{}
	kit.InitBase(w, &w.Caption, &w.LeadingIcon)
	body := kit.NewColumn()
	body.Spacing = kit.IRound(0.2 * float32(kit.RendererOf(w).Unit()))
	w.Add(body)

	return w
}

// NewEmptyMenuButton creates a pulldown button without menu items.
func NewEmptyMenuButton() *Menubutton {
	w := &Menubutton{}
	kit.InitBase(w, &w.Caption, &w.LeadingIcon)

	return w
}

// NewEmptyMenuBar creates a horizontal container for pulldown buttons.
func NewEmptyMenuBar() *Menubar {
	w := &Menubar{}
	kit.InitBase(w)

	return w
}
